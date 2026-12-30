package main

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func choosePath(p string) func(string) (string, error) {
	return func(string) (string, error) { return p, nil }
}
func TestApproveCopy(t *testing.T) {
	for _, name := range []string{"success", "cancel", "missing", "changed", "replaced", "collision", "same", "linked", "traversal", "extension", "rejected"} {
		t.Run(name, func(t *testing.T) {
			d := t.TempDir()
			src, dst := filepath.Join(d, "old.txt"), filepath.Join(d, "new.txt")
			original := "example=yes\napi_key=PRIVATE_VALUE\n"
			put := func(path, body string) {
				if e := os.WriteFile(path, []byte(body), 0600); e != nil {
					t.Fatal(e)
				}
			}
			put(src, original)
			a := new(App)
			v, e := a.prepareCopy(src, false)
			if e != nil {
				t.Fatal(e)
			}
			if name == "rejected" {
				a.RejectCopy(v.Ticket)
			}
			got, e := a.approveCopy(v.Ticket, func(ext string) (string, error) {
				switch name {
				case "cancel":
					return "", nil
				case "missing":
					if e := os.Remove(src); e != nil {
						t.Fatal(e)
					}
				case "changed":
					original = "api_key=CHANGED\n"
					put(src, original)
				case "replaced":
					if e := os.Rename(src, src+".old"); e != nil {
						t.Fatal(e)
					}
					put(src, original)
				case "collision":
					put(dst, "preserve")
				case "same":
					return src, nil
				case "linked":
					if os.Symlink(src, dst) != nil {
						t.Skip("no link support")
					}
				case "traversal":
					return d + "/../" + filepath.Base(d) + "/new.txt", nil
				case "extension":
					return dst + ".exe", nil
				}
				return dst, nil
			})
			if (name == "success") != got.Saved || ((name == "success" || name == "cancel") != (e == nil)) {
				t.Fatal(got, e)
			}
			if _, e = a.approveCopy(v.Ticket, choosePath(dst)); !errors.Is(e, errStaleCopy) {
				t.Fatal("replayed approval")
			}
			b, e := os.ReadFile(src)
			if name != "missing" && (e != nil || string(b) != original) {
				t.Fatal("source modified")
			}
			b, e = os.ReadFile(dst)
			switch name {
			case "success":
				if string(b) != "example=yes\napi_key=[REDACTED]\n" {
					t.Fatal("wrong copy")
				}
			case "collision":
				if string(b) != "preserve" {
					t.Fatal("overwritten")
				}
			case "linked":
				if string(b) != original {
					t.Fatal("followed link")
				}
			default:
				if !os.IsNotExist(e) {
					t.Fatal("unexpected output")
				}
			}
		})
	}
}

type shortWriter struct{}

func (shortWriter) Write(b []byte) (int, error) { return len(b) - 1, nil }
func TestCopySingleUse(t *testing.T) {
	if writeRedacted(shortWriter{}, []byte("example")) == nil {
		t.Fatal("short write accepted")
	}
	a := new(App)
	draft, _ := a.PreviewCopy(true, "en")
	var opened atomic.Int32
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a.approveCopy(draft.Ticket, func(string) (string, error) { opened.Add(1); return "", nil })
		}()
	}
	wg.Wait()
	if opened.Load() != 1 {
		t.Fatal(opened.Load())
	}
}
