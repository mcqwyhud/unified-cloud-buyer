package providerruntime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerconfig"
)

var (
	ErrResultUnknown = errors.New("provider write result is unknown")
	ErrDefinitiveRejection = errors.New("provider definitively rejected the write")
)

type Response struct {
	StatusCode int
	Header     http.Header
	Body       json.RawMessage
}

type Runtime struct { client *http.Client }

func New(client *http.Client) *Runtime {
	if client == nil { client = &http.Client{} }
	return &Runtime{client: client}
}

// Do executes a named, prevalidated operation. Callers supply data, never URLs,
// methods, auth headers, or arbitrary transport settings.
func (r *Runtime) Do(ctx context.Context, cfg providerconfig.Config, operation string, payload any) (Response, error) { return r.DoWithQuery(ctx,cfg,operation,payload,nil) }

func (r *Runtime) DoWithQuery(ctx context.Context, cfg providerconfig.Config, operation string, payload any, query map[string]string) (Response, error) {
	if err := cfg.Validate(); err != nil { return Response{}, err }
	op, ok := cfg.Operations[operation]
	if !ok { return Response{}, fmt.Errorf("unknown provider operation %q", operation) }
	if op.Effect == "read" && payload != nil && op.QueryParameter=="" { return Response{}, errors.New("read operations do not accept a request body; configure query_parameter to encode a query payload") }
	base, _ := url.Parse(cfg.API.BaseURL)
	rel, _ := url.Parse(op.Path)
	target := base.ResolveReference(rel)
	values:=target.Query()
	for key,value:=range query { values.Set(key,value) }
	if payload!=nil && op.Effect=="read" && op.QueryParameter!="" { encoded,err:=json.Marshal(payload); if err!=nil { return Response{},fmt.Errorf("encode provider query payload: %w",err) }; values.Set(op.QueryParameter,string(encoded)) }
	target.RawQuery=values.Encode()
	if !sameHostAllowed(target, cfg.API.AllowedHosts) { return Response{}, errors.New("request target host is not allowed") }

	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil { return Response{}, fmt.Errorf("encode provider request: %w", err) }
		body = bytes.NewReader(encoded)
	}
	timeout := time.Duration(cfg.API.Timeout)
	if time.Duration(op.Timeout) > 0 && time.Duration(op.Timeout) < timeout { timeout = time.Duration(op.Timeout) }
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, op.Method, target.String(), body)
	if err != nil { return Response{}, err }
	if payload != nil { req.Header.Set("Content-Type", "application/json") }
	req.Header.Set("Accept", "application/json")
	if op.AuthProfile != "" {
		auth := cfg.AuthProfiles[op.AuthProfile]
		token := os.Getenv(auth.TokenEnv)
		if token == "" { return Response{}, fmt.Errorf("authentication environment variable %q is empty", auth.TokenEnv) }
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := *r.client
	client.Timeout = timeout
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= 3 { return errors.New("provider redirect limit exceeded") }
		if !sameHostAllowed(next.URL, cfg.API.AllowedHosts) { return errors.New("provider redirect target host is not allowed") }
		return http.ErrUseLastResponse
	}
	resp, err := client.Do(req)
	if err != nil {
		if op.Effect != "read" { return Response{}, fmt.Errorf("%w: %v", ErrResultUnknown, err) }
		return Response{}, err
	}
	defer resp.Body.Close()
	limit := op.MaxResponseBytes
	if limit == 0 { limit = 2 << 20 }
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if readErr != nil {
		if op.Effect != "read" { return Response{}, fmt.Errorf("%w: response read failed", ErrResultUnknown) }
		return Response{}, readErr
	}
	if int64(len(data)) > limit {
		if op.Effect != "read" { return Response{}, fmt.Errorf("%w: response exceeded size limit", ErrResultUnknown) }
		return Response{}, errors.New("provider response exceeded size limit")
	}
	success := contains(op.SuccessStatus, resp.StatusCode)
	if len(op.SuccessStatus) == 0 && resp.StatusCode >= 200 && resp.StatusCode <= 299 { success = true }
	if op.Effect != "read" && !success {
		if !contains(op.DefinitiveFailureStatus, resp.StatusCode) {
			return Response{}, fmt.Errorf("%w: HTTP status %d", ErrResultUnknown, resp.StatusCode)
		}
		return Response{}, fmt.Errorf("%w: HTTP status %d", ErrDefinitiveRejection, resp.StatusCode)
	}
	if op.Effect == "read" && (resp.StatusCode < 200 || resp.StatusCode > 299) {
		return Response{}, fmt.Errorf("provider returned HTTP status %d", resp.StatusCode)
	}
	if len(bytes.TrimSpace(data)) > 0 && !json.Valid(data) {
		if op.Effect != "read" { return Response{}, fmt.Errorf("%w: response is not valid JSON", ErrResultUnknown) }
		return Response{}, errors.New("provider response is not valid JSON")
	}
	return Response{StatusCode: resp.StatusCode, Header: safeHeaders(resp.Header), Body: json.RawMessage(data)}, nil
}

func sameHostAllowed(target *url.URL, allowed []string) bool {
	if target == nil || target.User != nil || target.Host == "" { return false }
	for _, host := range allowed {
		if strings.EqualFold(target.Hostname(), strings.TrimSpace(host)) { return true }
	}
	return false
}

func safeHeaders(source http.Header) http.Header {
	out := make(http.Header)
	for _, key := range []string{"Content-Type", "Retry-After", "X-Request-Id"} {
		if value := source.Values(key); len(value) > 0 { out[key] = append([]string(nil), value...) }
	}
	return out
}

func contains(values []int, wanted int) bool {
	for _, value := range values { if value == wanted { return true } }
	return false
}

