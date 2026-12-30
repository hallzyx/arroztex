package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const maxCopyEntries = 5000

type harSide struct {
	Headers     []struct{ Name, Value string }
	Cookies     []struct{ Value string }
	QueryString []json.RawMessage
	PostData    json.RawMessage
	Content     struct{ Text json.RawMessage }
	Method      string
	Status      int
}
type harRow struct {
	Method string
	Status int
}

// Only counts and normalized metadata survive the import.
type Capture struct {
	Entries, Headers, Cookies, Parameters, Bodies int
	Incomplete, TooLarge                          bool
	rows                                          []harRow
}
type HAROptions struct{ Methods, Statuses bool }
type HARPreview struct {
	Sample, Digest           string
	Bytes, Methods, Statuses int
}

func parseHAR(data []byte, standalone bool) (*Capture, []int, error) {
	var doc struct {
		Log struct{ Entries []json.RawMessage }
	}
	if json.Unmarshal(data, &doc) != nil || doc.Log.Entries == nil {
		return nil, nil, errors.New("invalid HAR")
	}
	entries := doc.Log.Entries
	c := &Capture{Entries: len(entries), TooLarge: len(entries) > maxCopyEntries}
	var sessions []int
	for i, b := range entries {
		var entry struct{ Request, Response *harSide }
		if json.Unmarshal(b, &entry) != nil {
			return nil, nil, errors.New("invalid HAR entry")
		}
		if entry.Request == nil || entry.Response == nil {
			c.Incomplete = true
		}
		exposed := false
		for _, side := range []*harSide{entry.Request, entry.Response} {
			if side == nil {
				continue
			}
			c.Headers += len(side.Headers)
			c.Cookies += len(side.Cookies)
			c.Parameters += len(side.QueryString)
			if len(side.PostData) > 0 {
				c.Bodies++
			}
			if len(side.Content.Text) > 0 {
				c.Bodies++
			}
			for _, v := range side.Cookies {
				if sensitive(v.Value) {
					exposed = true
				}
			}
			for _, h := range side.Headers {
				switch strings.ToLower(strings.TrimSpace(h.Name)) {
				case "authorization", "proxy-authorization", "cookie", "set-cookie", "x-api-key", "x-csrf-token":
					if sensitive(h.Value) {
						exposed = true
					}
				}
			}
		}
		if exposed {
			sessions = append(sessions, i+1)
		}
		if !standalone || c.Incomplete || c.TooLarge {
			continue
		}
		var row harRow
		switch m := entry.Request.Method; m {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "CONNECT", "TRACE":
			row.Method = m
		}
		if n := entry.Response.Status; n >= 100 && n <= 599 {
			row.Status = n
		}
		c.rows = append(c.rows, row)
	}
	return c, sessions, nil
}

// Construct a new HAR from a fixed schema. Never copy arbitrary JSON fields.
func (c *Capture) build(opts HAROptions) ([]byte, HARPreview, error) {
	var p HARPreview
	if c == nil || c.Incomplete || c.TooLarge || c.Entries != len(c.rows) {
		return nil, p, errors.New("No se puede generar esta copia HAR.")
	}
	var buf bytes.Buffer
	buf.WriteString(`{"log":{"version":"1.2","creator":{"name":"ArrozTex","version":"0.5.0"},"entries":[`)
	for i, row := range c.rows {
		if i > 0 {
			buf.WriteByte(',')
		}
		method, status := "GET", 0
		if opts.Methods && row.Method != "" {
			method = row.Method
			p.Methods++
		}
		if opts.Statuses && row.Status != 0 {
			status = row.Status
			p.Statuses++
		}
		start := buf.Len()
		fmt.Fprintf(&buf, `{"startedDateTime":"2000-01-01T00:00:00Z","time":0,"request":{"method":%q,"url":"https://redacted.invalid/%d","httpVersion":"HTTP/1.1","cookies":[],"headers":[],"queryString":[],"headersSize":-1,"bodySize":0},"response":{"status":%d,"statusText":"","httpVersion":"HTTP/1.1","cookies":[],"headers":[],"content":{"size":0,"mimeType":"application/octet-stream"},"redirectURL":"","headersSize":-1,"bodySize":0},"cache":{},"timings":{"send":0,"wait":0,"receive":0}}`, method, i+1, status)
		if i == 0 {
			var sample bytes.Buffer
			if e := json.Indent(&sample, buf.Bytes()[start:], "", "  "); e != nil {
				return nil, p, e
			}
			p.Sample = sample.String()
		}
	}
	buf.WriteString("]}}")
	if buf.Len() > maxOne {
		return nil, p, errors.New("No se puede generar esta copia HAR.")
	}
	p.Bytes = buf.Len()
	p.Digest = fmt.Sprintf("%x", sha256.Sum256(buf.Bytes()))
	return buf.Bytes(), p, nil
}

func saveHAR(path string, c *Capture, opts HAROptions, digest string) (int, error) {
	b, p, err := c.build(opts)
	if err != nil || digest != p.Digest {
		return 0, errors.New("Vuelve a consultar la vista previa.")
	}
	// Read from the same handle so a path substitution cannot change what we verify.
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return 0, errors.New("Usa un nombre nuevo en una carpeta con permiso de escritura.")
	}
	failed := errors.New("No se pudo verificar la copia. No la compartas.")
	defer func() {
		if f != nil {
			f.Close()
		}
	}()
	if _, err = f.Write(b); err != nil || f.Sync() != nil {
		return 0, failed
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return 0, failed
	}
	read, err := io.ReadAll(io.LimitReader(f, maxOne+1))
	if err != nil || !bytes.Equal(read, b) {
		return 0, failed
	}
	r := fresh("copy.har")
	r.scan("copy.har", read)
	if r.Files != 1 || r.Capture == nil || r.Capture.Entries != c.Entries || len(r.Findings) != 0 || r.Skipped != 0 || r.Truncated != 0 {
		return 0, failed
	}
	err = f.Close()
	f = nil
	if err != nil {
		return 0, failed
	}
	return r.Capture.Entries, nil
}
