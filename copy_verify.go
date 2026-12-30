package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"os"
)

var errUnverified = errors.New("La copia se escribió pero no se pudo verificar. No la compartas.")

func verifyCopy(path string, created os.FileInfo, expected []byte, isJSON bool) ([]byte, error) {
	b, info, e := readCopySource(path)
	if e != nil || !os.SameFile(created, info) || !bytes.Equal(b, expected) {
		return nil, errUnverified
	}
	_, edits, _, e := propose("", b, isJSON)
	if e != nil || len(edits) != 0 {
		return nil, errUnverified
	}
	return b, nil
}

// Use a fresh, path-independent identity so unrelated files never compare as a pair.
func (a *App) copyResults(s *copySession, src, actual []byte) SavedCopy {
	before, after := fresh("A"), fresh("B")
	id := rand.Text()
	before.CopyPair, after.CopyPair = id, id
	before.Demo, after.Demo = s.demo, s.demo
	after.Redactions = s.edits
	before.scan("A-B", src)
	after.scan("A-B", actual)
	return SavedCopy{true, a.keep(before), a.keep(after), compare(before, after)}
}
