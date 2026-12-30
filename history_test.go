package main

import (
	"bytes"
	"testing"
)

func TestHistory(t *testing.T) {
	a := testApp(t)
	id, _ := a.SaveWorkspace(0, "Atlas")
	other, _ := a.SaveWorkspace(0, "B")
	p := a.Demo()
	q := a.RecheckDemo()
	if e := a.SaveReview(id, q.Key, p.Key, ReviewMeta{Done: []int{1}}); e != nil {
		t.Fatal(e)
	}
	var b []byte
	if e := a.store.db.QueryRow("SELECT snapshot FROM snapshots").Scan(&b); e != nil || bytes.Contains(b, []byte("agente/")) || bytes.Contains(b, []byte("Laboratorio")) {
		t.Fatal("leaked name", e)
	}
	a.store.close()
	a.CloseReview(p.Key)
	a.CloseReview(q.Key)
	rows, e := a.History(id)
	if e != nil || len(rows) != 1 || rows[0].Absent != 4 || rows[0].Reviewed != 1 {
		t.Fatal(rows, e)
	}
	k := rows[0].ID
	if _, e = a.RestoreReview(other, k); e == nil || a.DeleteReview(other, k) == nil {
		t.Fatal("cross-project access")
	}
	v, e := a.RestoreReview(id, k)
	if e != nil || v.Baseline == nil || len(v.Meta.Done) != 1 {
		t.Fatal(e)
	}
	d, e := a.Compare(v.Baseline.Key, v.Current.Key)
	if e != nil || d.Absent != 4 || d.New != 1 || d.Persistent != 3 {
		t.Fatal(d, e)
	}
	if a.DeleteReview(id, k) != nil {
		t.Fatal("delete review")
	}
	if e = a.SaveReview(id, a.DemoHAR().Key, 0, ReviewMeta{}); e != nil {
		t.Fatal(e)
	}
	if a.DeleteWorkspace(id, "Atlas") != nil {
		t.Fatal("delete project")
	}
	if rows, e = a.History(id); e != nil || len(rows) != 0 {
		t.Fatal("orphans")
	}
}

func TestPrivateAnnotations(t *testing.T) {
	a := testApp(t)
	id, _ := a.SaveWorkspace(0, "demo")
	p := a.Demo()
	note := "private <img src=x>"
	m := ReviewMeta{Annotations: []Annotation{{Index: 0, Priority: "Baja", Working: true, Note: note}}}
	if e := a.SaveReview(id, p.Key, 0, m); e != nil {
		t.Fatal(e)
	}
	rows, _ := a.History(id)
	restored, e := a.RestoreReview(id, rows[0].ID)
	if e != nil || restored.Meta.Annotations[0].Note != note || rows[0].Working != 1 || rows[0].High != 3 {
		t.Fatal(e, rows)
	}
	text, _ := a.Preview(restored.Current.Key, 0, "en", 0)
	if bytes.Contains([]byte(text+markdown(restored.Current.Review, nil, "en", Changes{})), []byte(note)) {
		t.Fatal("private note leaked")
	}
	m.Done = []int{0}
	if m.valid(2) {
		t.Fatal("conflicting states")
	}
	m.Done = nil
	m.Annotations[0].Priority = "<bad>"
	if m.valid(2) {
		t.Fatal("invalid priority")
	}
}

func TestWorkflowEvidence(t *testing.T) {
	a := testApp(t)
	id, _ := a.SaveWorkspace(0, "Test")
	r := a.Demo()
	meta := ReviewMeta{Evidence: []Evidence{{Stage: 2, Checked: true, Note: "synthetic private evidence"}}}
	if e := a.SaveReview(id, r.Key, 0, meta); e != nil {
		t.Fatal(e)
	}
	a.store.close()
	rows, _ := a.History(id)
	restored, e := a.RestoreReview(id, rows[0].ID)
	if e != nil || len(restored.Meta.Evidence) != 1 || restored.Meta.Evidence[0] != meta.Evidence[0] || rows[0].Reviewed != 0 {
		t.Fatal(e, restored.Meta)
	}
	for i := range stageCount {
		body := aggregate(restored.Current.Review, Changes{}).prompt(i, "en") + markdown(restored.Current.Review, nil, "en", Changes{})
		if bytes.Contains([]byte(body), []byte(meta.Evidence[0].Note)) {
			t.Fatal("evidence leaked")
		}
	}
	meta.Evidence = append(meta.Evidence, meta.Evidence[0])
	if meta.valid(7) {
		t.Fatal("duplicate evidence")
	}
}
