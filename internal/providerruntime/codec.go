package providerruntime

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

const (
	CodecJSON = "json"
	CodecForm = "form"
	CodecXML = "xml"
	maxXMLDepth = 64
	maxXMLNodes = 100000
)

func EncodeBody(format string, payload any, xmlRoot string) ([]byte, string, error) {
	if payload == nil { return nil, "", nil }
	switch format {
	case "", CodecJSON:
		data, err := json.Marshal(payload)
		return data, "application/json", err
	case CodecForm:
		normalized, err := normalizeObject(payload); if err != nil { return nil, "", err }
		if _, ok := normalized.(map[string]any); !ok { return nil, "", errors.New("form request body must be an object") }
		values := url.Values{}
		if err := flattenForm(values, "", normalized); err != nil { return nil, "", err }
		return []byte(values.Encode()), "application/x-www-form-urlencoded", nil
	case CodecXML:
		if xmlRoot == "" { xmlRoot = "Request" }
		if !validXMLName(xmlRoot) { return nil, "", errors.New("invalid XML root element") }
		normalized, err := normalizeObject(payload); if err != nil { return nil, "", err }
		var out bytes.Buffer
		encoder := xml.NewEncoder(&out)
		start := xml.StartElement{Name: xml.Name{Local: xmlRoot}}
		if err := encoder.EncodeToken(start); err != nil { return nil, "", err }
		if err := encodeXMLValue(encoder, normalized); err != nil { return nil, "", err }
		if err := encoder.EncodeToken(start.End()); err != nil { return nil, "", err }
		if err := encoder.Flush(); err != nil { return nil, "", err }
		return out.Bytes(), "application/xml", nil
	default:
		return nil, "", fmt.Errorf("unsupported request body codec %q", format)
	}
}

func normalizeObject(value any) (any, error) {
	data, err := json.Marshal(value); if err != nil { return nil, err }
	decoder := json.NewDecoder(bytes.NewReader(data)); decoder.UseNumber()
	var normalized any
	if err := decoder.Decode(&normalized); err != nil { return nil, err }
	return normalized, nil
}

func DecodeBody(format string, data []byte) ([]byte, error) {
	if len(bytes.TrimSpace(data)) == 0 { return nil, nil }
	switch format {
	case "", CodecJSON:
		if !json.Valid(data) { return nil, errors.New("provider response is not valid JSON") }
		return append([]byte(nil), data...), nil
	case CodecXML:
		value, err := decodeXML(bytes.NewReader(data))
		if err != nil { return nil, fmt.Errorf("decode provider XML response: %w", err) }
		encoded, err := json.Marshal(value)
		if err != nil { return nil, err }
		return encoded, nil
	default:
		return nil, fmt.Errorf("unsupported response body codec %q", format)
	}
}

func flattenForm(values url.Values, prefix string, value any) error {
	if value == nil { return nil }
	switch typed := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for key := range typed { keys = append(keys, key) }
		sort.Strings(keys)
		for _, key := range keys {
			name := key
			if prefix != "" { name = prefix + "." + key }
			if err := flattenForm(values, name, typed[key]); err != nil { return err }
		}
	case []any:
		for _, item := range typed {
			if _, nested := item.(map[string]any); nested { return errors.New("form codec does not support arrays of objects") }
			values.Add(prefix, scalarString(item))
		}
	default:
		if prefix == "" { return errors.New("form body must be an object") }
		values.Set(prefix, scalarString(value))
	}
	return nil
}

func scalarString(value any) string {
	switch typed := value.(type) {
	case string: return typed
	case bool: return strconv.FormatBool(typed)
	case json.Number: return typed.String()
	default:
		if value == nil { return "" }
		return fmt.Sprint(value)
	}
}

func encodeXMLValue(encoder *xml.Encoder, value any) error {
	object, ok := value.(map[string]any)
	if !ok { return errors.New("XML request body must be an object") }
	keys := make([]string, 0, len(object))
	for key := range object {
		if !validXMLName(key) { return fmt.Errorf("invalid XML element name %q", key) }
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := encodeXMLElement(encoder, key, object[key]); err != nil { return err }
	}
	return nil
}

func encodeXMLElement(encoder *xml.Encoder, name string, value any) error {
	if !validXMLName(name) { return fmt.Errorf("invalid XML element name %q", name) }
	if items, ok := value.([]any); ok {
		for _, item := range items { if err := encodeXMLElement(encoder, name, item); err != nil { return err } }
		return nil
	}
	start := xml.StartElement{Name: xml.Name{Local: name}}
	if err := encoder.EncodeToken(start); err != nil { return err }
	switch typed := value.(type) {
	case map[string]any:
		if err := encodeXMLValue(encoder, typed); err != nil { return err }
	case nil:
	default:
		if err := encoder.EncodeToken(xml.CharData(scalarString(value))); err != nil { return err }
	}
	return encoder.EncodeToken(start.End())
}

func validXMLName(value string) bool {
	if value == "" { return false }
	for i, r := range value {
		if !(r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || i > 0 && (r >= '0' && r <= '9' || r == '-' || r == '.')) { return false }
	}
	return true
}

type xmlNode struct {
	name string
	text strings.Builder
	children map[string][]*xmlNode
	attrs map[string]string
}

func decodeXML(reader io.Reader) (map[string]any, error) {
	decoder := xml.NewDecoder(reader)
	stack := make([]*xmlNode, 0, 8)
	var root *xmlNode
	nodes := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF { break }
		if err != nil { return nil, err }
		switch typed := token.(type) {
		case xml.StartElement:
			nodes++
			if nodes > maxXMLNodes || len(stack) >= maxXMLDepth { return nil, errors.New("XML response complexity limit exceeded") }
			node := &xmlNode{name: typed.Name.Local, children: map[string][]*xmlNode{}, attrs: map[string]string{}}
			for _, attr := range typed.Attr { node.attrs["@"+attr.Name.Local] = attr.Value }
			if len(stack) == 0 {
				if root != nil { return nil, errors.New("XML response contains multiple root elements") }
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.children[node.name] = append(parent.children[node.name], node)
			}
			stack = append(stack, node)
		case xml.CharData:
			if len(stack) > 0 { stack[len(stack)-1].text.Write([]byte(typed)) }
		case xml.EndElement:
			if len(stack) == 0 { return nil, errors.New("unexpected XML closing element") }
			stack = stack[:len(stack)-1]
		case xml.Directive:
			return nil, errors.New("XML directives and DTD are not allowed")
		case xml.ProcInst:
			if !strings.EqualFold(typed.Target, "xml") { return nil, errors.New("XML processing instructions are not allowed") }
		}
	}
	if root == nil || len(stack) != 0 { return nil, errors.New("XML response is empty or incomplete") }
	return map[string]any{root.name: root.value()}, nil
}

func (n *xmlNode) value() any {
	text := strings.TrimSpace(n.text.String())
	if len(n.children) == 0 && len(n.attrs) == 0 { return text }
	result := make(map[string]any, len(n.children)+len(n.attrs)+1)
	for key, value := range n.attrs { result[key] = value }
	for key, children := range n.children {
		if len(children) == 1 { result[key] = children[0].value(); continue }
		items := make([]any, 0, len(children))
		for _, child := range children { items = append(items, child.value()) }
		result[key] = items
	}
	if text != "" { result["#text"] = text }
	return result
}
