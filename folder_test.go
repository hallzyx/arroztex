package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFolderImport(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{".git/config", "node_modules/sub/file", "src/config.txt", "archive.zip"} {
		p := filepath.Join(dir, name)
		if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte("API_KEY=synthetic_sample"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	before, e := inspectFolder(dir, "en")
	if e != nil || before.Files != 1 || before.Skipped != 3 || len(before.Findings) != 1 || !before.Archive || before.Findings[0].File != "src/config.txt" || before.Demo {
		t.Fatal(before, e)
	}
	if e = os.WriteFile(filepath.Join(dir, "src", "config.txt"), []byte("ordinary text"), 0600); e != nil {
		t.Fatal(e)
	}
	after, e := inspectFolder(dir, "es")
	if e != nil || compare(before, after).Absent != 1 {
		t.Fatal(after, e)
	}
}
func TestFolderLinks(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "readme"), []byte("hello"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink("readme", filepath.Join(dir, "alias")); e != nil {
		t.Skip("symlinks unavailable")
	}
	if e := os.Symlink(t.TempDir(), filepath.Join(dir, "external")); e != nil {
		t.Fatal(e)
	}
	r, e := inspectFolder(dir, "es")
	if e != nil || r.Files != 1 || r.Skipped != 2 {
		t.Fatal(r, e)
	}
	if _, e = inspectFolder(filepath.Join(dir, "external"), "en"); e == nil {
		t.Fatal("link as root accepted")
	}
}
func TestFolderBounds(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.bin", "b.txt"} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte{0, 2, 3}, 0600); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := inspectFolder(dir, "en"); e == nil || !strings.Contains(e.Error(), "No readable") || strings.Contains(e.Error(), dir) {
		t.Fatal("unsafe or missing error", e)
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	info, e := os.Stat(dir)
	if e != nil {
		t.Fatal(e)
	}
	r := folderReader{report: fresh("test"), entriesLeft: 2, bytesLeft: 4}
	if e = r.walk(root, info, "", 0); e != nil || r.bytesLeft != 1 || r.entriesLeft != 0 || r.report.Skipped != 2 {
		t.Fatal(r, e)
	}
	r.limitError = os.ErrInvalid
	if e = r.walk(root, info, "", 0); e != os.ErrInvalid {
		t.Fatal("directory bound not enforced")
	}
}
