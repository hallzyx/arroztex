package main

import "testing"

func TestStorage(t *testing.T) {
	s := &storage{dir: t.TempDir()}
	defer s.close()
	db, e := s.open()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("INSERT INTO workspaces(name) VALUES(?)", "Atlas"); e != nil {
		t.Fatal(e)
	}
	s.close()
	db, e = s.open()
	if e != nil {
		t.Fatal(e)
	}
	var name string
	if e = db.QueryRow("SELECT name FROM workspaces").Scan(&name); e != nil || name != "Atlas" {
		t.Fatal(name, e)
	}
	if _, e = db.Exec("INSERT INTO snapshots(workspace,saved,snapshot,summary) VALUES(2,'',X'01','')"); e == nil {
		t.Fatal("missing foreign key")
	}
	if _, e = db.Exec("PRAGMA user_version=42"); e != nil {
		t.Fatal(e)
	}
	s.close()
	if _, e = s.open(); e == nil {
		t.Fatal("accepted newer schema")
	}
}
