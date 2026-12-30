package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Use closed fixtures only, and never write to the source database.
func restoreColdCopy(t *testing.T, src string) *App {
	t.Helper()
	a := testApp(t)
	for _, name := range []string{"projects.sqlite3", "display-packs.sqlite3"} {
		raw, e := os.ReadFile(filepath.Join(src, name))
		if os.IsNotExist(e) && name != "projects.sqlite3" {
			continue
		}
		if e != nil {
			t.Fatal(e)
		}
		if _, e = createCopy(filepath.Join(a.store.dir, name), raw); e != nil {
			t.Fatal(e)
		}
	}
	db, e := a.store.open()
	if e != nil {
		t.Fatal(e)
	}
	var result string
	if e = db.QueryRow("PRAGMA integrity_check").Scan(&result); e != nil || result != "ok" {
		t.Fatal(result, e)
	}
	return a
}
func TestReleaseDatabases(t *testing.T) {
	dir := os.Getenv("ARROZTEX_HISTORY_FIXTURES")
	if dir == "" {
		t.Skip("run sh tools/check-history.sh for historical builds")
	}
	for _, version := range []string{"04", "05", "06", "07", "08", "09"} {
		t.Run(version, func(t *testing.T) {
			a := restoreColdCopy(t, filepath.Join(dir, version))
			w, e := a.Workspaces()
			if e != nil || len(w) != 1 || w[0].Name != "Synthetic" {
				t.Fatal(w, e)
			}
			id := w[0].ID
			rows, e := a.History(id)
			expected := 1
			if version >= "06" {
				expected++
			}
			if e != nil || len(rows) != expected {
				t.Fatal(rows, e)
			}
			r, e := a.RestoreReview(id, rows[expected-1].ID)
			if e != nil || r.Baseline == nil || len(r.Meta.Done) != 1 || len(r.Meta.Annotations) != 1 || r.Meta.Annotations[0].Note != "practice" {
				t.Fatal("metadata", e)
			}
			d, e := a.Compare(r.Baseline.Key, r.Current.Key)
			if e != nil || d.Absent != 4 || d.New != 1 || d.Persistent != 3 {
				t.Fatal(d, e)
			}
			if version >= "05" && (len(r.Meta.Evidence) != 1 || r.Meta.Evidence[0].Note != "verified") {
				t.Fatal("evidence lost")
			}
			if version >= "06" {
				pair, e := a.RestoreReview(id, rows[0].ID)
				if e != nil || pair.Meta.CopyNote != "private copy" || pair.Baseline == nil || pair.Current.Review.Redactions != 3 {
					t.Fatal("pair lost", e)
				}
			}
			packs, e := a.DisplayPacks()
			if e != nil || packs.Enabled != (version >= "08") {
				t.Fatal("pack isolation", e)
			}
			if version >= "08" && (packs.Current == nil || packs.Current.Pack.ID != "pack.study") {
				t.Fatal("wrong display pack")
			}
			if e = a.SaveReview(id, r.Current.Key, r.Baseline.Key, r.Meta); e != nil {
				t.Fatal(e)
			}
			a.store.close()
			if version == "09" {
				rollback := filepath.Join(dir, "rollback")
				if e := os.Mkdir(rollback, 0700); e != nil {
					t.Fatal(e)
				}
				for _, name := range []string{"projects.sqlite3", "display-packs.sqlite3"} {
					data, e := os.ReadFile(filepath.Join(a.store.dir, name))
					if e != nil {
						t.Fatal(e)
					}
					if _, e = createCopy(filepath.Join(rollback, name), data); e != nil {
						t.Fatal(e)
					}
				}
			}
			again := restoreColdCopy(t, a.store.dir)
			next, e := again.History(id)
			if e != nil || len(next) != expected+1 {
				t.Fatal(next, e)
			}
			if v, e := again.RestoreReview(id, next[0].ID); e != nil || v.Meta.Annotations[0].Note != "practice" {
				t.Fatal(e)
			}
		})
	}
}
func TestFullDatabaseAndRecovery(t *testing.T) {
	a := testApp(t)
	id, e := a.SaveWorkspace(0, "Original")
	if e != nil {
		t.Fatal(e)
	}
	p := a.Demo()
	if e = a.SaveReview(id, p.Key, 0, ReviewMeta{}); e != nil {
		t.Fatal(e)
	}
	db := a.store.db
	var limit int
	if e = db.QueryRow("PRAGMA max_page_count=1").Scan(&limit); e != nil {
		t.Fatal(e)
	}
	// Force a genuine SQLite page limit without exhausting the host disk.
	if _, e = db.Exec("INSERT INTO snapshots(workspace,saved,snapshot,summary) VALUES(1,'test',zeroblob(1048576),'{}')"); e == nil {
		t.Fatal("expected database full")
	}
	if e = a.SaveReview(id, p.Key, 0, ReviewMeta{Annotations: []Annotation{{Index: 0, Note: string(bytes.Repeat([]byte("界"), 1000))}}}); e != errStorage {
		t.Fatal("save was not rejected", e)
	}
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec("DELETE FROM workspaces"); e != nil {
		t.Fatal(e)
	}
	if e = tx.Rollback(); e != nil {
		t.Fatal(e)
	}
	a.store.close()
	recovered := restoreColdCopy(t, a.store.dir)
	rows, e := recovered.History(id)
	if e != nil || len(rows) != 1 {
		t.Fatal(rows, e)
	}
	if _, e = recovered.RestoreReview(id, rows[0].ID); e != nil {
		t.Fatal(e)
	}
	if e = recovered.SaveReview(id, recovered.Demo().Key, 0, ReviewMeta{}); e != nil {
		t.Fatal(e)
	}
}

// A child exits without rollback or close. Force dirty pages out of the
// page cache to exercise SQLite's journal recovery on the next open.
func TestInterruptedCommit(t *testing.T) {
	if os.Getenv("ARROZTEX_TEST_INTERRUPTION") == "1" {
		dir, e := os.Getwd()
		if e != nil {
			t.Fatal(e)
		}
		a := new(App)
		a.store.dir = dir
		if _, e = a.SaveWorkspace(0, "Before"); e != nil {
			t.Fatal(e)
		}
		db := a.store.db
		if _, e = db.Exec("PRAGMA cache_size=2"); e != nil {
			t.Fatal(e)
		}
		tx, e := db.Begin()
		if e != nil {
			t.Fatal(e)
		}
		if _, e = tx.Exec("UPDATE workspaces SET name='After' WHERE name='Before'"); e != nil {
			t.Fatal(e)
		}
		if _, e = tx.Exec("INSERT INTO snapshots(workspace,saved,snapshot,summary) VALUES(1,'test',zeroblob(1048576),'{}')"); e != nil {
			t.Fatal(e)
		}
		os.Exit(73)
	}
	a := testApp(t)
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(exe, "-test.run=^TestInterruptedCommit$")
	cmd.Dir = a.store.dir
	cmd.Env = append(os.Environ(), "ARROZTEX_TEST_INTERRUPTION=1")
	output, e := cmd.CombinedOutput()
	if exit, ok := e.(*exec.ExitError); !ok || exit.ExitCode() != 73 {
		t.Fatalf("child: %v %s", e, output)
	}
	if st, e := os.Stat(filepath.Join(a.store.dir, "projects.sqlite3-journal")); e != nil || st.Size() == 0 {
		t.Fatal("journal missing", e)
	}
	rows, e := a.Workspaces()
	if e != nil || len(rows) != 1 || rows[0].Name != "Before" {
		t.Fatal(rows, e)
	}
	history, e := a.History(rows[0].ID)
	if e != nil || len(history) != 0 {
		t.Fatal("partial write visible", e)
	}
}

func TestFutureProfilesUnchanged(t *testing.T) {
	for _, name := range []string{"projects.sqlite3", "display-packs.sqlite3", "snapshot"} {
		t.Run(name, func(t *testing.T) {
			a := testApp(t)
			db, e := a.store.open()
			if e != nil {
				t.Fatal(e)
			}
			file := name
			if name == "display-packs.sqlite3" {
				db, e = a.packDB(true)
				if e != nil {
					t.Fatal(e)
				}
			}
			if name == "snapshot" {
				file = "projects.sqlite3"
				id, e := a.SaveWorkspace(0, "future")
				if e != nil {
					t.Fatal(e)
				}
				if e = a.SaveReview(id, a.Demo().Key, 0, ReviewMeta{}); e != nil {
					t.Fatal(e)
				}
				if _, e = db.Exec("UPDATE snapshots SET snapshot=CAST(json_set(snapshot,'$.Version',42) AS BLOB)"); e != nil {
					t.Fatal(e)
				}
			} else if _, e = db.Exec("PRAGMA user_version=42"); e != nil {
				t.Fatal(e)
			}
			if name == "display-packs.sqlite3" {
				db.Close()
			}
			a.store.close()
			read := func() []byte {
				b, e := os.ReadFile(filepath.Join(a.store.dir, file))
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			before := read()
			switch name {
			case "snapshot":
				if _, e = a.RestoreReview(1, 1); e == nil {
					t.Fatal("future snapshot opened")
				}
			case "projects.sqlite3":
				if _, e = a.SaveWorkspace(0, "attempt"); e == nil {
					t.Fatal("future project accepted")
				}
			default:
				if _, e = a.DisplayPacks(); e == nil {
					t.Fatal("future packs read")
				}
				if db, e = a.packDB(true); e == nil {
					db.Close()
					t.Fatal("future packs writable")
				}
			}
			a.store.close()
			if !bytes.Equal(before, read()) {
				t.Fatal("file modified")
			}
		})
	}
}
