package providerruntime

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

func signAlibabaRPC(target *url.URL, method string, body []byte, action, version, accessKeyID, accessKeySecret string) ([]byte, error) {
	values := target.Query()
	if len(body) > 0 {
		form, err := url.ParseQuery(string(body))
		if err != nil { return nil, fmt.Errorf("parse RPC form body: %w", err) }
		for key, entries := range form { for _, value := range entries { values.Add(key, value) } }
	}
	values.Set("AccessKeyId", accessKeyID)
	values.Set("Action", action)
	values.Set("Format", "JSON")
	values.Set("SignatureMethod", "HMAC-SHA1")
	values.Set("SignatureVersion", "1.0")
	values.Set("SignatureNonce", rpcNonce())
	values.Set("Timestamp", time.Now().UTC().Format("2006-01-02T15:04:05Z"))
	values.Set("Version", version)

	keys := make([]string, 0, len(values))
	for key := range values { if key != "Signature" { keys = append(keys, key) } }
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		for _, value := range values[key] { parts = append(parts, rpcEscape(key)+"="+rpcEscape(value)) }
	}
	canonical := strings.Join(parts, "&")
	stringToSign := strings.ToUpper(method) + "&%2F&" + rpcEscape(canonical)
	mac := hmac.New(sha1.New, []byte(accessKeySecret+"&"))
	_, _ = mac.Write([]byte(stringToSign))
	values.Set("Signature", base64.StdEncoding.EncodeToString(mac.Sum(nil)))

	if strings.EqualFold(method, "GET") {
		target.RawQuery = values.Encode()
		return nil, nil
	}
	target.RawQuery = ""
	return []byte(values.Encode()), nil
}

func rpcNonce() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil { return fmt.Sprintf("%d", time.Now().UnixNano()) }
	return fmt.Sprintf("%x", raw[:])
}

func rpcEscape(value string) string {
	const hex = "0123456789ABCDEF"
	var out strings.Builder
	for _, b := range []byte(value) {
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.ContainsRune("-_.~", rune(b)) {
			out.WriteByte(b)
		} else {
			out.WriteByte('%'); out.WriteByte(hex[b>>4]); out.WriteByte(hex[b&15])
		}
	}
	return out.String()
}
