package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const exampleHAR = `{"log":{"_extra":"PRIVATE","entries":[{"request":{"method":"POST","url":"https://PRIVATE.test/?x=PRIVATE","headers":[{"name":"Authorization","value":"PRIVATE"}],"queryString":[{"name":"x","value":"PRIVATE"}],"postData":{"text":"PRIVATE"}},"response":{"status":201,"cookies":[{"value":"PRIVATE"}],"content":{"text":"PRIVATE"},"redirectURL":"PRIVATE"},"serverIPAddress":"PRIVATE"},{"request":{"method":"PRIVATE"},"response":{"status":999}}]}}`

func TestHARCopy(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "original.har")
	if err := os.WriteFile(src, []byte(exampleHAR), 0600); err != nil {
		t.Fatal(err)
	}
	r, e := inspect(src)
	if e != nil || r.Capture == nil {
		t.Fatal(e)
	}
	c := r.Capture
	if c.Entries != 2 || c.Bodies != 2 || c.Headers != 1 || c.Parameters != 1 || c.Cookies != 1 || len(r.Findings) != 1 {
		t.Fatal(c)
	}
	for _, opts := range []HAROptions{{}, {true, false}, {false, true}, {true, true}} {
		b, p, err := c.build(opts)
		if err != nil || !json.Valid(b) || bytes.Contains(b, []byte("PRIVATE")) || bytes.Contains([]byte(p.Sample), []byte("PRIVATE")) {
			t.Fatal(p, err)
		}
		if bytes.Contains(b, []byte("POST")) != opts.Methods || bytes.Contains(b, []byte("201")) != opts.Statuses || p.Bytes != len(b) {
			t.Fatal(p)
		}
	}
	opts := HAROptions{true, true}
	b, p, _ := c.build(opts)
	dst := filepath.Join(dir, "copy.har")
	if _, err := saveHAR(src, c, opts, p.Digest); err == nil {
		t.Fatal("overwrote input")
	}
	if _, err := saveHAR(dst, c, HAROptions{}, p.Digest); err == nil {
		t.Fatal("stale preview")
	}
	if n, err := saveHAR(dst, c, opts, p.Digest); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if _, err := saveHAR(dst, c, opts, p.Digest); err == nil {
		t.Fatal("overwrote copy")
	}
	got, _ := os.ReadFile(dst)
	original, _ := os.ReadFile(src)
	if !bytes.Equal(got, b) || string(original) != exampleHAR {
		t.Fatal("unexpected disk contents")
	}
}
func TestHARCopyLimits(t *testing.T) {
	r := fresh("session")
	r.Archive = true
	r.scan("trace.har", []byte(exampleHAR))
	if r.Capture != nil || len(r.Findings) != 1 {
		t.Fatal("archive copy exposed")
	}
	c, _, _ := parseHAR([]byte(`{"log":{"entries":[{"request":{}}]}}`), true)
	if _, _, e := c.build(HAROptions{}); e == nil {
		t.Fatal("incomplete entry")
	}
	c = &Capture{Entries: maxCopyEntries, rows: make([]harRow, maxCopyEntries)}
	if _, _, e := c.build(HAROptions{}); e != nil {
		t.Fatal(e)
	}
	c.TooLarge = true
	if _, _, e := c.build(HAROptions{}); e == nil {
		t.Fatal("oversized")
	}
}

func TestHARDesktop(t *testing.T) {
	a := new(App)
	p := a.DemoHAR()
	if !p.Review.Demo || p.Review.Capture == nil || p.Review.Capture.Entries != 3 {
		t.Fatal(p)
	}
	v, err := a.PreviewHAR(p.Key, HAROptions{})
	if err != nil || v.Methods != 0 || v.Statuses != 0 || v.Digest == "" {
		t.Fatal(err, v)
	}
	if _, err = a.SaveHAR(p.Key, HAROptions{Methods: true}, v.Digest, "en"); err == nil {
		t.Fatal("stale preview accepted")
	}
	if _, err = a.PreviewHAR(a.Demo().Key, HAROptions{}); err == nil {
		t.Fatal("non-HAR accepted")
	}
	a.CloseReview(p.Key)
	if _, err = a.PreviewHAR(p.Key, HAROptions{}); err == nil {
		t.Fatal("expired review accepted")
	}
}
