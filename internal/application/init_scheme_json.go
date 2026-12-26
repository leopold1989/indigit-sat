package application

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func rewriteInitSchemeJSON(raw []byte, id, name string) ([]byte, error) {
	if id == "" && name == "" {
		return ensureTrailingNewline(raw), nil
	}
	obj, err := parseOrderedJSONObject(raw)
	if err != nil {
		return nil, err
	}
	if id != "" {
		encoded, err := marshalJSONString(id)
		if err != nil {
			return nil, err
		}
		if err := obj.set("id", encoded); err != nil {
			return nil, err
		}
	}
	if name != "" {
		encoded, err := marshalJSONString(name)
		if err != nil {
			return nil, err
		}
		if err := obj.set("name", encoded); err != nil {
			return nil, err
		}
	}
	return obj.marshalIndent()
}

func ensureTrailingNewline(raw []byte) []byte {
	if len(raw) == 0 {
		return []byte{'\n'}
	}
	if raw[len(raw)-1] == '\n' {
		out := make([]byte, len(raw))
		copy(out, raw)
		return out
	}
	out := make([]byte, len(raw)+1)
	copy(out, raw)
	out[len(raw)] = '\n'
	return out
}

func marshalJSONString(value string) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

type orderedJSONObject struct {
	keys []string
	vals []json.RawMessage
}

func parseOrderedJSONObject(raw []byte) (*orderedJSONObject, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("JSON 无法解析: %w", err)
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, fmt.Errorf("方案 JSON 必须是对象")
	}
	obj := &orderedJSONObject{}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("JSON 无法解析: %w", err)
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("方案 JSON 的键必须是字符串")
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, fmt.Errorf("JSON 无法解析: %w", err)
		}
		obj.keys = append(obj.keys, key)
		obj.vals = append(obj.vals, val)
	}
	end, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("JSON 无法解析: %w", err)
	}
	if delim, ok := end.(json.Delim); !ok || delim != '}' {
		return nil, fmt.Errorf("方案 JSON 必须是对象")
	}
	if dec.More() {
		return nil, fmt.Errorf("JSON 含有多余内容")
	}
	return obj, nil
}

func (o *orderedJSONObject) set(key string, value json.RawMessage) error {
	for i, existing := range o.keys {
		if existing == key {
			o.vals[i] = value
			return nil
		}
	}
	return fmt.Errorf("方案 JSON 缺少 %s", key)
}

func (o *orderedJSONObject) marshalIndent() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("{\n")
	for i, key := range o.keys {
		keyJSON, err := marshalJSONString(key)
		if err != nil {
			return nil, err
		}
		buf.WriteString("  ")
		buf.Write(keyJSON)
		buf.WriteString(": ")
		var indented bytes.Buffer
		if err := json.Indent(&indented, compactJSON(o.vals[i]), "  ", "  "); err != nil {
			return nil, err
		}
		buf.Write(indented.Bytes())
		if i < len(o.keys)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("}\n")
	return buf.Bytes(), nil
}

func compactJSON(raw json.RawMessage) []byte {
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return raw
	}
	return buf.Bytes()
}
