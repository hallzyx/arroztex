package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx     context.Context
	mu      sync.Mutex
	reports map[int]Report
	next    int
}
type Project struct {
	Key    int
	Review Report
}

func (a *App) keep(r Report) Project {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.reports == nil {
		a.reports = make(map[int]Report)
	}
	a.next++
	a.reports[a.next] = r
	delete(a.reports, a.next-12)
	return Project{a.next, r}
}
func (a *App) get(k int) (Report, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, ok := a.reports[k]
	if !ok {
		return r, errors.New("El análisis ya no está en memoria.")
	}
	return r, nil
}
func (a *App) Demo() Project     { return a.keep(sample()) }
func (a *App) CloseReview(k int) { a.mu.Lock(); defer a.mu.Unlock(); delete(a.reports, k) }
func (a *App) Import() (Project, error) {
	p, e := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Abrir archivo local", Filters: []runtime.FileFilter{{DisplayName: "Proyectos, tráfico y documentos", Pattern: "*.zip;*.har;*.json;*.txt;*.log;*.md;*.yml;*.yaml;*.env;*.csv"}, {DisplayName: "Todos los archivos", Pattern: "*"}}})
	if e != nil {
		return Project{}, errors.New("No se pudo abrir el selector.")
	}
	if p == "" {
		return Project{}, nil
	}
	r, e := inspect(p)
	if e != nil {
		return Project{}, e
	}
	return a.keep(r), nil
}
func markdown(r Report, done []int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ArrozTex · Revisión de privacidad\n\n%s · %d archivos de texto · %d omitidos · %d señales · %d coincidencias fuera del límite\n\n", r.When, r.Files, r.Skipped, len(r.Findings), r.Truncated)
	if r.Demo {
		b.WriteString("**Demostración con datos ficticios.**\n\n")
	}
	b.WriteString("Análisis estático por patrones. Se muestra la primera ubicación por regla y archivo o la primera entrada HAR de cada grupo. Revisar una señal no implica haberla corregido. No se incluyen nombres, contenido original ni resultados de IA.\n\n")
	codes := map[string]int{}
	status := map[int]bool{}
	for _, i := range done {
		status[i] = true
	}
	for i, f := range r.Findings {
		if codes[f.File] == 0 {
			codes[f.File] = len(codes) + 1
		}
		state := "Pendiente"
		if status[i] {
			state = "Revisada"
		}
		fmt.Fprintf(&b, "## %02d · %s\n\n%s · Prioridad %s · %s · Archivo F%03d · %s\n\n%s\n\n%s\n\n", i+1, f.Title, f.ID, f.Level, state, codes[f.File], location(f), f.Why, f.Fix)
	}
	if len(r.Findings) == 0 {
		b.WriteString("Sin coincidencias en las reglas aplicadas. Esto no certifica la seguridad del material.\n")
	}
	return b.String()
}
func (a *App) Export(k int, done []int) (bool, error) {
	r, e := a.get(k)
	if e != nil {
		return false, e
	}
	p, e := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "Guardar informe sin nombres de archivo", DefaultFilename: "ArrozTex-informe.md", Filters: []runtime.FileFilter{{DisplayName: "Markdown", Pattern: "*.md"}}})
	if e != nil {
		return false, errors.New("No se pudo abrir el selector.")
	}
	if p == "" {
		return false, nil
	}
	if !strings.EqualFold(filepath.Ext(p), ".md") {
		p += ".md"
	}
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return false, errors.New("Usa un nombre nuevo en una carpeta con permiso de escritura.")
	}
	_, e = f.WriteString(markdown(r, done))
	c := f.Close()
	if c != nil || e != nil {
		return false, errors.New("No se pudo completar el informe.")
	}
	return true, nil
}
