// Package jsonx reads and writes JSON the way the site's stored data expects:
// object keys keep their order, and text is not HTML-escaped.
package jsonx

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

// Pair is one key of an object, in the order it was written.
type Pair struct {
	Key   string
	Value json.RawMessage
}

// Object reads a JSON object's keys in order; ok is false for anything else.
func Object(raw []byte) (pairs []Pair, ok bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, false
	}
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return nil, false
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, false
		}
		pairs = append(pairs, Pair{k.(string), v})
	}
	if _, err := dec.Token(); err != nil {
		return nil, false
	}
	return pairs, true
}

// Array reads a JSON array; ok is false for anything else.
func Array(raw []byte) (items []json.RawMessage, ok bool) {
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
		return nil, false
	}
	return items, json.Unmarshal(raw, &items) == nil
}

// Blank reports null or an empty string.
func Blank(raw json.RawMessage) bool {
	s := string(raw)
	return s == "null" || s == `""`
}

// Text renders a value for a person; lists are joined with sep.
func Text(raw json.RawMessage, sep string) string {
	if items, ok := Array(raw); ok {
		parts := make([]string, len(items))
		for i, it := range items {
			if string(it) != "null" {
				parts[i] = Text(it, ",")
			}
		}
		return strings.Join(parts, sep)
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case nil:
		return "null"
	}
	return "[object Object]"
}

// Marshal encodes v without escaping <, > and &.
func Marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// Rewrite re-encodes JSON as Marshal would, keeping the order of keys. Of a
// repeated key only the last value is kept.
func Rewrite(raw []byte) ([]byte, error) {
	if pairs, ok := Object(raw); ok {
		at := map[string]int{}
		kept := []Pair{}
		for _, p := range pairs {
			if i, seen := at[p.Key]; seen {
				kept[i].Value = p.Value
				continue
			}
			at[p.Key] = len(kept)
			kept = append(kept, p)
		}
		var b bytes.Buffer
		b.WriteByte('{')
		for i, p := range kept {
			key, err := Marshal(p.Key)
			if err != nil {
				return nil, err
			}
			value, err := Rewrite(p.Value)
			if err != nil {
				return nil, err
			}
			if i > 0 {
				b.WriteByte(',')
			}
			b.Write(key)
			b.WriteByte(':')
			b.Write(value)
		}
		b.WriteByte('}')
		return b.Bytes(), nil
	}
	if items, ok := Array(raw); ok {
		parts := make([][]byte, len(items))
		for i, it := range items {
			var err error
			if parts[i], err = Rewrite(it); err != nil {
				return nil, err
			}
		}
		return append(append([]byte{'['}, bytes.Join(parts, []byte{','})...), ']'), nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return Marshal(v)
}
