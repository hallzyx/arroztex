package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestInventoryGraph(t *testing.T) {
	b, e := inventoryGraph([]byte(sampleBOM))
	if e != nil || b.Stats != (GraphStats{Edges: 2, Clusters: 1, Unresolved: 1}) || b.Nodes[2].Incoming[0] != 1 {
		t.Fatal(b, e)
	}
	const graph = `{"bomFormat":"CycloneDX","specVersion":"1.5",
 "components":[{"name":"A","type":"library","bom-ref":"a"},{"name":"B","type":"library","bom-ref":"b"},
 {"name":"C","type":"library","bom-ref":"c"},{"name":"D","type":"library","bom-ref":"d"},
 {"name":"E","type":"library","bom-ref":"d"},{"name":"F","type":"library"}],
 "dependencies":[{"ref":"a","dependsOn":["b","b","c","d","other"]},{"ref":"b","dependsOn":["a"]},
 {"ref":"c","dependsOn":["c"]},{"ref":"d","dependsOn":["b"]},{"ref":"unknown"}]}`
	b, e = inventoryGraph([]byte(graph))
	want := GraphStats{Edges: 4, Repeated: 1, Ambiguous: 2, UnknownSources: 2, Unresolved: 1, MissingRefs: 1, DuplicateRefs: 2, Isolated: 3, Clusters: 4, Cycles: 2, SelfLinks: 1}
	if e != nil || b.Stats != want {
		t.Fatal(b.Stats, e)
	}
	if b.Nodes[0].Cycle == 0 || b.Nodes[1].Cycle != b.Nodes[0].Cycle || b.Nodes[2].Cycle == b.Nodes[0].Cycle || !b.Nodes[2].Self || !b.Nodes[3].Isolated {
		t.Fatal("incorrect cycle or isolation")
	}
}

func inventoryRing() []byte {
	var nodes, edges []string
	for i := 0; i < inventoryNodes; i++ {
		nodes = append(nodes, fmt.Sprintf(`{"name":"n%d","type":"library","bom-ref":"%d"}`, i, i))
		edges = append(edges, fmt.Sprintf(`{"ref":"%d","dependsOn":["%d"]}`, i, (i+1)%inventoryNodes))
	}
	data := fmt.Sprintf(`{"bomFormat":"CycloneDX","specVersion":"1.6","components":[%s],"dependencies":[%s]}`, strings.Join(nodes, ","), strings.Join(edges, ","))
	return []byte(data)
}
func TestLargestInventoryRing(t *testing.T) {
	b, e := inventoryGraph(inventoryRing())
	if e != nil || b.Stats != (GraphStats{Edges: inventoryNodes, Clusters: 1, Cycles: 1}) {
		t.Fatal(b.Stats, e)
	}
	for _, n := range b.Nodes {
		if n.Cycle != 1 || n.Cluster != 1 {
			t.Fatal(n)
		}
	}
}
