package main

import (
	_ "embed"
	"strings"
	"testing"
)

//go:embed examples/study-pack.json
var examplePack string

func TestPackContract(t *testing.T) {
	p, e := decodePack([]byte(examplePack))
	if e != nil || p.ID != "pack.study" || p.Revision != 1 || p.Labels["sessions"].EN != "Session data" || p.Mappings["S01"].Category != "privacy" {
		t.Fatal(p, e)
	}
	full := examplePack + strings.Repeat(" ", packBytes-len(examplePack))
	if _, e = decodePack([]byte(full)); e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{full + " ", examplePack + "{}", strings.Repeat("{", 1000), "\xff", "[]", "null"} {
		if _, e = decodePack([]byte(s)); e == nil {
			t.Fatal("accepted invalid document")
		}
	}
}
func TestPackFields(t *testing.T) {
	for _, pair := range [][2]string{
		{`"schema": 1`, `"schema": 2`}, {`"revision": 1`, `"revision": 0`}, {`"revision": 1`, `"revision": 1.0`},
		{`"id":`, `"id":"x","id":`}, {`"name":`, `"Name":`}, {`"en":`, `"en":"a","\u0065n":`},
		{`"author":`, `"extra":0,"author":`}, {"ArrozTek", strings.Repeat("a", 97)},
		{`"Atlas Study"`, `{"more":{}}`}, {`"privacy":`, `"invalid":{},"privacy":`},
		{`"sessions":`, strings.Repeat(`"a":{},`, 33) + `"sessions":`},
		{`"en": "Session data"`, `"en": null`}, {`"category": "privacy"`, `"category": {"path":{}}`},
	} {
		raw := strings.Replace(examplePack, pair[0], pair[1], 1)
		if _, e := decodePack([]byte(raw)); e == nil {
			t.Fatal(pair)
		}
	}
}
