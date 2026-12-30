package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var errCopyCreate = errors.New("Elige un nombre nuevo. No se reemplazan archivos existentes.")
var errCopyFailed = errors.New("No se pudo completar la copia. No compartas ningún archivo parcial.")

type SavedCopy struct {
	Saved         bool
	Before, After Project
	Changes       Changes
}

func (a *App) takeCopy(ticket int) (*copySession, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.copyDraft
	if s == nil || ticket != s.ticket {
		return nil, errStaleCopy
	}
	// A cancellation or a failed attempt must not leave a reusable approval.
	a.copyDraft = nil
	return s, nil
}

func (s *copySession) original() ([]byte, error) {
	if s.demo {
		return []byte(demoConfig), nil
	}
	b, info, e := readCopySource(s.plan.source)
	if e != nil || !os.SameFile(s.file, info) || !info.ModTime().Equal(s.file.ModTime()) {
		return nil, errStaleCopy
	}
	return b, nil
}

func writeRedacted(dst io.Writer, out []byte) error {
	n, e := dst.Write(out)
	if e != nil || n != len(out) {
		return errCopyFailed
	}
	return nil
}
func createCopy(path string, out []byte) (os.FileInfo, error) {
	root, name, e := openCopyParent(path)
	if e != nil {
		return nil, e
	}
	defer root.Close()
	f, e := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, errCopyCreate
	}
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || writeRedacted(f, out) != nil || f.Sync() != nil {
		f.Close()
		return nil, errCopyFailed
	}
	if f.Close() != nil {
		return nil, errCopyFailed
	}
	return info, nil
}

// Destination selection is native. The bridge cannot supply pathnames or new content.
func (a *App) ApproveCopy(ticket int, lang string) (SavedCopy, error) {
	return a.approveCopy(ticket, func(ext string) (string, error) {
		path, e := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
			Title:           tr(lang, "Guardar una copia nueva", "Save a new copy"),
			DefaultFilename: "ArrozTex-redacted" + ext,
			Filters:         []runtime.FileFilter{{DisplayName: "ArrozTex " + ext, Pattern: "*" + ext}},
		})
		if e != nil {
			return "", errors.New("No se pudo abrir el selector.")
		}
		return path, nil
	})
}
func (a *App) approveCopy(ticket int, choose func(string) (string, error)) (SavedCopy, error) {
	var result SavedCopy
	s, e := a.takeCopy(ticket)
	if e != nil {
		return result, e
	}
	ext := ".txt"
	if s.plan.json {
		ext = ".json"
	}
	path, e := choose(ext)
	if e != nil || path == "" {
		return result, e
	}
	if filepath.Ext(path) == "" {
		path += ext
	}
	if !strings.EqualFold(filepath.Ext(path), ext) {
		return result, errCopyPath
	}
	original, e := s.original()
	if e != nil {
		return result, e
	}
	out, e := s.plan.rebuild(s.plan.source, original)
	if e != nil {
		return result, e
	}
	created, e := createCopy(path, out)
	if e != nil {
		return result, e
	}
	b, e := verifyCopy(path, created, out, s.plan.json)
	if e != nil {
		return result, e
	}
	return a.copyResults(s, original, b), nil
}
