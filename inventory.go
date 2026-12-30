package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	inventoryBytes  = 4 << 20
	inventoryDepth  = 32
	inventoryTokens = 200000
	inventoryString = 8192
	inventoryLabel  = 256
	inventoryNodes  = 2000
	inventoryEdges  = 10000
)

var (
	errInventory      = errors.New("Inventario CycloneDX JSON no válido.")
	errInventorySpec  = errors.New("Usa CycloneDX JSON 1.5 o 1.6.")
	errInventoryLimit = errors.New("El inventario supera los límites de lectura.")
)

type Component struct {
	Incoming, Outgoing                 []int
	Cluster, Cycle                     int
	Self, Isolated                     bool
	ID                                 int
	Name, Group, Type, Version, Origin string
	MissingRef, DuplicateRef           bool
	ref                                string
}
type declaration struct {
	from    string
	targets []string
}
type Inventory struct {
	Key                int
	Demo               bool
	Stats              GraphStats
	Spec               string
	Nodes              []Component
	Services, Provides int
	declarations       []declaration
}

// Count every token, including ignored fields. Reject duplicate JSON keys
// instead of letting a second declaration silently override an earlier one.
type inventoryReader struct {
	d      *json.Decoder
	tokens int
}

func (r *inventoryReader) token() (any, error) {
	r.tokens++
	if r.tokens > inventoryTokens {
		return nil, errInventoryLimit
	}
	t, e := r.d.Token()
	if e != nil || t == nil {
		return nil, errInventory
	}
	if s, ok := t.(string); ok && len(s) > inventoryString {
		return nil, errInventoryLimit
	}
	return t, nil
}
func (r *inventoryReader) value(depth int) (any, error) {
	t, e := r.token()
	if e != nil {
		return nil, e
	}
	delim, isContainer := t.(json.Delim)
	if !isContainer {
		return t, nil
	}
	if depth >= inventoryDepth {
		return nil, errInventoryLimit
	}
	obj := map[string]any{}
	var list []any
	for r.d.More() {
		var key string
		if delim == '{' {
			k, e := r.token()
			if e != nil {
				return nil, e
			}
			var ok bool
			key, ok = k.(string)
			if !ok || obj[key] != nil {
				return nil, errInventory
			}
		}
		v, e := r.value(depth + 1)
		if e != nil {
			return nil, e
		}
		if delim == '{' {
			obj[key] = v
		} else {
			list = append(list, v)
		}
	}
	if _, e = r.token(); e != nil {
		return nil, e
	}
	if delim == '{' {
		return obj, nil
	}
	return list, nil
}

func inventoryText(v any, required bool) (string, error) {
	if v == nil && !required {
		return "", nil
	}
	s, ok := v.(string)
	if !ok || (required && s == "") || strings.TrimSpace(s) != s || strings.IndexFunc(s, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == utf8.RuneError
	}) >= 0 {
		return "", errInventory
	}
	if len(s) > inventoryLabel {
		return "", errInventoryLimit
	}
	return s, nil
}
func inventoryList(v any) ([]any, error) {
	if v == nil {
		return nil, nil
	}
	a, ok := v.([]any)
	if !ok {
		return nil, errInventory
	}
	return a, nil
}
func (b *Inventory) component(v any, origin string) error {
	if len(b.Nodes) >= inventoryNodes {
		return errInventoryLimit
	}
	m, ok := v.(map[string]any)
	if !ok {
		return errInventory
	}
	n := Component{ID: len(b.Nodes) + 1, Origin: origin}
	for _, f := range []struct {
		key      string
		out      *string
		required bool
	}{
		{"type", &n.Type, true}, {"name", &n.Name, true}, {"version", &n.Version, false}, {"group", &n.Group, false}, {"bom-ref", &n.ref, false},
	} {
		s, e := inventoryText(m[f.key], f.required)
		if e != nil {
			return e
		}
		*f.out = s
	}
	n.MissingRef = n.ref == ""
	b.Nodes = append(b.Nodes, n)
	children, e := inventoryList(m["components"])
	if e != nil {
		return e
	}
	for _, child := range children {
		if e = b.component(child, "nested"); e != nil {
			return e
		}
	}
	return nil
}
func parseInventory(data []byte) (Inventory, error) {
	var b Inventory
	if len(data) > inventoryBytes {
		return Inventory{}, errInventoryLimit
	}
	if !utf8.Valid(data) {
		return Inventory{}, errInventory
	}
	r := inventoryReader{d: json.NewDecoder(bytes.NewReader(data))}
	r.d.UseNumber()
	v, e := r.value(0)
	if e != nil {
		return Inventory{}, e
	}
	if _, e = r.d.Token(); e != io.EOF {
		return Inventory{}, errInventory
	}
	doc, ok := v.(map[string]any)
	if !ok {
		return Inventory{}, errInventory
	}
	b.Spec, _ = doc["specVersion"].(string)
	if doc["bomFormat"] != "CycloneDX" || (b.Spec != "1.5" && b.Spec != "1.6") {
		return Inventory{}, errInventorySpec
	}
	if raw := doc["metadata"]; raw != nil {
		meta, ok := raw.(map[string]any)
		if !ok {
			return Inventory{}, errInventory
		}
		if root := meta["component"]; root != nil {
			if e = b.component(root, "root"); e != nil {
				return Inventory{}, e
			}
		}
	}
	nodes, e := inventoryList(doc["components"])
	if e != nil {
		return Inventory{}, e
	}
	for _, n := range nodes {
		if e = b.component(n, "list"); e != nil {
			return Inventory{}, e
		}
	}
	if len(b.Nodes) == 0 {
		return Inventory{}, errInventory
	}
	refs := map[string]int{}
	for _, n := range b.Nodes {
		refs[n.ref]++
	}
	for i, n := range b.Nodes {
		b.Nodes[i].DuplicateRef = !n.MissingRef && refs[n.ref] > 1
	}
	services, e := inventoryList(doc["services"])
	if e != nil {
		return Inventory{}, e
	}
	b.Services = len(services)
	deps, e := inventoryList(doc["dependencies"])
	if e != nil {
		return Inventory{}, e
	}
	if len(deps) > inventoryEdges {
		return Inventory{}, errInventoryLimit
	}
	count := 0
	for _, raw := range deps {
		m, ok := raw.(map[string]any)
		if !ok {
			return Inventory{}, errInventory
		}
		from, e := inventoryText(m["ref"], true)
		if e != nil {
			return Inventory{}, e
		}
		targets, e := inventoryList(m["dependsOn"])
		if e != nil {
			return Inventory{}, e
		}
		other, e := inventoryList(m["provides"])
		if e != nil {
			return Inventory{}, e
		}
		b.Provides += len(other)
		count += len(targets)
		if count+b.Provides > inventoryEdges {
			return Inventory{}, errInventoryLimit
		}
		d := declaration{from: from}
		for _, x := range targets {
			dest, e := inventoryText(x, true)
			if e != nil {
				return Inventory{}, e
			}
			d.targets = append(d.targets, dest)
		}
		b.declarations = append(b.declarations, d)
	}
	return b, nil
}
