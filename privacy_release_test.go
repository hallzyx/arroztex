package main

import (
	"strings"
	"testing"
)

func TestReleasePrivacyBoundaries(t *testing.T) {
	a := testApp(t)
	raw := strings.ReplaceAll(examplePack, "Practice credentials", "Canary Secret")
	raw = strings.ReplaceAll(raw, "Credenciales de prueba", "Canary Privado")
	draft, e := a.preparePack([]byte(raw), false)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.ChangePack("activate", "", draft.Ticket, draft.Digest); e != nil {
		t.Fatal(e)
	}
	if _, e = a.keepInventory(0, []byte(strings.ReplaceAll(sampleBOM, "Atlas", "Canary Package")), false); e != nil {
		t.Fatal(e)
	}
	report := fresh("Canary report")
	report.scan("Canary file.txt", []byte("password=CanarySecret\n"))
	if len(report.Findings) == 0 {
		t.Fatal("fixture did not trigger")
	}
	report.Details = []string{"Canary raw input"}
	review := a.keep(report)
	w, e := a.SaveWorkspace(0, "Canary workspace")
	if e != nil {
		t.Fatal(e)
	}
	if e = a.SaveReview(w, review.Key, 0, ReviewMeta{Annotations: []Annotation{{Index: 0, Note: "Canary annotation"}}, Evidence: []Evidence{{Stage: 1, Note: "Canary evidence"}}}); e != nil {
		t.Fatal(e)
	}
	for _, lang := range []string{"en", "es"} {
		outputs := []string{markdown(report, nil, lang, Changes{})}
		for stage := 0; stage < stageCount; stage++ {
			outputs = append(outputs, aggregate(report, Changes{}).prompt(stage, lang))
		}
		for mode := 0; mode < 4; mode++ {
			preview, e := a.Preview(review.Key, mode, lang, 0)
			if e != nil {
				t.Fatal(e)
			}
			outputs = append(outputs, preview)
		}
		for _, out := range outputs {
			if out == "" || strings.Contains(out, "Canary") {
				t.Fatal("private data leaked to output", lang)
			}
		}
	}
}
