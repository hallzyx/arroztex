package main

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) DemoHAR() Project {
	r := fresh("Atlas.har")
	r.Demo = true
	r.scan(r.Name, []byte(`{"log":{"entries":[
 {"request":{"method":"POST","url":"https://example.invalid/login","headers":[{"name":"Cookie","value":"synthetic"}],"postData":{"text":"demo"}},"response":{"status":201,"cookies":[{"value":"synthetic"}],"content":{"text":"demo"}}},
 {"request":{"method":"GET","queryString":[{"name":"id","value":"123"}],"headers":[{"name":"Accept","value":"text/plain"}]},"response":{"status":200,"content":{"text":"demo"}}},
 {"request":{"method":"PATCH","headers":[{"name":"Authorization","value":"demo"}]},"response":{"status":403}}]}}`))
	return a.keep(r)
}

func (a *App) PreviewHAR(k int, opts HAROptions) (HARPreview, error) {
	r, err := a.get(k)
	if err != nil {
		return HARPreview{}, err
	}
	_, p, err := r.Capture.build(opts)
	return p, err
}

type CopyResult struct {
	Saved   bool
	Entries int
}

func (a *App) SaveHAR(k int, opts HAROptions, digest, lang string) (CopyResult, error) {
	p, err := a.PreviewHAR(k, opts)
	if err != nil {
		return CopyResult{}, err
	}
	if p.Digest != digest {
		return CopyResult{}, errors.New("Vuelve a consultar la vista previa.")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           tr(lang, "Guardar nueva copia HAR", "Save new HAR copy"),
		DefaultFilename: "ArrozTex-redacted.har",
		Filters:         []runtime.FileFilter{{DisplayName: "HTTP Archive", Pattern: "*.har"}},
	})
	if err != nil {
		return CopyResult{}, errors.New("No se pudo abrir el selector.")
	}
	if path == "" {
		return CopyResult{}, nil
	}
	if !strings.EqualFold(filepath.Ext(path), ".har") {
		path += ".har"
	}
	if strings.Contains(strings.TrimPrefix(path, filepath.VolumeName(path)), ":") {
		return CopyResult{}, errors.New("Usa un nombre nuevo en una carpeta con permiso de escritura.")
	}
	r, err := a.get(k)
	if err != nil {
		return CopyResult{}, err
	}
	done := a.track("har")
	n, err := saveHAR(path, r.Capture, opts, digest)
	done(outcome{review: k, count: n, err: err})
	return CopyResult{Saved: err == nil, Entries: n}, err
}
