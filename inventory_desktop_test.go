package main

import "testing"

func TestInventorySlots(t *testing.T) {
	a := new(App)
	if _, e := a.ImportInventory(2, true, "en"); e == nil {
		t.Fatal("invalid slot")
	}
	x, e := a.ImportInventory(0, true, "es")
	if e != nil || !x.Demo || x.Stats.Cycles != 1 || x.Stats.Unresolved != 1 {
		t.Fatal(x, e)
	}
	y, e := a.ImportInventory(1, true, "en")
	if e != nil || x.Key == y.Key || y.Stats.Cycles != 0 {
		t.Fatal(y, e)
	}
	if _, e = a.keepInventory(0, nil, false); e == nil || a.inventories[0].Key != x.Key {
		t.Fatal("lost previous inventory")
	}
	z, e := a.keepInventory(0, []byte(sampleBOM), false)
	a.CloseInventory(x.Key)
	if e != nil || a.inventories[0].Key != z.Key || len(a.reports) != 0 {
		t.Fatal("stale close")
	}
	a.CloseInventory(z.Key)
	if a.inventories[0] != nil || a.inventories[1].Key != y.Key {
		t.Fatal("incorrect slot")
	}
}
