package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const sampleBOM = `{"bomFormat":"CycloneDX","specVersion":"1.6",
"metadata":{"component":{"type":"application","name":"Atlas","version":"1.0","bom-ref":"root"}},
"components":[{"type":"library","name":"Lens","version":"2","bom-ref":"a","group":"demo"},
{"type":"library","name":"Slate","version":"1","bom-ref":"b"}],
"dependencies":[{"ref":"root","dependsOn":["a","b"]},{"ref":"b","dependsOn":["missing"]}]}`

func TestInventoryReader(t *testing.T) {
	b, e := parseInventory([]byte(sampleBOM))
	if e != nil || len(b.Nodes) != 3 || b.Nodes[0].Origin != "root" || b.Nodes[1].Group != "demo" || b.Nodes[2].ID != 3 || len(b.declarations) != 2 {
		t.Fatal(b, e)
	}
	data, _ := json.Marshal(b)
	if strings.Contains(string(data), "missing") || strings.Contains(string(data), "bom-ref") {
		t.Fatal("raw reference")
	}
	nested := `{"bomFormat":"CycloneDX","specVersion":"1.5","components":[{"name":"A","type":"library","bom-ref":"ref","components":[{"name":"B","type":"library","bom-ref":"ref"},{"name":"C","type":"library"}]}]}`
	b, e = parseInventory([]byte(nested))
	if e != nil || !b.Nodes[0].DuplicateRef || !b.Nodes[1].DuplicateRef || b.Nodes[1].Origin != "nested" || !b.Nodes[2].MissingRef {
		t.Fatal(b, e)
	}
}
func TestInventoryBounds(t *testing.T) {
	for _, x := range []string{"", sampleBOM + "{}", `[]`, strings.Repeat("x", inventoryBytes+1), strings.Repeat("[", 33) + "1" + strings.Repeat("]", 33), strings.Replace(sampleBOM, "1.6", "1.4", 1), strings.Replace(sampleBOM, "Atlas", strings.Repeat("a", 257), 1), strings.Replace(sampleBOM, "Atlas", `A\u202eB`, 1), strings.Replace(sampleBOM, `"name"`, `"name":"B","name"`, 1), strings.Replace(sampleBOM, `"missing"`, "false", 1), strings.Replace(sampleBOM, `"missing"`, strings.Repeat(`"a",`, 10000)+`"b"`, 1), strings.Replace(sampleBOM, `"components":[`, `"components":[`+strings.Repeat(`{"name":"X","type":"library"},`, 2000), 1), strings.Replace(sampleBOM, `"metadata":`, `"unknown":"`+strings.Repeat("a", 8193)+`","metadata":`, 1), strings.Replace(sampleBOM, `"metadata":`, `"more":[`+strings.Repeat("1,", 200000)+`2],"metadata":`, 1)} {
		if x, e := parseInventory([]byte(x)); e == nil || len(x.Nodes) != 0 {
			t.Fatal("invalid input accepted")
		}
	}
}
