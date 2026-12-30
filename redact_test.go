package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRedactionContract(t *testing.T) {
	for _, tc := range []struct {
		input, output string
		json          bool
		count         int
	}{
		{"mode=test\r\nexport API_KEY='PRIVATE'\r\nCookie: PRIVATE; demo=1\r\n", "mode=test\r\nexport API_KEY=[REDACTED]\r\nCookie: [REDACTED]\r\n", false, 2},
		{`{"keep": 12345678901234567890,"demo":[{"pass\u0077ord":"PRIVATE","password":{"x":"PRIVATE"}},{"cookie":false}]}`, `{"keep": 12345678901234567890,"demo":[{"pass\u0077ord":"[REDACTED]","password":"[REDACTED]"},{"cookie":"[REDACTED]"}]}`, true, 3},
		{"test=1\n", "test=1\n", false, 0},
	} {
		b := []byte(tc.input)
		p, edits, out, err := propose("private-name", b, tc.json)
		if err != nil || string(out) != tc.output || string(b) != tc.input || len(edits) != tc.count {
			t.Fatal(err, string(out), edits)
		}
		blob, _ := json.Marshal(RedactionPreview{Edits: edits})
		if strings.Contains(string(blob), "PRIVATE") || strings.Contains(string(blob), "private-name") {
			t.Fatal("preview leak")
		}
		if !tc.json && tc.count > 0 && edits[0].Line != 2 {
			t.Fatal(edits)
		}
		_, again, b2, e := propose("private-name", out, tc.json)
		if e != nil || len(again) != 0 || !bytes.Equal(out, b2) {
			t.Fatal("non-idempotent")
		}
		if tc.count == 0 {
			continue
		}
		if _, e = p.rebuild("other", b); e == nil {
			t.Fatal("wrong source")
		}
		if _, e = p.rebuild("private-name", append(b, ' ')); e == nil {
			t.Fatal("changed input")
		}
		p.after[1]++
		if _, e = p.rebuild("private-name", b); e == nil {
			t.Fatal("output changed")
		}
	}
}
func TestRedactionLimits(t *testing.T) {
	for _, s := range []string{"password=\"unfinished\nrest", "TOKEN=value\\\nnext", "PRIVATE_KEY=-----BEGIN PRIVATE KEY-----", "password=|\n value", "x\x00y", strings.Repeat("secret=x\n", 501), strings.Repeat("x", maxOne+1)} {
		if _, _, _, e := propose("x", []byte(s), false); e == nil {
			t.Fatal("unsupported input")
		}
	}
	for _, s := range []string{"{}{}", strings.Repeat("[", 70) + strings.Repeat("]", 70)} {
		if _, _, _, e := propose("x", []byte(s), true); e == nil {
			t.Fatal("invalid JSON accepted")
		}
	}
}
