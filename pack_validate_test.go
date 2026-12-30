package main

import (
	"strings"
	"testing"
)

func TestPackIsolation(t *testing.T) {
	r := sample()
	original := prompt(r, 0, "en", Changes{})
	summary := markdown(r, nil, "en", Changes{})
	p, e := validatePack([]byte(examplePack))
	if e != nil {
		t.Fatal(e)
	}
	p.Labels["sessions"] = PackText{"Privado", "Private material"}
	if original != prompt(r, 0, "en", Changes{}) || summary != markdown(r, nil, "en", Changes{}) {
		t.Fatal("changed trusted output")
	}
	for _, id := range []string{"core", "pack.builtin", "pack.approval", "pack.system", "pack.", "pack.study/test", "pack.App", "pack.é", "arroztex.private"} {
		if _, e = validatePack([]byte(strings.Replace(examplePack, "pack.study", id, 1))); e == nil {
			t.Fatal(id)
		}
	}
	for _, v := range []string{"<script>", "file:///example", "https://invalid", "../file", `c:\\temp`, "{{value}}", "curl example", `\u202eabc`, `\u0000`, "x.exe", "a | b", "node run", "a; b", "foo$bar"} {
		if _, e = validatePack([]byte(strings.Replace(examplePack, "Atlas Study", v, 1))); e == nil {
			t.Fatal(v)
		}
	}
}
func TestPackReferences(t *testing.T) {
	for _, pair := range [][2]string{{"S01", "S99"}, {"S01", "consent"}, {"privacy", "s01"}, {"credentials", "builtin"}, {`"label": "sessions"`, `"label": "credentials"`}, {`"category": "privacy"`, `"category": "other"`}, {`"label":`, `"command":`}, {`"labels":`, `"url":"bad","labels":`}} {
		if _, e := validatePack([]byte(strings.ReplaceAll(examplePack, pair[0], pair[1]))); e == nil {
			t.Fatal(pair)
		}
	}
}
