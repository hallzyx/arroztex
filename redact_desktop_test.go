package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaskedPreview(t *testing.T) {
	a := new(App)
	dir := t.TempDir()
	src := filepath.Join(dir, "private-name.env")
	if e := os.WriteFile(src, []byte("password=PRIVATE_VALUE\n"), 0600); e != nil {
		t.Fatal(e)
	}
	v, e := a.prepareCopy(src, false)
	if e != nil || len(v.Edits) != 1 || v.Edits[0].Field != "password" || v.Ticket == 0 {
		t.Fatal(e, v)
	}
	blob, _ := json.Marshal(v)
	for _, s := range []string{"PRIVATE_VALUE", "private-name", dir} {
		if strings.Contains(string(blob), s) {
			t.Fatal("raw preview")
		}
	}
	next, e := a.PreviewCopy(true, "es")
	if e != nil || !next.Demo || len(next.Edits) != 3 {
		t.Fatal(e, next)
	}
	a.RejectCopy(v.Ticket)
	if a.copyDraft == nil {
		t.Fatal("wrong ticket")
	}
	a.RejectCopy(next.Ticket)
	if a.copyDraft != nil {
		t.Fatal("not discarded")
	}
}
func TestCopyPaths(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "x.txt")
	if e := os.WriteFile(src, []byte("x"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"x.txt", dir + "/../" + filepath.Base(dir) + "/x.txt", dir, src + ":extra", filepath.Join(dir, "missing.txt")} {
		if _, _, err := readCopySource(p); err == nil {
			t.Error(p)
		}
	}
	link := filepath.Join(dir, "linked.txt")
	if os.Symlink(src, link) == nil {
		if _, _, e := readCopySource(link); e == nil {
			t.Fatal("linked input")
		}
		if e := os.Symlink(dir, filepath.Join(dir, "sub")); e != nil {
			t.Fatal(e)
		}
		if _, _, e := readCopySource(filepath.Join(dir, "sub", "x.txt")); e == nil {
			t.Fatal("linked parent")
		}
	}
}
