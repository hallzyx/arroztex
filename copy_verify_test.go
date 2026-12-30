package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyCopyFailsClosed(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "result.txt")
	b := []byte("password=[REDACTED]\n")
	info, e := createCopy(p, b)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = verifyCopy(p, info, b, false); e != nil {
		t.Fatal(e)
	}
	if _, e = verifyCopy(p, info, b, true); e != errUnverified {
		t.Fatal("invalid JSON")
	}
	if e = os.Rename(p, p+".old"); e != nil {
		t.Fatal(e)
	}
	if _, e = verifyCopy(p, info, b, false); e != errUnverified {
		t.Fatal("missing")
	}
	other, e := createCopy(p, b)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = verifyCopy(p, info, b, false); e != errUnverified {
		t.Fatal("identity")
	}
	bad := []byte("password=NOT_CLEAN\n")
	if e = os.WriteFile(p, bad, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = verifyCopy(p, other, b, false); e != errUnverified {
		t.Fatal("modified")
	}
	if _, e = verifyCopy(p, other, bad, false); e != errUnverified {
		t.Fatal("unredacted")
	}
}

func TestCopyEvidenceRoundTrip(t *testing.T) {
	a := testApp(t)
	d := t.TempDir()
	src := filepath.Join(d, "private-original.json")
	orig := []byte(`{"password":"private-password","other":"private-output /var/run/docker.sock","token":"x"}`)
	if e := os.WriteFile(src, orig, 0600); e != nil {
		t.Fatal(e)
	}
	makePair := func(file string) SavedCopy {
		v, e := a.prepareCopy(src, false)
		if e != nil {
			t.Fatal(e)
		}
		result, e := a.approveCopy(v.Ticket, choosePath(filepath.Join(d, file)))
		if e != nil || !result.Saved || result.After.Review.Redactions != 2 || result.Changes.Absent != 1 || result.Changes.Persistent != 1 || result.Changes.Partial {
			t.Fatal(result, e)
		}
		b, e := os.ReadFile(src)
		if e != nil || !bytes.Equal(b, orig) {
			t.Fatal("source changed")
		}
		return result
	}
	x, y := makePair("private-dest.json"), makePair("another.json")
	if _, e := a.Compare(x.Before.Key, y.After.Key); e == nil {
		t.Fatal("unrelated comparison")
	}
	w, e := a.SaveWorkspace(0, "test")
	if e != nil {
		t.Fatal(e)
	}
	rows, e := a.History(w)
	if e != nil || len(rows) != 0 {
		t.Fatal("auto-saved")
	}
	meta := ReviewMeta{CopyNote: "manual evidence only"}
	if a.SaveReview(w, x.Before.Key, 0, meta) == nil || a.SaveReview(w, x.After.Key, x.Before.Key, ReviewMeta{CopyNote: strings.Repeat("ñ", 1001)}) == nil {
		t.Fatal("invalid evidence")
	}
	if e = a.SaveReview(w, x.After.Key, x.Before.Key, meta); e != nil {
		t.Fatal(e)
	}
	var blob []byte
	if e = a.store.db.QueryRow("SELECT snapshot FROM snapshots").Scan(&blob); e != nil {
		t.Fatal(e)
	}
	bridge, e := json.Marshal(x)
	if e != nil || bytes.Contains(blob, []byte("private-")) || bytes.Contains(bridge, []byte("private-")) {
		t.Fatal("leak")
	}
	a.store.close()
	rows, e = a.History(w)
	if e != nil || len(rows) != 1 || rows[0].Redactions != 2 || !rows[0].Pair {
		t.Fatal(rows, e)
	}
	restored, e := a.RestoreReview(w, rows[0].ID)
	if e != nil || restored.Meta.CopyNote != meta.CopyNote || restored.Baseline == nil || restored.Current.Review.Redactions != 2 {
		t.Fatal(e)
	}
	delta, e := a.Compare(restored.Baseline.Key, restored.Current.Key)
	if e != nil || delta.Absent != 1 || delta.Persistent != 1 {
		t.Fatal(delta, e)
	}
	report := markdown(restored.Current.Review, nil, "en", delta)
	if strings.Contains(report, meta.CopyNote) || strings.Contains(report, "private-") {
		t.Fatal("export leak")
	}
}
