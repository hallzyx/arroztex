package main

import (
	"context"
	"os"
	"testing"
)

// Only a fixed public source is allowed in this opt-in network test.
func TestPublicSource(t *testing.T) {
	if os.Getenv("ARROZTEX_PUBLIC_CHECK") != "1" {
		t.Skip("network check disabled")
	}
	a := &App{ctx: context.Background()}
	p, e := a.ImportGitHub("https://github.com/hallzyx/arroztex", "en")
	if e != nil || p.Review.Files == 0 || p.Review.Demo {
		t.Fatal("public source import failed", e)
	}
	t.Logf("Read %d public source files", p.Review.Files)
}
