package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

var mockProvider = Provider{"local", localHost, "example", "test-key"}

const mockAnswer = `{"choices":[{"message":{"content":"<private-output>"}}]}`

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}
}
func planFixture(t *testing.T) (*App, PlanInput, PlanView) {
	t.Helper()
	a := testApp(t)
	a.ctx = context.Background()
	in := PlanInput{a.Demo().Key, 0, 0, "en"}
	plan, e := a.ReadPlan(in, false)
	if e != nil {
		t.Fatal(e)
	}
	return a, in, plan
}
func TestWorkflowBudget(t *testing.T) {
	a, in, plan := planFixture(t)
	calls := 0
	tr := transport(func(req *http.Request) (*http.Response, error) {
		calls++
		var body requestBody
		if json.NewDecoder(req.Body).Decode(&body) != nil || len(body.Messages) != 1 {
			t.Fatal("invalid request")
		}
		for _, s := range []string{"<private-output>", "entorno.txt", "test-key", "Atlas"} {
			if strings.Contains(body.Messages[0].Content, s) {
				t.Fatal("leak", s)
			}
		}
		return response(200, mockAnswer), nil
	})
	for i := range stageCount {
		in.Stage = i
		v, e := a.PreviewStage(in, plan.Generation, mockProvider)
		if e != nil {
			t.Fatal(e)
		}
		if result, e := a.sendStage(v, mockProvider, tr); e != nil || result != "<private-output>" {
			t.Fatal(result, e)
		}
		if _, e := a.sendStage(v, mockProvider, tr); e == nil {
			t.Fatal("replay")
		}
		if _, e = a.PreviewStage(in, plan.Generation, mockProvider); e != errStageUsed {
			t.Fatal(e)
		}
	}
	final, e := a.ReadPlan(in, false)
	if e != nil || calls != 3 || final.Used != 3 || final.Status[2] != "received" {
		t.Fatal(final, e, calls)
	}
}
func TestWorkflowStale(t *testing.T) {
	a, in, plan := planFixture(t)
	forbidden := transport(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected send"); return nil, nil })
	for _, change := range []string{"language", "provider", "model", "body", "cancel", "restart"} {
		v, e := a.PreviewStage(in, plan.Generation, mockProvider)
		if e != nil {
			t.Fatal(e)
		}
		p := mockProvider
		switch change {
		case "language":
			v.Input.Language = "es"
		case "provider":
			p.Base = localHost + "/other"
		case "model":
			p.Model = "other"
		case "body":
			v.Text += "injected"
		case "cancel":
			a.CancelStage(in.Review, v.Ticket)
		case "restart":
			a.ReadPlan(in, true)
		}
		if _, e = a.sendStage(v, p, forbidden); e == nil {
			t.Fatal(change)
		}
	}
}
func TestCancelLateResult(t *testing.T) {
	for _, action := range []string{"cancel", "close", "evict", "delete", "snapshot"} {
		t.Run(action, func(t *testing.T) {
			a, in, plan := planFixture(t)
			id, _ := a.SaveWorkspace(0, "test")
			if e := a.SaveReview(id, in.Review, 0, ReviewMeta{}); e != nil {
				t.Fatal(e)
			}
			rows, _ := a.History(id)
			v, e := a.PreviewStage(in, plan.Generation, mockProvider)
			if e != nil {
				t.Fatal(e)
			}
			started := make(chan struct{})
			result := make(chan error, 1)
			go func() {
				answer, err := a.sendStage(v, mockProvider, transport(func(r *http.Request) (*http.Response, error) {
					close(started)
					select {
					case <-r.Context().Done():
					case <-time.After(3 * time.Second):
					}
					return response(200, mockAnswer), nil
				}))
				if answer != "" {
					err = nil
				}
				result <- err
			}()
			select {
			case <-started:
			case <-time.After(3 * time.Second):
				t.Fatal("request did not start")
			}
			if _, e = a.ReadPlan(in, true); e != errBusy {
				t.Fatal("reset while active", e)
			}
			switch action {
			case "cancel":
				if !a.CancelStage(in.Review, v.Ticket) {
					t.Fatal(action)
				}
			case "close":
				a.CloseReview(in.Review)
			case "evict":
				for range 12 {
					a.Demo()
				}
			case "delete":
				if e := a.DeleteWorkspace(id, "test"); e != nil {
					t.Fatal(e)
				}
			case "snapshot":
				if e := a.DeleteReview(id, rows[0].ID); e != nil {
					t.Fatal(e)
				}
			}
			select {
			case e := <-result:
				if e != errCanceled {
					t.Fatal("late answer", e)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("not canceled")
			}
		})
	}
}
func TestWorkflowFailures(t *testing.T) {
	for _, failure := range []string{"429", "invalid", "oversize", "timeout", "empty"} {
		t.Run(failure, func(t *testing.T) {
			a, in, plan := planFixture(t)
			v, _ := a.PreviewStage(in, plan.Generation, mockProvider)
			calls := 0
			ans, e := a.sendStage(v, mockProvider, transport(func(*http.Request) (*http.Response, error) {
				calls++
				switch failure {
				case "429":
					return response(429, "private-error"), nil
				case "invalid":
					return response(200, mockAnswer+"{}"), nil
				case "oversize":
					return response(200, mockAnswer+strings.Repeat(" ", 1<<20)), nil
				case "timeout":
					return nil, context.DeadlineExceeded
				default:
					return response(200, "{}"), nil
				}
			}))
			if ans != "" || e == nil || calls != 1 || strings.Contains(e.Error(), "private-error") {
				t.Fatal(ans, e, calls)
			}
			view, _ := a.ReadPlan(in, false)
			if view.Status[0] != "failed" || view.Used != 1 {
				t.Fatal(view)
			}
			retry, _ := a.ReadPlan(in, true)
			if retry.Generation == plan.Generation || retry.Used != 0 {
				t.Fatal("retry not isolated")
			}
			if _, err := a.sendStage(v, mockProvider, nil); err == nil {
				t.Fatal("old approval reused")
			}
		})
	}
}

func TestConcurrentApprovalIsSingleUse(t *testing.T) {
	a, in, plan := planFixture(t)
	preview, e := a.PreviewStage(in, plan.Generation, mockProvider)
	if e != nil {
		t.Fatal(e)
	}
	sent := make(chan bool, 2)
	done := make(chan error, 2)
	mock := transport(func(req *http.Request) (*http.Response, error) {
		sent <- true
		return response(200, mockAnswer), nil
	})
	for range 2 {
		go func() { _, err := a.sendStage(preview, mockProvider, mock); done <- err }()
	}
	first, second := <-done, <-done
	if (first == nil) == (second == nil) || len(sent) != 1 {
		t.Fatal(first, second, len(sent))
	}
}

func TestVercelConfirmationAndLimit(t *testing.T) {
	a, in, plan := planFixture(t)
	p := Provider{"vercel", "https://ignored.invalid", "demo-model", "example-key"}
	v, e := a.PreviewStage(in, plan.Generation, p)
	if e != nil || v.Destination != vercel+"/chat/completions" {
		t.Fatal(e)
	}
	calls := 0
	_, e = a.sendStage(v, p, transport(func(req *http.Request) (*http.Response, error) {
		calls++
		var body requestBody
		if req.URL.String() != v.Destination || req.Header.Get("Authorization") != "Bearer "+p.Key || json.NewDecoder(req.Body).Decode(&body) != nil || body.Model != v.Model || body.MaxTokens != maxAnswerTokens || len(body.Messages) != 1 || body.Messages[0].Content != v.Text || strings.Contains(v.Text, p.Key) {
			t.Fatal("request differs from preview")
		}
		return response(400, ""), nil
	}))
	if e == nil || calls != 1 {
		t.Fatal("unexpected fallback or retry")
	}
}
