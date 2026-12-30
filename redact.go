package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

const proposalVersion = 1
const maxEdits = 500
const mask = "[REDACTED]"

var (
	errLayout    = errors.New("Formato no admitido o ambiguo. Usa JSON o campos de una línea en texto UTF-8 de hasta 3 MiB.")
	errEdits     = errors.New("La propuesta supera 500 cambios o el tamaño permitido.")
	errStaleCopy = errors.New("La propuesta caducó o el archivo cambió. Vuelve a abrirlo.")
)

type RedactionEdit struct {
	Line          int
	Field, Reason string
}
type RedactionPreview struct {
	Version, Ticket int
	Demo, JSON      bool
	Edits           []RedactionEdit
}
type proposal struct {
	version       int
	source        string
	json          bool
	before, after [32]byte
}
type redactor struct {
	data      []byte
	out       bytes.Buffer
	edits     []RedactionEdit
	pos, line int
}

// Only fixed vocabulary enters the preview. No values, paths or surrounding lines.
func fieldKind(key string) (string, string) {
	k := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(key), "-", "_"))
	switch k {
	case "api_key", "apikey", "x_api_key", "password", "passwd", "secret", "secret_key", "client_secret", "token", "access_token", "refresh_token", "private_key":
		return k, "secret"
	case "authorization", "proxy_authorization", "cookie", "set_cookie", "x_csrf_token":
		return k, "session"
	}
	return "", ""
}
func (r *redactor) replace(start, end int, field, reason, replacement string) error {
	if len(r.edits) >= maxEdits {
		return errEdits
	}
	gap := r.data[r.pos:start]
	r.line += bytes.Count(gap, []byte{'\n'})
	r.out.Write(gap)
	r.edits = append(r.edits, RedactionEdit{r.line, field, reason})
	r.out.WriteString(replacement)
	r.line += bytes.Count(r.data[start:end], []byte{'\n'})
	r.pos = end
	return nil
}

var assignment = regexp.MustCompile(`(?i)^[ \t]*(?:export[ \t]+)?([a-z][a-z0-9_-]*)[ \t]*[:=][ \t]*`)

func (r *redactor) text() error {
	if bytes.Contains(r.data, []byte("-----BEGIN ")) {
		return errLayout
	}
	for offset := 0; offset < len(r.data); {
		stop := bytes.IndexByte(r.data[offset:], '\n')
		if stop < 0 {
			stop = len(r.data)
		} else {
			stop += offset
		}
		row := bytes.TrimSuffix(r.data[offset:stop], []byte{'\r'})
		if bytes.IndexByte(row, '\r') >= 0 {
			return errLayout
		}
		m := assignment.FindSubmatchIndex(row)
		if m != nil {
			field, reason := fieldKind(string(row[m[2]:m[3]]))
			v := strings.TrimSpace(string(row[m[1]:]))
			if field != "" && v != "" && v != mask {
				if strings.HasSuffix(v, "\\") || strings.HasPrefix(v, "|") || strings.HasPrefix(v, ">") || strings.HasPrefix(v, "<<") || strings.HasPrefix(v, "{") || strings.HasPrefix(v, "[") {
					return errLayout
				}
				if v[0] == '"' || v[0] == '\'' || v[0] == 96 {
					if len(v) < 2 || v[len(v)-1] != v[0] || strings.HasPrefix(v, strings.Repeat(v[:1], 3)) {
						return errLayout
					}
				}
				if e := r.replace(offset+m[1], offset+len(row), field, reason, mask); e != nil {
					return e
				}
			}
		}
		offset = stop + 1
	}
	return nil
}

// Walk tokens in source order so duplicate keys, escaping and layout survive.
// A matching object or array is replaced as one value.
func (r *redactor) walk(d *json.Decoder, depth int) error {
	if depth > 64 {
		return errLayout
	}
	tok, err := d.Token()
	if err != nil {
		return errLayout
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	for d.More() {
		if delim == '{' {
			key, e := d.Token()
			if e != nil {
				return errLayout
			}
			name, ok := key.(string)
			if !ok {
				return errLayout
			}
			field, reason := fieldKind(name)
			if field != "" {
				var raw json.RawMessage
				if d.Decode(&raw) != nil {
					return errLayout
				}
				end := int(d.InputOffset())
				var value string
				if string(raw) == "null" || json.Unmarshal(raw, &value) == nil && (value == "" || value == mask) {
					continue
				}
				if e := r.replace(end-len(raw), end, field, reason, `"[REDACTED]"`); e != nil {
					return e
				}
				continue
			}
		}
		if e := r.walk(d, depth+1); e != nil {
			return e
		}
	}
	if _, e := d.Token(); e != nil {
		return errLayout
	}
	return nil
}
func propose(source string, data []byte, isJSON bool) (proposal, []RedactionEdit, []byte, error) {
	if len(data) == 0 || len(data) > maxOne || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return proposal{}, nil, nil, errLayout
	}
	r := redactor{data: data, line: 1, edits: []RedactionEdit{}}
	var e error
	if isJSON {
		if !json.Valid(data) {
			return proposal{}, nil, nil, errLayout
		}
		d := json.NewDecoder(bytes.NewReader(data))
		d.UseNumber()
		e = r.walk(d, 0)
	} else {
		e = r.text()
	}
	if e != nil {
		return proposal{}, nil, nil, e
	}
	r.out.Write(data[r.pos:])
	out := r.out.Bytes()
	if len(out) > maxOne {
		return proposal{}, nil, nil, errEdits
	}
	if isJSON && !json.Valid(out) {
		return proposal{}, nil, nil, errLayout
	}
	return proposal{proposalVersion, source, isJSON, sha256.Sum256(data), sha256.Sum256(out)}, r.edits, out, nil
}
func (p proposal) rebuild(source string, b []byte) ([]byte, error) {
	q, edits, out, e := propose(source, b, p.json)
	if e != nil || q != p || len(edits) == 0 {
		return nil, errStaleCopy
	}
	return out, nil
}
