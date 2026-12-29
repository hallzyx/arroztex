package main

import "testing"

func testApp(t *testing.T) *App {
	a := new(App)
	a.store.dir = t.TempDir()
	t.Cleanup(a.store.close)
	return a
}
func TestProjects(t *testing.T) {
	a := testApp(t)
	id, e := a.SaveWorkspace(0, "Atlas")
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"   ", "aTlas", "a\nb"} {
		if _, e = a.SaveWorkspace(0, name); e == nil {
			t.Fatal(name)
		}
	}
	if _, e = a.SaveWorkspace(id, "O'Brian"); e != nil {
		t.Fatal(e)
	}
	a.store.close()
	ws, e := a.Workspaces()
	if e != nil || len(ws) != 1 || ws[0].Name != "O'Brian" {
		t.Fatal(ws, e)
	}
	if a.DeleteWorkspace(id, "Atlas") == nil {
		t.Fatal("stale delete")
	}
	if e = a.DeleteWorkspace(id, ws[0].Name); e != nil {
		t.Fatal(e)
	}
	ws, e = a.Workspaces()
	if e != nil || len(ws) != 0 {
		t.Fatal(ws, e)
	}
}
