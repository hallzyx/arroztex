package main

import "testing"

func TestCredentialStore(t *testing.T) {
	a := &App{credential: "ArrozTex/test-" + t.Name()}
	defer a.ForgetKey()
	want := Provider{Kind: "custom", Base: "http://127.0.0.1:1234/v1", Model: "synthetic", Key: "synthetic-value"}
	if e := a.SaveKey(want); e != nil {
		t.Fatal(e)
	}
	if got := a.LoadKey(); got != want {
		t.Fatal("stored connection differs")
	}
	if e := a.ForgetKey(); e != nil {
		t.Fatal(e)
	}
	if got := a.LoadKey(); got.Key != "" {
		t.Fatal("key survived removal")
	}
}
