package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectRemembersItsCode(t *testing.T) {
	a := &App{store: storage{dir: t.TempDir()}}
	// Windows cannot remove the temporary folder while the database is open.
	t.Cleanup(a.store.close)
	id, e := a.SaveWorkspace(0, "Atlas")
	if e != nil {
		t.Fatal(e)
	}
	dir := filepath.Join(t.TempDir(), "codigo")
	if os.Mkdir(dir, 0700) != nil || os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hola\n"), 0600) != nil {
		t.Fatal("fixture")
	}
	r, e := inspectFolder(dir, "es")
	if e != nil {
		t.Fatal(e)
	}
	r.origin = origin{"folder", dir}
	p := a.keep(r)
	info, e := a.RememberSource(p.Key, id)
	if e != nil || info.Name != "codigo" {
		t.Fatal(info, e)
	}
	again, e := a.ReloadSource(id, "es")
	if e != nil || again.Review.Files != 1 {
		t.Fatal(again, e)
	}
	if _, e = a.RememberSource(p.Key, id+9); e == nil {
		t.Fatal("unknown project accepted")
	}
	if e = a.ForgetSource(id); e != nil {
		t.Fatal(e)
	}
	if info, e = a.ProjectSource(id); e != nil || info.Kind != "" {
		t.Fatal(info, e)
	}
}

func TestSessionKeepsResultsAndReportsThem(t *testing.T) {
	a := &App{store: storage{dir: t.TempDir()}}
	// Windows cannot remove the temporary folder while the database is open.
	t.Cleanup(a.store.close)
	id, e := a.SaveWorkspace(0, "Atlas")
	if e != nil {
		t.Fatal(e)
	}
	s, e := a.SaveSession(Session{Workspace: id, Title: "Secretos", Results: []Result{
		{Task: "Buscar claves", Answer: strings.Repeat("ñ", 9000), Status: "pending", Refs: []string{"src/key.js:3"}},
		{Task: "Otra", Answer: "no", Status: "discarded"},
	}})
	if e != nil || len([]rune(s.Results[0].Answer)) != answerChars {
		t.Fatal(e)
	}
	list, e := a.Sessions(id)
	if e != nil || len(list[0].Results) != 2 {
		t.Fatal(list, e)
	}
	report := sessionReport("Atlas", list[0], false, "es")
	if strings.Contains(report, "key.js") || !strings.Contains(report, "Archivo F001, línea 3") || strings.Contains(report, "Otra") {
		t.Fatal(report)
	}
	if !strings.Contains(sessionReport("Atlas", list[0], true, "en"), "src/key.js:3") {
		t.Fatal("names not included")
	}
	s.Results[0].Status = "verified"
	if _, e = a.SaveSession(s); e == nil {
		t.Fatal("unknown status accepted")
	}
}

func TestAgentReferences(t *testing.T) {
	r := &agentRun{files: []sourceFile{{"a.js", ""}, {"b.js", ""}, {"c.js", ""}}}
	r.view.Calls = []AgentCall{{Tool: "read_file", Input: `{"path":"b.js"}`}}
	got := strings.Join(r.references("Ver a.js:12 y d.js:4"), ",")
	if got != "a.js:12,b.js" {
		t.Fatal(got)
	}
}
