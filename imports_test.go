package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReportImport(t *testing.T) {
	b := []byte(`{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"SECRET"}},"results":[{"ruleId":"SECRET","level":"error","message":{"text":"SECRET <img>"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"https://SECRET.invalid"},"region":{"startLine":7}}}]},{"ruleId":"other"},{"level":"note"}]}]}`)
	r, e := externalReport("SECRET", b)
	if e != nil || len(r.Findings) != 2 || r.Skipped != 1 || r.Findings[0].Line != 7 || r.Findings[1].Level != "Media" || !r.External {
		t.Fatal(e, r)
	}
	saved, _ := json.Marshal(freeze(r))
	for _, s := range []string{prompt(r, 3, "en", Changes{}), markdown(r, nil, "es", Changes{}), string(saved)} {
		if strings.Contains(s, "SECRET") {
			t.Fatal("external text leaked")
		}
	}
	restored, e := freeze(r).restore("saved", "date")
	if e != nil || !restored.External || len(restored.Details) > 0 {
		t.Fatal(e)
	}
	empty, e := externalReport("new", []byte(`{"findings":[]}`))
	if e != nil || compare(r, empty).Unknown != 2 {
		t.Fatal("unsupported absence claim")
	}
	v, e := externalReport("x", []byte(`{"findings":[{"ruleId":"A","severity":"low","message":"demo"}]}`))
	if e != nil || v.Findings[0].Level != "Baja" {
		t.Fatal(e)
	}
	for _, bad := range []string{`{}`, `{"runs":[],"version":"1"}`, `{"findings":[null]}`, `{"findings":[{"ruleId":"x","severity":"bad"}]}`, `{"findings":[],"runs":[]}`} {
		if _, e := externalReport("x", []byte(bad)); e == nil {
			t.Fatal(bad)
		}
	}
}
