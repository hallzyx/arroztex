package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

const packBytes = 64 << 10

var errPack = errors.New("Paquete no válido. Revisa el formato, los campos y los límites.")
var errPackSchema = errors.New("La versión del paquete no es compatible. Usa el esquema 1.")

type PackText struct{ ES, EN string }
type PackMapping struct{ Label, Category string }
type Pack struct {
	ID, Name, Author   string
	Revision           int
	Labels, Categories map[string]PackText
	Mappings           map[string]PackMapping
}

// Accept exactly three object levels. Preserve case and reject duplicate keys
// before decoding any fields into structs.
func packObject(d *json.Decoder, depth int) (map[string]any, error) {
	start, e := d.Token()
	if e != nil || start != json.Delim('{') {
		return nil, errPack
	}
	m := map[string]any{}
	for d.More() {
		token, e := d.Token()
		key, ok := token.(string)
		if e != nil || !ok || key == "" || len(key) > 32 || m[key] != nil || len(m) >= 32 {
			return nil, errPack
		}
		if depth == 0 && (key == "labels" || key == "categories" || key == "mappings") || depth == 1 {
			obj, e := packObject(d, depth+1)
			if e != nil {
				return nil, e
			}
			m[key] = obj
		} else {
			value, e := d.Token()
			if e != nil {
				return nil, errPack
			}
			switch v := value.(type) {
			case string:
				if v == "" || len(v) > 96 || v != strings.TrimSpace(v) || strings.ContainsRune(v, utf8.RuneError) {
					return nil, errPack
				}
			case json.Number:
				if depth != 0 || (key != "schema" && key != "revision") {
					return nil, errPack
				}
			default:
				return nil, errPack
			}
			m[key] = value
		}
	}
	end, e := d.Token()
	if e != nil || end != json.Delim('}') {
		return nil, errPack
	}
	return m, nil
}
func packField(m map[string]any, k string) string { s, _ := m[k].(string); return s }
func packTexts(v any, limit int) map[string]PackText {
	m, _ := v.(map[string]any)
	if len(m) == 0 || len(m) > limit {
		return nil
	}
	out := map[string]PackText{}
	for k, v := range m {
		pair, _ := v.(map[string]any)
		t := PackText{packField(pair, "es"), packField(pair, "en")}
		if len(pair) != 2 || t.ES == "" || t.EN == "" {
			return nil
		}
		out[k] = t
	}
	return out
}

func decodePack(data []byte) (Pack, error) {
	if len(data) > packBytes || !utf8.Valid(data) {
		return Pack{}, errPack
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	m, e := packObject(d, 0)
	if e != nil || len(m) != 8 {
		return Pack{}, errPack
	}
	if _, e = d.Token(); e != io.EOF {
		return Pack{}, errPack
	}
	if m["schema"] != json.Number("1") {
		return Pack{}, errPackSchema
	}
	revision, _ := m["revision"].(json.Number)
	rev, e := revision.Int64()
	if e != nil || rev < 1 || rev > 999999 {
		return Pack{}, errPack
	}
	p := Pack{ID: packField(m, "id"), Name: packField(m, "name"), Author: packField(m, "author"), Revision: int(rev), Labels: packTexts(m["labels"], 32), Categories: packTexts(m["categories"], 16), Mappings: map[string]PackMapping{}}
	mappings, _ := m["mappings"].(map[string]any)
	if p.ID == "" || len(p.ID) > 32 || p.Name == "" || p.Author == "" || p.Labels == nil || p.Categories == nil || len(mappings) == 0 {
		return Pack{}, errPack
	}
	for id, raw := range mappings {
		pair, _ := raw.(map[string]any)
		link := PackMapping{packField(pair, "label"), packField(pair, "category")}
		if len(pair) != 2 || link.Label == "" || link.Category == "" {
			return Pack{}, errPack
		}
		p.Mappings[id] = link
	}
	return p, nil
}
