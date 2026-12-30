package main

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

type blocking struct{ started chan struct{} }

func (b blocking) RoundTrip(r *http.Request) (*http.Response, error) {
	close(b.started)
	<-r.Context().Done()
	return nil, r.Context().Err()
}

func TestActivityRecordsOutcomes(t *testing.T) {
	a := &App{}
	p := a.Demo()
	a.track("file")(outcome{err: errors.New("private/path.txt")})
	runs := a.Activity()
	if len(runs) != 2 || runs[0].Kind != "file" || runs[0].Status != "failed" {
		t.Fatalf("newest run: %+v", runs)
	}
	demo := runs[1]
	if demo.Status != "done" || demo.Review != p.Key || demo.Count != len(p.Review.Findings) {
		t.Fatalf("demo run: %+v", demo)
	}
}

func TestActivityIsBounded(t *testing.T) {
	a := &App{}
	for range maxRuns + 5 {
		a.track("demo")(outcome{})
	}
	runs := a.Activity()
	if len(runs) != maxRuns || runs[0].ID != maxRuns+5 {
		t.Fatalf("len=%d first=%d", len(runs), runs[0].ID)
	}
}

func TestCancelImport(t *testing.T) {
	var phases []string
	a := &App{ctx: context.Background()}
	a.notify = func(p Progress) { phases = append(phases, p.Phase) }
	if a.CancelImport() {
		t.Fatal("nothing to cancel")
	}
	rt := blocking{make(chan struct{})}
	result := make(chan error)
	go func() {
		_, err := a.importGitHub("https://github.com/example/repo", "en", rt)
		result <- err
	}()
	<-rt.started
	if !a.CancelImport() {
		t.Fatal("import not cancellable")
	}
	if err := <-result; err == nil || err.Error() != "Import canceled." {
		t.Fatal(err)
	}
	if got := a.Activity()[0].Status; got != "canceled" {
		t.Fatal(got)
	}
	if len(phases) != 2 || phases[0] != "validate" || phases[1] != "download" {
		t.Fatal(phases)
	}
}
