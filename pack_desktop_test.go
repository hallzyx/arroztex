package main

import (
	"os"
	"testing"
)

func TestPackPreviewIsInert(t *testing.T) {
	a := testApp(t)
	first, e := a.PreviewPack(true, "es")
	if e != nil || first.Ticket == 0 || len(first.Digest) != 64 || !first.Demo {
		t.Fatal(first, e)
	}
	b := []byte(examplePack)
	second, e := a.preparePack(b, false)
	b[0] = 0
	if e != nil || second.Digest != first.Digest || second.Ticket == first.Ticket || a.packDraft.data[0] != '{' {
		t.Fatal("unbound preview")
	}
	a.DiscardPack(first.Ticket)
	if a.packDraft == nil {
		t.Fatal("late discard")
	}
	a.DiscardPack(second.Ticket)
	if a.packDraft != nil {
		t.Fatal("retained draft")
	}
	if entries, e := os.ReadDir(a.store.dir); e != nil || len(entries) > 0 || len(a.reports) != 0 {
		t.Fatal("preview altered disk or review")
	}
}
