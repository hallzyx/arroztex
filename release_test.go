package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGuidedReviewRoundTrip(t *testing.T) {
	a := testApp(t)
	a.ctx = context.Background()
	w, e := a.SaveWorkspace(0, "private-project")
	if e != nil {
		t.Fatal(e)
	}
	r, e := externalReport("private-report", []byte(`{"findings":[{"ruleId":"private-rule","file":"private-path","message":"private-instruction","severity":"high"}]}`))
	if e != nil {
		t.Fatal(e)
	}
	source := a.keep(r)
	meta := ReviewMeta{Evidence: []Evidence{{2, true, "private-evidence"}}, Annotations: []Annotation{{Index: 0, Note: "private-note"}}}
	if e = a.SaveReview(w, source.Key, 0, meta); e != nil {
		t.Fatal(e)
	}
	rows, e := a.History(w)
	if e != nil || len(rows) != 1 {
		t.Fatal(rows, e)
	}
	a.store.close()
	restored, e := a.RestoreReview(w, rows[0].ID)
	if e != nil {
		t.Fatal(e)
	}
	for _, project := range []Project{source, restored.Current} {
		in := PlanInput{project.Key, 0, 2, "en"}
		view, err := a.ReadPlan(in, false)
		if err != nil {
			t.Fatal(err)
		}
		v, err := a.PreviewStage(in, view.Generation, mockProvider)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(v.Text, "X01") || strings.Contains(v.Text, "private-") {
			t.Fatal("unexpected preview")
		}
		_, err = a.sendStage(v, mockProvider, transport(func(req *http.Request) (*http.Response, error) {
			b, e := io.ReadAll(req.Body)
			if e != nil || strings.Contains(string(b), "private-") || strings.Contains(string(b), mockProvider.Key) {
				t.Fatal("private request data")
			}
			return response(200, mockAnswer), nil
		}))
		if err != nil {
			t.Fatal(err)
		}
		if e = a.SaveReview(w, project.Key, 0, meta); e != nil {
			t.Fatal(e)
		}
	}
	var leaked int
	if e = a.store.db.QueryRow("SELECT count(*) FROM snapshots WHERE instr(snapshot,?)>0 OR instr(snapshot,?)>0", "private-output", mockProvider.Key).Scan(&leaked); e != nil || leaked != 0 {
		t.Fatal(e, leaked)
	}
}
