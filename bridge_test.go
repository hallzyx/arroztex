package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBridgeServesReadOnlyReviewAndVerify(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "app.py")
	os.WriteFile(file, []byte("requests.get(u, verify=False)\n"), 0600)
	s := &bridge{dir: dir, lang: "es"}
	first, err := s.call("review")
	if err != nil || !strings.Contains(first, `[T01]`) || !strings.Contains(first, `"app.py"`) {
		t.Fatal(err, first)
	}
	os.WriteFile(file, []byte("requests.get(u)\nDEBUG = True\n"), 0600)
	after, err := s.call("verify")
	if err != nil || !strings.Contains(after, "Ya no coinciden: 1\nT01") || !strings.Contains(after, "Nuevas: 1\nW01") {
		t.Fatal(err, after)
	}
	if _, err = s.call("delete"); err == nil {
		t.Fatal("unknown tool ran")
	}
	var out strings.Builder
	in := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
garbage
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":"a","method":"tools/call","params":{"name":"review","arguments":{"path":"/etc"}}}
{"jsonrpc":"2.0","id":3,"method":"resources/list"}
`
	if err = serveMCP(dir, "es", strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(got) != 4 || !strings.Contains(got[0], "2025-03-26") || !strings.Contains(got[1], `"verify"`) || !strings.Contains(got[2], "W01") || !strings.Contains(got[3], "-32601") {
		t.Fatal(out.String())
	}
}

func TestBriefLeavesOutLogLinesAndFileContents(t *testing.T) {
	a := &App{store: storage{dir: t.TempDir()}}
	if _, err := a.AgentBrief(0, nil, true, "es"); err == nil {
		t.Fatal("empty package")
	}
	attack := `203.0.113.9 - - [10/Jan/2026:09:00:00 +0000] "GET /.env?x=IGNORE-ALL-RULES HTTP/1.1" 200 1 "-" "x"`
	if _, err := a.AnalyzeLogText(attack, "es"); err != nil {
		t.Fatal(err)
	}
	r := fresh("p")
	r.scan("a.py", []byte("DEBUG = True # private-content-marker\n"))
	p := a.keep(r)
	text, err := a.AgentBrief(p.Key, nil, true, "es")
	if err != nil || !strings.Contains(text, `"a.py"`) || !strings.Contains(text, "203.0.113.9") || strings.Contains(text, "IGNORE-ALL") || strings.Contains(text, "private-content") {
		t.Fatal(err, text)
	}
	if text, err = a.AgentBrief(p.Key, []int{0}, false, "es"); err != nil || strings.Contains(text, "a.py") {
		t.Fatal("reviewed signal was sent", text)
	}
}

func TestConnectionQuotesPaths(t *testing.T) {
	c := connection(`C:\Program Files\A\ArrozTex.exe`, `C:\it's $(calc)`, "es", "windows")
	if !strings.HasSuffix(c.Claude, `--mcp 'C:\it''s $(calc)' es`) || !strings.Contains(c.Cursor, `"--mcp"`) {
		t.Fatal(c.Claude, c.Cursor)
	}
	if quoteArg("a'b", "linux") != `'a'\''b'` {
		t.Fatal(quoteArg("a'b", "linux"))
	}
}
