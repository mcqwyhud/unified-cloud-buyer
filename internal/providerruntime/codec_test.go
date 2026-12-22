package providerruntime

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func TestEncodeJSONBody(t *testing.T) {
	got, contentType, err := EncodeBody("json", map[string]any{"sku":"vm-1"}, "")
	if err != nil { t.Fatal(err) }
	if contentType != "application/json" || string(got) != `{"sku":"vm-1"}` { t.Fatalf("unexpected body: %s %q", contentType, got) }
}

func TestEncodeFormBodyFlattensFieldsAndRepeatsArrays(t *testing.T) {
	got, contentType, err := EncodeBody("form", map[string]any{"region":"us","ids":[]any{"a","b"},"nested":map[string]any{"count":2}}, "")
	if err != nil { t.Fatal(err) }
	values, err := url.ParseQuery(string(got)); if err != nil { t.Fatal(err) }
	if contentType != "application/x-www-form-urlencoded" || values.Get("region") != "us" || values.Get("nested.count") != "2" || len(values["ids"]) != 2 { t.Fatalf("unexpected form body: %s", got) }
}

func TestEncodeXMLBodyEscapesText(t *testing.T) {
	got, contentType, err := EncodeBody("xml", map[string]any{"Name":"A&B","Count":2}, "Request")
	if err != nil { t.Fatal(err) }
	if contentType != "application/xml" || !strings.Contains(string(got), "A&amp;B") { t.Fatalf("unexpected XML body: %s", got) }
}

func TestDecodeXMLResponseToJSON(t *testing.T) {
	got, err := DecodeBody("xml", []byte(`<?xml version="1.0"?><Response><error>0</error><items><item id="a">one</item><item id="b">two</item></items></Response>`))
	if err != nil { t.Fatal(err) }
	var result map[string]any
	if err := json.Unmarshal(got, &result); err != nil { t.Fatal(err) }
	response := result["Response"].(map[string]any)
	if response["error"] != "0" { t.Fatalf("unexpected decoded XML: %s", got) }
	items := response["items"].(map[string]any)["item"].([]any)
	if len(items) != 2 { t.Fatalf("expected repeated elements, got %s", got) }
}

func TestDecodeXMLRejectsDTD(t *testing.T) {
	if _, err := DecodeBody("xml", []byte(`<!DOCTYPE Response [<!ENTITY x "y">]><Response>&x;</Response>`)); err == nil { t.Fatal("expected DTD rejection") }
}

func TestCodecRejectsUnsupportedAndInvalidXMLNames(t *testing.T) {
	if _, _, err := EncodeBody("yaml", map[string]any{}, ""); err == nil { t.Fatal("expected unsupported codec error") }
	if _, _, err := EncodeBody("xml", map[string]any{"bad name":"x"}, "Request"); err == nil { t.Fatal("expected invalid element name error") }
}
