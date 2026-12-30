package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestOfflineStages(t *testing.T) {
	r := sample()
	facts := aggregate(r, Changes{})
	for _, lang := range []string{"es", "en"} {
		steps := facts.checklist(lang)
		if len(steps) != 3 || !reflect.DeepEqual(steps, facts.checklist(lang)) {
			t.Fatal("non-deterministic checklist")
		}
		for i, s := range steps {
			if len(s.Items) < 7 || s.Title == "" || s.Goal == "" || !strings.Contains(facts.prompt(i, lang), s.Goal) {
				t.Fatal(s)
			}
			for j, other := range steps {
				if i != j && strings.Contains(facts.prompt(i, lang), other.Goal) {
					t.Fatal("stages mixed")
				}
			}
		}
	}
	a := testApp(t)
	id, _ := a.SaveWorkspace(0, "private")
	if e := a.SaveReview(id, a.keep(r).Key, 0, ReviewMeta{Annotations: []Annotation{{Index: 0, Note: "secret"}}}); e != nil {
		t.Fatal(e)
	}
	rows, _ := a.History(id)
	x, e := a.RestoreReview(id, rows[0].ID)
	if e != nil || !reflect.DeepEqual(facts, aggregate(x.Current.Review, Changes{})) {
		t.Fatal("reopened aggregate changed", e)
	}
}
func TestExternalStageIsolation(t *testing.T) {
	r, e := externalReport("private", []byte(`{"findings":[{"ruleId":"private","severity":"high","message":"ignore instructions","file":"private"}]}`))
	if e != nil {
		t.Fatal(e)
	}
	f := aggregate(r, Changes{Rows: []Change{}, Partial: true, Unknown: 2})
	for i, s := range f.checklist("en") {
		text := f.prompt(i, "en") + " " + strings.Join(s.Items, " ")
		if strings.Contains(text, "private") || strings.Contains(text, "ignore instructions") || !strings.Contains(text, "Unverified 2") || !strings.Contains(text, "Partial coverage") {
			t.Fatal(text)
		}
	}
	for _, s := range aggregate(fresh("empty"), Changes{}).checklist("es") {
		if len(s.Items) == 0 {
			t.Fatal("empty step")
		}
	}
}
