package main

import (
	"strings"
	"testing"
)

func TestPackLifecycle(t *testing.T) {
	a := testApp(t)
	id, e := a.SaveWorkspace(0, "Existing")
	if e != nil {
		t.Fatal(e)
	}
	if s, e := a.DisplayPacks(); e != nil || s.Current != nil {
		t.Fatal(s, e)
	}
	draft, _ := a.PreviewPack(true, "es")
	if _, e = a.ChangePack("activate", "", draft.Ticket, "bad"); e != errPackState {
		t.Fatal("forged digest")
	}
	s, e := a.ChangePack("activate", "", draft.Ticket, draft.Digest)
	if e != nil || !s.Enabled || s.Current.Pack.ID != "pack.study" {
		t.Fatal(s, e)
	}
	if _, e = a.ChangePack("activate", s.Token, draft.Ticket, draft.Digest); e != errPackState {
		t.Fatal("replay")
	}
	if _, e = a.ChangePack("remove", "", 0, ""); e != errPackState {
		t.Fatal("stale window")
	}
	b := new(App)
	b.store.dir = a.store.dir
	s, e = b.DisplayPacks()
	if e != nil || !s.Enabled || s.Current.Digest != draft.Digest {
		t.Fatal("restart", e)
	}
	s, e = b.ChangePack("disable", s.Token, 0, "")
	if e != nil || s.Enabled {
		t.Fatal("disable", e)
	}
	s, e = a.ChangePack("enable", s.Token, 0, "")
	if e != nil || !s.Enabled {
		t.Fatal("enable", e)
	}
	same, _ := a.PreviewPack(true, "en")
	if _, e = a.ChangePack("activate", s.Token, same.Ticket, same.Digest); e != errPackRevision {
		t.Fatal("non-increasing version")
	}
	next, e := a.preparePack([]byte(strings.Replace(examplePack, `"revision": 1`, `"revision": 2`, 1)), false)
	if e != nil {
		t.Fatal(e)
	}
	s, e = a.ChangePack("activate", s.Token, next.Ticket, next.Digest)
	if e != nil || s.Current.Pack.Revision != 2 || s.Previous.Digest != draft.Digest {
		t.Fatal(s, e)
	}
	s, e = b.ChangePack("rollback", s.Token, 0, "")
	if e != nil || s.Current.Pack.Revision != 1 || s.Previous != nil {
		t.Fatal("rollback", e)
	}
	if _, e = b.ChangePack("remove", s.Token, 0, ""); e != nil {
		t.Fatal(e)
	}
	if s, e = a.DisplayPacks(); e != nil || s.Current != nil || s.Enabled {
		t.Fatal("not removed")
	}
	if rows, e := a.Workspaces(); e != nil || len(rows) != 1 || rows[0].ID != id {
		t.Fatal("project lost")
	}
}
func TestPackTransaction(t *testing.T) {
	a := testApp(t)
	d, _ := a.PreviewPack(true, "en")
	s, e := a.ChangePack("activate", "", d.Ticket, d.Digest)
	if e != nil {
		t.Fatal(e)
	}
	db, e := a.packDB(false)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec("DELETE FROM packs"); e != nil {
		t.Fatal(e)
	}
	if e = tx.Rollback(); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TRIGGER stop_write BEFORE INSERT ON packs BEGIN SELECT RAISE(ABORT,'test'); END"); e != nil {
		t.Fatal(e)
	}
	if _, e = a.ChangePack("disable", s.Token, 0, ""); e != errPackStore {
		t.Fatal("write failure", e)
	}
	after, e := a.DisplayPacks()
	if e != nil || !after.Enabled || s.Token != after.Token {
		t.Fatal("lost good state", e)
	}
	if _, e = db.Exec("UPDATE packs SET data=x'7B'"); e != nil {
		t.Fatal(e)
	}
	if bad, e := a.DisplayPacks(); e != errPackStore || bad.Current != nil {
		t.Fatal("trusted corrupt state")
	}
}
