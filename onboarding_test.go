package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFirstReview(t *testing.T) {
	for _, lang := range []string{"es", "en"} {
		t.Run(lang, func(t *testing.T) {
			a := testApp(t)
			before, after := a.Demo(), a.RecheckDemo()
			if before.Review.Files != 12 || len(before.Review.Findings) != 7 {
				t.Fatal("guide does not match demo")
			}
			id, e := a.SaveWorkspace(0, "Practice")
			if e != nil {
				t.Fatal(e)
			}
			if e = a.SaveReview(id, after.Key, before.Key, ReviewMeta{}); e != nil {
				t.Fatal(e)
			}
			a.store.close()
			b := testApp(t)
			b.store.dir = a.store.dir
			rows, e := b.History(id)
			if e != nil || len(rows) != 1 {
				t.Fatal(rows, e)
			}
			r, e := b.RestoreReview(id, rows[0].ID)
			if e != nil || r.Baseline == nil {
				t.Fatal(e)
			}
			d, e := b.Compare(r.Baseline.Key, r.Current.Key)
			if e != nil || d.New != 1 || d.Persistent != 3 || d.Absent != 4 {
				t.Fatal(d, e)
			}
			report := markdown(r.Current.Review, r.Meta.Done, lang, d)
			name := filepath.Join(t.TempDir(), "review")
			if ok, e := writeReport(name, report); !ok || e != nil {
				t.Fatal(e)
			}
			if ok, e := writeReport(name, "overwrite"); ok || e == nil {
				t.Fatal("overwrote report")
			}
			if e = b.DeleteWorkspace(id, "Practice"); e != nil {
				t.Fatal(e)
			}
			if w, e := b.Workspaces(); e != nil || len(w) != 0 {
				t.Fatal(w, e)
			}
			if h, e := b.History(id); e != nil || len(h) != 0 {
				t.Fatal(h, e)
			}
			data, e := os.ReadFile(name + ".md")
			if e != nil || string(data) != report || !strings.Contains(report, d.summary(lang)) || strings.Contains(report, "Practice") {
				t.Fatal("unexpected export", e)
			}
		})
	}
}
