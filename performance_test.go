package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func benchmarkRead(b *testing.B, files, size int) {
	buf := bytes.Repeat([]byte("demo=ok\n"), size/8)
	name := filepath.Join(b.TempDir(), "sample")
	if files == 1 {
		name += ".txt"
		if e := os.WriteFile(name, buf, 0600); e != nil {
			b.Fatal(e)
		}
	} else {
		name += ".zip"
		f, e := os.Create(name)
		if e != nil {
			b.Fatal(e)
		}
		z := zip.NewWriter(f)
		for i := 0; i < files; i++ {
			dst, e := z.Create(fmt.Sprintf("demo/%04d.txt", i))
			if e != nil {
				b.Fatal(e)
			}
			if _, e = dst.Write(buf); e != nil {
				b.Fatal(e)
			}
		}
		if e = z.Close(); e != nil {
			b.Fatal(e)
		}
		if e = f.Close(); e != nil {
			b.Fatal(e)
		}
	}
	b.SetBytes(int64(files * size))
	for b.Loop() {
		r, e := inspect(name)
		if e != nil || r.Files != files || r.Skipped != 0 || r.Bytes != files*size {
			b.Fatal("incomplete read", e)
		}
	}
}
func BenchmarkText(b *testing.B)    { benchmarkRead(b, 1, maxOne) }
func BenchmarkArchive(b *testing.B) { benchmarkRead(b, 256, 32<<10) }
func BenchmarkInventory(b *testing.B) {
	data := inventoryRing()
	for b.Loop() {
		v, e := inventoryGraph(data)
		if e != nil || v.Stats.Edges != inventoryNodes || v.Stats.Cycles != 1 {
			b.Fatal("bad ring", e)
		}
	}
}
func BenchmarkPack(b *testing.B) {
	data := []byte(examplePack)
	for b.Loop() {
		if _, e := validatePack(data); e != nil {
			b.Fatal(e)
		}
	}
}
func BenchmarkHistory(b *testing.B) {
	a := new(App)
	a.store.dir = b.TempDir()
	b.Cleanup(a.store.close)
	id, e := a.SaveWorkspace(0, "Bench")
	if e != nil {
		b.Fatal(e)
	}
	if e = a.SaveReview(id, a.Demo().Key, 0, ReviewMeta{}); e != nil {
		b.Fatal(e)
	}
	db, e := a.store.open()
	if e != nil {
		b.Fatal(e)
	}
	_, e = db.Exec(`WITH RECURSIVE nums(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM nums WHERE n<999)
 INSERT INTO snapshots(workspace,saved,snapshot,summary)
 SELECT workspace,saved,snapshot,summary FROM snapshots CROSS JOIN nums WHERE id=1`)
	if e != nil {
		b.Fatal(e)
	}
	for b.Loop() {
		rows, e := a.History(id)
		if e != nil || len(rows) != 1000 {
			b.Fatal("history", len(rows), e)
		}
	}
}
