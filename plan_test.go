package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestPlanFacts(t *testing.T) {
	r := sampleVersion(true)
	d := compare(sample(), r)
	facts := aggregate(r, d)
	if !facts.Compared || !facts.Demo || facts.Total != 4 || facts.New != 1 || facts.Persistent != 3 || facts.Absent != 4 || facts.Unknown != 0 || facts.Counts["I02"] != 1 {
		t.Fatal(facts)
	}
	r.Findings[0].File = "private-input"
	r.Findings[0].Fix = "private-input"
	if !reflect.DeepEqual(facts, aggregate(r, d)) {
		t.Fatal("input text influenced counts")
	}
	b, _ := json.Marshal(facts)
	if strings.Contains(string(b), "private-input") {
		t.Fatal("unexpected raw input")
	}
}
func TestPlanApprovalBinding(t *testing.T) {
	plan := newReviewPlan(1, 2, 1)
	in := PlanInput{2, 1, 0, "es"}
	provider := Provider{"local", localHost, "demo", "private-key"}
	for _, change := range []string{"review", "base", "stage", "language", "model", "kind", "key", "target", "text", "ticket", "generation", "replaced"} {
		t.Run(change, func(t *testing.T) {
			p := provider
			target, text := localHost, "preview"
			v, e := plan.preview(10, in, p, target, text)
			if e != nil {
				t.Fatal(e)
			}
			b, _ := json.Marshal(v)
			if strings.Contains(string(b), provider.Key) {
				t.Fatal("key included")
			}
			switch change {
			case "review":
				v.Input.Review++
			case "base":
				v.Input.Base = 0
			case "stage":
				v.Input.Stage++
			case "language":
				v.Input.Language = "en"
			case "model":
				p.Model += "2"
			case "kind":
				p.Kind = "custom"
			case "key":
				p.Key += "2"
			case "target":
				target += "/other"
			case "text":
				text += " altered"
			case "ticket":
				v.Ticket++
			case "generation":
				v.Generation++
			case "replaced":
				plan.preview(11, in, p, target, text)
			}
			if plan.consume(v, p, target, text) == nil || plan.used != 0 || plan.pending != nil {
				t.Fatal(change)
			}
		})
	}
	for i := range stageCount {
		in.Stage = i
		v, e := plan.preview(20+i, in, provider, localHost, "ok")
		if e != nil || plan.consume(v, provider, localHost, "ok") != nil {
			t.Fatal(e)
		}
		if plan.consume(v, provider, localHost, "ok") == nil {
			t.Fatal("replay")
		}
		if _, e := plan.preview(30, in, provider, localHost, "ok"); e == nil {
			t.Fatal("budget reset")
		}
	}
	if plan.used != 3 {
		t.Fatal(plan.used)
	}
}
