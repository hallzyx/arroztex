package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInventoryIdentity(t *testing.T) {
	b, err := inventoryGraph([]byte(sampleBOM))
	if err != nil {
		t.Fatal(err)
	}
	c, err := inventoryGraph([]byte(sampleBOM))
	if err != nil {
		t.Fatal(err)
	}
	c.Nodes[0].Version = ""
	c.Nodes[1].Group = "other"
	c.Nodes[2].ref = "another-ref"
	d := inventoryDiff(&b, &c, "en")
	if d.Uncertain != 1 || d.Same != 1 || d.Added != 1 || d.Removed != 1 {
		t.Fatal(d)
	}
	extra := c.Nodes[2]
	extra.ID = 4
	c.Nodes = append(c.Nodes, extra)
	d = inventoryDiff(&b, &c, "en")
	if d.Uncertain != 2 || d.Same != 0 || len(d.Rows[2].B) != 2 {
		t.Fatal(d)
	}
}
func TestInventoryPrivateSummary(t *testing.T) {
	a := new(App)
	sensitive := strings.NewReplacer("Atlas", "private-name", "1.0", "private-version", `"root"`, `"private-ref"`, `"group":"demo"`, `"group":"private-group","purl":"pkg:private/url","path":"/private-file"`).Replace(sampleBOM)
	x, e := a.keepInventory(0, []byte(sensitive), false)
	if e != nil {
		t.Fatal(e)
	}
	y, e := a.keepInventory(1, []byte(sampleBOM), false)
	if e != nil {
		t.Fatal(e)
	}
	for _, lang := range []string{"es", "en"} {
		v, e := a.CompareInventories(x.Key, y.Key, lang)
		if e != nil || strings.Contains(v.Preview, "private") || strings.Contains(v.Preview, "Atlas") || !strings.Contains(v.Preview, "provides") {
			t.Fatal(v, e)
		}
	}
}
func TestInventoryExport(t *testing.T) {
	a := new(App)
	x, _ := a.ImportInventory(0, true, "en")
	y, _ := a.ImportInventory(1, true, "en")
	d, e := a.CompareInventories(x.Key, y.Key, "en")
	if e != nil || d.Added != 1 || d.Removed != 1 || d.Changed != 2 || d.Same != 2 || !strings.Contains(d.Preview, "Unresolved 1") {
		t.Fatal(d, e)
	}
	p := filepath.Join(t.TempDir(), "summary.txt")
	save := func(preview string, choose func() (string, error)) (bool, error) {
		return a.exportInventory(x.Key, y.Key, "en", preview, choose)
	}
	choose := func() (string, error) { return p, nil }
	if ok, e := save(d.Preview, func() (string, error) { return "", nil }); ok || e != nil {
		t.Fatal("cancel")
	}
	if ok, e := save(d.Preview+"X", choose); ok || e != errInventoryPair {
		t.Fatal("untrusted data")
	}
	if ok, e := save(d.Preview, choose); !ok || e != nil {
		t.Fatal(e)
	}
	if ok, e := save(d.Preview, choose); ok || e != errCopyCreate {
		t.Fatal("overwrite")
	}
	if b, e := os.ReadFile(p); e != nil || string(b) != d.Preview {
		t.Fatal("export mismatch")
	}
	if ok, e := save(d.Preview, func() (string, error) { a.CloseInventory(y.Key); return p + "2.txt", nil }); ok || e != errInventoryPair {
		t.Fatal("stale")
	}
	if _, e = os.Stat(p + "2.txt"); !os.IsNotExist(e) {
		t.Fatal("stale write")
	}
	y, _ = a.keepInventory(1, []byte(sampleBOM), false)
	if _, e = a.CompareInventories(x.Key, y.Key, "es"); e != errInventoryPair {
		t.Fatal("mixed demo")
	}
}
