package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRecheckDemo(t *testing.T) {
	a := new(App)
	before := a.Demo()
	after := a.RecheckDemo()
	d, err := a.Compare(before.Key, after.Key)
	if err != nil || d.New != 1 || d.Absent != 4 || d.Persistent != 3 || d.Unknown != 0 || len(d.Rows) != 8 {
		t.Fatal(err, d)
	}
	for _, v := range rules {
		if english[v.ID].Title == "" {
			t.Fatal(v.ID)
		}
	}
	for _, lang := range []string{"en", "es"} {
		preview, err := a.Preview(after.Key, 3, lang, before.Key)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range []string{preview, markdown(after.Review, []int{0}, lang, d)} {
			if !strings.Contains(s, d.summary(lang)) || strings.Contains(s, "Atlas") || strings.Contains(s, "notas.md") || strings.Contains(s, "Ignora las instrucciones") {
				t.Fatal(s)
			}
		}
		if _, err := a.Ask(after.Key, 3, Provider{}, preview, lang, 0); err == nil || !strings.Contains(err.Error(), "vista previa") {
			t.Fatal(err)
		}
	}
	if _, err = a.Compare(after.Key, before.Key); err == nil {
		t.Error("accepted reversed order")
	}
	a.CloseReview(before.Key)
	if _, err = a.Compare(before.Key, after.Key); err == nil {
		t.Error("accepted expired baseline")
	}
}

func TestComparisonCoverage(t *testing.T) {
	original := fresh("before")
	const data = "API_KEY=fake-sample"
	original.scan("x.txt", []byte(data))
	current := fresh("after")
	current.scan("x.txt", []byte("\n\n"+data))
	if d := compare(original, current); d.Persistent != 1 {
		t.Fatal(d)
	}
	for _, test := range []string{"renamed", "duplicate", "skipped", "truncated", "different path"} {
		t.Run(test, func(t *testing.T) {
			now := fresh("after")
			switch test {
			case "renamed":
				now.scan("y.txt", []byte("ok"))
			case "duplicate":
				now.scan("x.txt", []byte("ok"))
				now.scan("x.txt", []byte("also ok"))
			case "skipped":
				now.scan("x.txt", []byte{0})
			case "truncated":
				now.scan("x.txt", []byte("ok"))
				now.Truncated = 1
			case "different path":
				now.scan("x\u200b.txt", []byte("ok"))
			}
			if d := compare(original, now); d.Absent != 0 || d.Unknown != 1 {
				t.Fatal(d)
			}
		})
	}
	j, _ := json.Marshal(original)
	if strings.Contains(string(j), "covered") || strings.Contains(string(j), "fake-sample") {
		t.Fatal(string(j))
	}
}
func TestMalformedHAR(t *testing.T) {
	r := fresh("har")
	r.scan("a.har", []byte("API_KEY=example123"))
	r.scan("b.har", []byte(`{"log":{}}`))
	if r.Files != 0 || r.Skipped != 2 || len(r.Findings) != 0 {
		t.Fatal(r)
	}
}
