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
	"regexp"
	"strings"
	"time"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
)

const maxRequestBytes = 2 << 20

var (
	ErrResultUnknown = errors.New("provider write result is unknown")
	ErrDefinitiveRejection = errors.New("provider definitively rejected the write")
)

type Response struct { StatusCode int; Header http.Header; Body json.RawMessage }
type RequestOptions struct { Query map[string]string; Path map[string]string; Headers map[string]string }
type Runtime struct { client *http.Client }

func New(client *http.Client) *Runtime {
	if client == nil { client = &http.Client{} }
	return &Runtime{client: client}
}

func (r *Runtime) Do(ctx context.Context, cfg providerconfig.Config, operation string, payload any) (Response, error) {
	return r.DoWithOptions(ctx, cfg, operation, payload, RequestOptions{})
}

func (r *Runtime) DoWithQuery(ctx context.Context, cfg providerconfig.Config, operation string, payload any, query map[string]string) (Response, error) {
	return r.DoWithOptions(ctx, cfg, operation, payload, RequestOptions{Query: query})
}

func (r *Runtime) DoWithOptions(ctx context.Context, cfg providerconfig.Config, operation string, payload any, options RequestOptions) (Response, error) {
	if err := cfg.Validate(); err != nil { return Response{}, err }
	op, ok := cfg.Operations[operation]
	if !ok { return Response{}, fmt.Errorf("unknown provider operation %q", operation) }
	if op.Effect == "read" && payload != nil && op.QueryParameter == "" && op.Method != http.MethodPost { return Response{}, errors.New("read request bodies require the POST method") }
	for key := range options.Path { if _, ok := op.PathParameters[key]; !ok { return Response{}, fmt.Errorf("undeclared provider path parameter %q", key) } }
	for key := range options.Headers { if _, ok := op.HeaderMapping[key]; !ok { return Response{}, fmt.Errorf("undeclared provider header mapping %q", key) } }
	allowedQuery := make(map[string]struct{}, len(op.QueryMapping)+len(op.AllowedQueryParameters))
	for key := range op.QueryMapping { allowedQuery[key] = struct{}{} }
	for _, key := range op.AllowedQueryParameters { allowedQuery[key] = struct{}{} }
	for key := range options.Query { if _, ok := allowedQuery[key]; !ok { return Response{}, fmt.Errorf("undeclared provider query mapping %q", key) } }

	base, _ := url.Parse(cfg.API.BaseURL)
	pathValue := op.Path
	for key, value := range options.Path {
		if value == "" || value == "." || value == ".." || strings.Contains(value, "/") || strings.Contains(value, string(rune(92))) || strings.ContainsAny(value, "\r\n") {
			return Response{}, fmt.Errorf("unsafe value for provider path parameter %q", key)
		}
		pathValue = strings.ReplaceAll(pathValue, "{"+key+"}", url.PathEscape(value))
	}
	if strings.ContainsAny(pathValue, "{}") { return Response{}, errors.New("provider path parameter is missing") }
	rel, _ := url.Parse(pathValue)
	target := base.ResolveReference(rel)
	values := target.Query()
	for key, value := range options.Query { values.Set(key, value) }
	if payload != nil && op.Effect == "read" && op.QueryParameter != "" {
		encoded, err := json.Marshal(payload); if err != nil { return Response{}, fmt.Errorf("encode provider query payload: %w", err) }
		values.Set(op.QueryParameter, string(encoded))
	}

	auth := providerconfig.Auth{}
	if op.AuthProfile != "" { auth = cfg.AuthProfiles[op.AuthProfile] }
	switch auth.Type {
	case "":
	case "bearer":
		if auth.Token == "" { return Response{}, errors.New("credential file is missing the bearer token") }
		if strings.ContainsAny(auth.Token, "\r\n") { return Response{}, errors.New("Bearer token contains invalid control characters") }
	case "api_key":
		if auth.APIKey == "" { return Response{}, errors.New("credential file is missing the API key") }
		if strings.ContainsAny(auth.APIKey, "\r\n") { return Response{}, errors.New("API key contains invalid control characters") }
		if auth.KeyLocation == "query" { values.Set(auth.KeyName, auth.APIKey) }
	case "basic":
		if auth.Username == "" || auth.Password == "" { return Response{}, errors.New("credential file is missing Basic authentication credentials") }
		if strings.ContainsAny(auth.Username+auth.Password, "\r\n") { return Response{}, errors.New("Basic authentication credentials contain invalid control characters") }
	case "alibaba_rpc":
		if auth.AccessKeyID == "" || auth.AccessKeySecret == "" { return Response{}, errors.New("credential file is missing Alibaba RPC access key credentials") }
	case "headers":
		if len(auth.Headers) == 0 { return Response{}, errors.New("credential file is missing custom authentication headers") }
		for name, value := range auth.Headers { if !validAuthHeader(name) || value == "" || strings.ContainsAny(value, "\r\n") { return Response{}, errors.New("custom authentication headers contain invalid names or values") } }
	default:
		return Response{}, errors.New("unsupported authentication profile")
	}

	target.RawQuery = values.Encode()
	if !sameHostAllowed(target, cfg.API.AllowedHosts) { return Response{}, errors.New("request target host is not allowed") }

	var body io.Reader
	contentType := ""
	if payload != nil || auth.Type == "api_key" && auth.KeyLocation == "form" || auth.Type == "alibaba_rpc" {
		if auth.Type == "api_key" && auth.KeyLocation == "form" {
			var object map[string]any
			if payload != nil {
				encoded, err := json.Marshal(payload); if err != nil { return Response{}, err }
				if err := json.Unmarshal(encoded, &object); err != nil { return Response{}, errors.New("form API key requires an object request payload") }
			}
			if object == nil { object = map[string]any{} }
			object[auth.KeyName] = auth.APIKey
			payload = object
		}
		encoded, mime, err := EncodeBody(op.RequestFormat, payload, op.XMLRoot)
		if err != nil { return Response{}, fmt.Errorf("encode provider request: %w", err) }
		if len(encoded) > maxRequestBytes { return Response{}, errors.New("provider request body exceeded 2 MiB limit") }
		if len(encoded) > 0 { body = bytes.NewReader(encoded); contentType = mime }
		if auth.Type == "alibaba_rpc" {
			var raw []byte
			if body != nil { raw = encoded }
			if op.Method != http.MethodGet && op.RequestFormat != "form" { return Response{}, errors.New("Alibaba RPC write operations require request_format form") }
			signed, signErr := signAlibabaRPC(target, op.Method, raw, op.RPCAction, op.RPCVersion, auth.AccessKeyID, auth.AccessKeySecret)
			if signErr != nil { return Response{}, fmt.Errorf("sign Alibaba RPC request: %w", signErr) }
			if op.Method == http.MethodGet { body = nil } else { body = bytes.NewReader(signed); contentType = "application/x-www-form-urlencoded" }
		}
	}

	timeout := time.Duration(cfg.API.Timeout)
	if time.Duration(op.Timeout) > 0 && time.Duration(op.Timeout) < timeout { timeout = time.Duration(op.Timeout) }
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, op.Method, target.String(), body)
	if err != nil { return Response{}, err }
	if contentType != "" { req.Header.Set("Content-Type", contentType) }
	switch op.ResponseFormat {
	case "", CodecJSON: req.Header.Set("Accept", "application/json")
	case CodecXML: req.Header.Set("Accept", "application/xml, text/xml")
	}
	for name, value := range options.Headers {
		if strings.ContainsAny(value, "\r\n") { return Response{}, errors.New("provider header mapping contains invalid control characters") }
		req.Header.Set(name, value)
	}
	switch auth.Type {
	case "bearer":
		req.Header.Set("Authorization", "Bearer "+auth.Token)
	case "api_key":
		if auth.KeyLocation == "header" { req.Header.Set(auth.KeyName, auth.APIKey) }
	case "basic":
		req.SetBasicAuth(auth.Username, auth.Password)
	case "alibaba_rpc":
	case "headers":
		for name, value := range auth.Headers { req.Header.Set(name, value) }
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
		if auth.Type == "api_key" && auth.KeyLocation == "query" {
			if op.Effect != "read" { return Response{}, fmt.Errorf("%w: provider transport failed", ErrResultUnknown) }
			return Response{}, errors.New("provider transport failed")
		}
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
		if !contains(op.DefinitiveFailureStatus, resp.StatusCode) { return Response{}, fmt.Errorf("%w: HTTP status %d", ErrResultUnknown, resp.StatusCode) }
		return Response{}, fmt.Errorf("%w: HTTP status %d", ErrDefinitiveRejection, resp.StatusCode)
	}
	if op.Effect == "read" && (resp.StatusCode < 200 || resp.StatusCode > 299) {
		detail := providerErrorDetail(data)
		if detail != "" { return Response{}, fmt.Errorf("provider returned HTTP status %d: %s", resp.StatusCode, detail) }
		return Response{}, fmt.Errorf("provider returned HTTP status %d", resp.StatusCode)
	}

	normalized, decodeErr := DecodeBody(op.ResponseFormat, data)
	if decodeErr != nil {
		if op.Effect != "read" { return Response{}, fmt.Errorf("%w: response decode failed", ErrResultUnknown) }
		return Response{}, decodeErr
	}
	if len(normalized) > 0 && !json.Valid(normalized) { return Response{}, errors.New("normalized provider response is not valid JSON") }
	if op.SuccessResponse != nil {
		var decoded any
		if err := json.Unmarshal(normalized, &decoded); err != nil { return Response{}, fmt.Errorf("decode success response condition: %w", err) }
		value, ok := responseField(decoded, op.SuccessResponse.Path)
		if !ok {
			if op.Effect != "read" { return Response{}, fmt.Errorf("%w: provider business response omitted configured success field", ErrResultUnknown) }
			return Response{}, errors.New("provider business response omitted configured success field")
		}
		if fmt.Sprint(value) != op.SuccessResponse.Equals {
			if op.Effect != "read" { return Response{}, fmt.Errorf("%w: provider business response did not match configured success condition", ErrDefinitiveRejection) }
			return Response{}, errors.New("provider business response did not match configured success condition")
		}
	}
	return Response{StatusCode: resp.StatusCode, Header: safeHeaders(resp.Header), Body: json.RawMessage(normalized)}, nil
}

var providerErrorSecretPattern = regexp.MustCompile("(?i)(Bearer\\s+|(?:token|api[_-]?key|secret|password|authorization)\\s*[:=]\\s*)[^\\s,;\"]+")

// providerErrorDetail extracts only conventional JSON error-message fields.
// It never returns the raw response body and redacts credential-like values.
func providerErrorDetail(data []byte) string {
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil { return "" }
	for _, key := range []string{"message", "detail", "error_description", "error"} {
		value, ok := payload[key]
		if !ok { continue }
		if nested, ok := value.(map[string]any); ok {
			for _, nestedKey := range []string{"message", "detail", "description"} {
				if text, ok := nested[nestedKey].(string); ok && strings.TrimSpace(text) != "" {
					return sanitizeProviderErrorText(text)
				}
			}
		}
		if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
			return sanitizeProviderErrorText(text)
		}
	}
	return ""
}

func sanitizeProviderErrorText(value string) string {
	value = providerErrorSecretPattern.ReplaceAllString(value, "$1[redacted]")
	value = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f { return ' ' }
		return r
	}, value)
	value = strings.Join(strings.Fields(value), " ")
	if len(value) > 512 { value = value[:512] }
	return value
}

func validAuthHeader(name string) bool {
	if name == "" || strings.ContainsAny(name, "\r\n :") { return false }
	switch strings.ToLower(name) { case "host", "content-length", "transfer-encoding", "connection", "authorization", "proxy-authorization", "cookie", "set-cookie", "content-type", "accept": return false }
	return true
}

func responseField(source any, path string) (any, bool) {
	current := source
	for _, part := range strings.Split(path, ".") { object, ok := current.(map[string]any); if !ok { return nil, false }; current, ok = object[part]; if !ok { return nil, false } }
	return current, true
}

func sameHostAllowed(target *url.URL, allowed []string) bool {
	if target == nil || target.User != nil || target.Host == "" { return false }
	for _, host := range allowed { if strings.EqualFold(target.Hostname(), strings.TrimSpace(host)) { return true } }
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
