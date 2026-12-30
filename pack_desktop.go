package main

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed examples/study-pack.json
var examplePack string

type PackPreview struct {
	Pack   Pack
	Digest string
	Ticket int
	Demo   bool
}
type packDraft struct {
	preview PackPreview
	data    []byte
}

func inspectPackBytes(data []byte) (PackPreview, error) {
	p, e := validatePack(data)
	if e != nil {
		return PackPreview{}, e
	}
	return PackPreview{Pack: p, Digest: fmt.Sprintf("%x", sha256.Sum256(data))}, nil
}
func (a *App) preparePack(data []byte, demo bool) (PackPreview, error) {
	v, e := inspectPackBytes(data)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.packDraft = nil
	if e != nil {
		return PackPreview{}, e
	}
	a.sequence++
	v.Ticket = a.sequence
	v.Demo = demo
	a.packDraft = &packDraft{v, append([]byte(nil), data...)}
	return v, nil
}
func (a *App) PreviewPack(demo bool, lang string) (PackPreview, error) {
	if demo {
		return a.preparePack([]byte(examplePack), true)
	}
	name, e := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   tr(lang, "Elegir un paquete local", "Choose a local display pack"),
		Filters: []runtime.FileFilter{{DisplayName: "ArrozTex JSON", Pattern: "*.json"}},
	})
	if e != nil {
		return PackPreview{}, errCopyPath
	}
	if name == "" {
		return PackPreview{}, nil
	}
	if !strings.EqualFold(filepath.Ext(name), ".json") {
		return PackPreview{}, errPack
	}
	data, _, e := readLocalFile(name, packBytes)
	if e != nil {
		return PackPreview{}, errPack
	}
	return a.preparePack(data, false)
}
func (a *App) DiscardPack(ticket int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.packDraft != nil && a.packDraft.preview.Ticket == ticket {
		a.packDraft = nil
	}
}
