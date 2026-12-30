package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditsNeedApprovalStayInsideAndUndo(t *testing.T) {
	a := &App{store: storage{dir: t.TempDir()}}
	dir := t.TempDir()
	original := "uno\r\npassword = \"Synthetic-12345\"\r\ntres\r\n"
	file := filepath.Join(dir, "app.conf")
	if os.WriteFile(file, []byte(original), 0600) != nil {
		t.Fatal("fixture")
	}
	r, e := inspectFolder(dir, "es")
	if e != nil {
		t.Fatal(e)
	}
	r.origin = origin{"folder", dir}
	p := a.keep(r)
	ask := func(args string) string { return a.propose(p.Key, p.Review.source, args, "es") }
	for _, bad := range []string{
		`{"path":"../app.conf","start":1,"end":1,"text":"x"}`,
		`{"path":"app.conf","start":9,"end":9,"text":"x"}`,
		`{"path":"app.conf","start":1,"end":1,"text":"a\u202eb"}`,
		`{"path":"app.conf","start":2,"end":2,"text":"[oculto]"}`,
		`{"path":"app.conf","start":1,"end":1,"text":"a\u2028b"}`,
	} {
		if out := ask(bad); strings.Contains(out, "registrada") {
			t.Fatal("accepted", bad, out)
		}
	}
	out := ask(`{"path":"app.conf","start":2,"end":2,"text":"password = ${APP_PASSWORD}","reason":"Sacar la clave"}`)
	if !strings.Contains(out, "registrada") || strings.Contains(out, "Synthetic") {
		t.Fatal(out)
	}
	read := func() string { b, _ := os.ReadFile(file); return string(b) }
	if read() != original {
		t.Fatal("wrote before approval")
	}
	id := a.Edits(p.Key)[0].ID
	if _, e = a.ApplyEdit(id); e != nil {
		t.Fatal(e)
	}
	if read() != "uno\r\npassword = ${APP_PASSWORD}\r\ntres\r\n" {
		t.Fatalf("%q", read())
	}
	if _, e = a.ApplyEdit(id); e == nil {
		t.Fatal("applied twice")
	}
	if _, e = a.UndoEdit(id); e != nil || read() != original {
		t.Fatal(e)
	}
	// Someone else edits the line: the proposal no longer applies.
	os.WriteFile(file, []byte("uno\r\nother\r\ntres\r\n"), 0600)
	if _, e = a.ApplyEdit(id); e != errEditStale {
		t.Fatal(e)
	}
	backups, _ := os.ReadDir(filepath.Join(a.store.dir, "backups"))
	if len(backups) != 1 {
		t.Fatal("no backup", len(backups))
	}
}

func TestOnlyApprovedOriginsAreEditable(t *testing.T) {
	if editable(origin{"github", "https://github.com/a/b"}) || editable(origin{"file", "x.zip"}) || editable(origin{"demo", ""}) {
		t.Fatal("read-only origin accepted")
	}
	if !strings.Contains(string(toolSet(true)), "propose_edit") || strings.Contains(string(toolSet(false)), "propose_edit") {
		t.Fatal("tool permission")
	}
}

func TestAgentProposesAndFollowsUp(t *testing.T) {
	a := testApp(t)
	a.ctx = context.Background()
	dir := t.TempDir()
	if os.WriteFile(filepath.Join(dir, "compose.yml"), []byte("services:\n  app:\n    image: demo:latest\n"), 0600) != nil {
		t.Fatal("fixture")
	}
	r, e := inspectFolder(dir, "es")
	if e != nil {
		t.Fatal(e)
	}
	r.origin = origin{"folder", dir}
	review := a.keep(r).Key
	n := 0
	a.transport = transport(func(req *http.Request) (*http.Response, error) {
		n++
		if n == 1 {
			return agentReply(`{"role":"assistant","content":null,"tool_calls":[{"id":"1","type":"function","function":{"name":"propose_edit","arguments":"{\"path\":\"compose.yml\",\"start\":3,\"end\":3,\"text\":\"    image: demo:1.2\",\"reason\":\"pin\"}"}},{"id":"2","type":"function","function":{"name":"add_task","arguments":"{\"title\":\"Fijar el digest\"}"}}]}`), nil
		}
		return agentReply(`{"role":"assistant","content":"Propuesto en compose.yml:3."}`), nil
	})
	preview, e := a.PreviewAgent(review, "Fijar versiones", "es", true)
	if e != nil {
		t.Fatal(e)
	}
	v, e := a.StartAgent(review, "Fijar versiones", mockProvider, preview, "es", true)
	if e == nil {
		v, e = a.ContinueAgent(v.ID, mockProvider)
	}
	edits := a.Edits(review)
	if e != nil || v.Status != "done" || len(v.Tasks) != 1 || len(edits) != 1 || edits[0].Status != "proposed" || edits[0].Caution != "run" {
		t.Fatal(v, e, edits)
	}
	if v, e = a.FollowUp(v.ID, "¿Algo más?", mockProvider); e != nil || v.Status != "done" || v.Used != 3 {
		t.Fatal(v, e)
	}
}

// Opt-in: a real model proposes a change on a synthetic folder.
func TestLiveEdit(t *testing.T) {
	if os.Getenv("ARROZTEX_LIVE") != "1" {
		t.Skip("set ARROZTEX_LIVE=1 to call the provider")
	}
	a := testApp(t)
	a.ctx = context.Background()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.js"), []byte("const port = 3000;\nconst apiKey = \"Synthetic-Value-123456\";\nmodule.exports = { port, apiKey };\n"), 0600)
	os.WriteFile(filepath.Join(dir, "servicios.yml"), []byte("services:\n  app:\n    image: ejemplo:latest\n    volumes:\n      - /var/run/docker.sock:/var/run/docker.sock\n"), 0600)
	r, e := inspectFolder(dir, "es")
	if e != nil {
		t.Fatal(e)
	}
	r.origin = origin{"folder", dir}
	review := a.keep(r).Key
	provider := Provider{Kind: "vercel", Model: "deepseek/deepseek-v4.1-flash", Key: os.Getenv("ARROZTEX_LIVE_KEY")}
	goal := "Saca la clave del código y quita el acceso al socket de Docker"
	preview, _ := a.PreviewAgent(review, goal, "es", true)
	v, e := a.StartAgent(review, goal, provider, preview, "es", true)
	for e == nil && v.Status == "review" {
		v, e = a.ContinueAgent(v.ID, provider)
	}
	t.Log(e, v.Used, v.Tasks, v.Answer)
	for _, edit := range a.Edits(review) {
		t.Logf("%s:%d-%d [%s]\n-%q\n+%q", edit.Path, edit.Start, edit.End, edit.Reason, edit.Old, edit.New)
		if _, e := a.ApplyEdit(edit.ID); e != nil {
			t.Log("apply:", e)
		}
	}
	for _, name := range []string{"config.js", "servicios.yml"} {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		t.Logf("%s:\n%s", name, b)
	}
}

func TestTwoEditsOnOneFileUndoNewestFirst(t *testing.T) {
	a := &App{store: storage{dir: t.TempDir()}}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\nthree\n"), 0600)
	r, e := inspectFolder(dir, "en")
	if e != nil {
		t.Fatal(e)
	}
	r.origin = origin{"folder", dir}
	p := a.keep(r)
	a.propose(p.Key, p.Review.source, `{"path":"a.txt","start":1,"end":1,"text":"uno\nextra"}`, "en")
	a.propose(p.Key, p.Review.source, `{"path":"a.txt","start":3,"end":3,"text":"tres"}`, "en")
	edits := a.Edits(p.Key)
	for _, edit := range edits {
		if _, e = a.ApplyEdit(edit.ID); e != nil {
			t.Fatal(e)
		}
	}
	read := func() string { b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); return string(b) }
	if read() != "uno\nextra\ntwo\ntres\n" {
		t.Fatalf("%q", read())
	}
	if _, e = a.UndoEdit(edits[0].ID); e != errUndo {
		t.Fatal(e)
	}
	for i := 1; i >= 0; i-- {
		if _, e = a.UndoEdit(edits[i].ID); e != nil {
			t.Fatal(e)
		}
	}
	if read() != "one\ntwo\nthree\n" {
		t.Fatalf("%q", read())
	}
}
