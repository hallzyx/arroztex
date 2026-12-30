package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var errCopyPath = errors.New("Usa un archivo local normal sin enlaces ni rutas relativas.")

const demoConfig = "mode=demo\r\nAPI_KEY=EXAMPLE_NOT_REAL\r\nretries=2\r\npassword=synthetic_value\r\nAuthorization: Bearer synthetic\r\n"

type copySession struct {
	plan          proposal
	file          os.FileInfo
	ticket, edits int
	demo          bool
}

// Pin each parent directory and reject links and navigation components.
func openCopyParent(path string) (*os.Root, string, error) {
	path = filepath.FromSlash(path)
	vol := filepath.VolumeName(path)
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.HasPrefix(path, `\\`) || strings.ContainsAny(path[len(vol):], ":\x00") {
		return nil, "", errCopyPath
	}
	parts := strings.Split(strings.TrimPrefix(path[len(vol):], string(os.PathSeparator)), string(os.PathSeparator))
	for _, name := range parts {
		if !filepath.IsLocal(name) || name == "." || name == ".." || strings.TrimRight(name, ". ") != name || strings.Contains(name, `\`) {
			return nil, "", errCopyPath
		}
	}
	root, err := os.OpenRoot(vol + string(os.PathSeparator))
	if err != nil {
		return nil, "", errCopyPath
	}
	for _, name := range parts[:len(parts)-1] {
		info, e := root.Lstat(name)
		if e != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			root.Close()
			return nil, "", errCopyPath
		}
		next, e := root.OpenRoot(name)
		root.Close()
		if e != nil {
			return nil, "", errCopyPath
		}
		check, e := next.Stat(".")
		if e != nil || !os.SameFile(info, check) {
			next.Close()
			return nil, "", errCopyPath
		}
		root = next
	}
	return root, parts[len(parts)-1], nil
}
func readCopySource(path string) ([]byte, os.FileInfo, error) {
	return readLocalFile(path, maxOne)
}
func readLocalFile(path string, limit int64) ([]byte, os.FileInfo, error) {
	root, name, e := openCopyParent(path)
	if e != nil {
		return nil, nil, e
	}
	defer root.Close()
	info, e := root.Lstat(name)
	if e != nil || !info.Mode().IsRegular() {
		return nil, nil, errCopyPath
	}
	if info.Size() > limit {
		return nil, nil, errLayout
	}
	f, e := root.Open(name)
	if e != nil {
		return nil, nil, errCopyPath
	}
	defer f.Close()
	checked, e := f.Stat()
	if e != nil || !checked.Mode().IsRegular() || !os.SameFile(info, checked) {
		return nil, nil, errCopyPath
	}
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil || int64(len(b)) != checked.Size() {
		return nil, nil, errStaleCopy
	}
	return b, checked, nil
}

func (a *App) prepareCopy(path string, demo bool) (RedactionPreview, error) {
	a.mu.Lock()
	a.copyDraft = nil
	a.mu.Unlock()
	data := []byte(demoConfig)
	var info os.FileInfo
	var err error
	isJSON := false
	if demo {
		path = ""
	} else {
		switch strings.ToLower(filepath.Ext(path)) {
		case ".json":
			isJSON = true
		case ".env", ".ini", ".txt", ".log", ".cfg", ".conf", ".properties":
		default:
			return RedactionPreview{}, errLayout
		}
		data, info, err = readCopySource(path)
		if err != nil {
			return RedactionPreview{}, err
		}
	}
	plan, edits, _, err := propose(path, data, isJSON)
	if err != nil {
		return RedactionPreview{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.sequence++
	if len(edits) > 0 {
		a.copyDraft = &copySession{plan, info, a.sequence, len(edits), demo}
	}
	return RedactionPreview{proposalVersion, a.sequence, demo, isJSON, edits}, nil
}
func (a *App) PreviewCopy(demo bool, lang string) (RedactionPreview, error) {
	if demo {
		return a.prepareCopy("", true)
	}
	path, e := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:           tr(lang, "Elegir texto o configuración", "Choose text or configuration"),
		Filters:         []runtime.FileFilter{{DisplayName: "Text / JSON", Pattern: "*.txt;*.json;*.env;*.ini;*.cfg;*.conf;*.properties;*.log"}},
		ShowHiddenFiles: true,
	})
	if e != nil {
		return RedactionPreview{}, errors.New("No se pudo abrir el selector.")
	}
	if path == "" {
		return RedactionPreview{}, nil
	}
	return a.prepareCopy(path, false)
}
func (a *App) RejectCopy(ticket int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.copyDraft != nil && a.copyDraft.ticket == ticket {
		a.copyDraft = nil
	}
}
