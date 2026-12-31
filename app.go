package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	packMu       sync.Mutex
	packDraft    *packDraft
	inventories  [2]*Inventory
	copyDraft    *copySession
	flows        map[int]*flow
	links        map[int]map[int]int
	sequence     int
	store        storage
	ctx          context.Context
	mu           sync.Mutex
	reports      map[int]Report
	next         int
	runs         []Run
	runID        int
	notify       func(Progress)
	stopImport   context.CancelFunc
	stopProposal context.CancelFunc
	transport    http.RoundTripper // nil outside tests
	agent        *agentRun
	edits        []*pendingEdit
	incident     *Incident
	watched      string
	credential   string // tests only
	stopDownload context.CancelFunc
	stopSpeech   context.CancelFunc
	checked      verified
	speechEngine string          // tests only
	speechTest   *speechArtifact // tests only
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
	a.dropLocked(a.next - 12)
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
func (a *App) Demo() Project {
	done := a.track("demo")
	p := a.keep(sample())
	a.setOrigin(p.Key, "demo", "")
	done(reviewed(p, nil))
	return p
}
func (a *App) CloseReview(k int) { a.mu.Lock(); defer a.mu.Unlock(); a.dropLocked(k) }
func (a *App) Import(lang string) (Project, error) {
	p, e := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: tr(lang, "Abrir archivo local", "Open local file"), Filters: []runtime.FileFilter{{DisplayName: tr(lang, "Proyectos, tráfico y documentos", "Projects, captures and documents"), Pattern: "*.zip;*.har;*.json;*.txt;*.log;*.md;*.yml;*.yaml;*.env;*.csv"}, {DisplayName: tr(lang, "Todos los archivos", "All files"), Pattern: "*"}}})
	if e != nil {
		return Project{}, errors.New("No se pudo abrir el selector.")
	}
	if p == "" {
		return Project{}, nil
	}
	done := a.track("file")
	a.progress("inspect", 0)
	r, e := inspect(p)
	if e != nil {
		done(outcome{err: e})
		return Project{}, e
	}
	r.origin = origin{"file", p}
	kept := a.keep(r)
	done(reviewed(kept, nil))
	return kept, nil
}
func markdown(r Report, done []int, lang string, d Changes) string {
	var b strings.Builder
	fmt.Fprintf(&b, tr(lang, "# ArrozTex · Revisión de privacidad\n\n%s · %d archivos de texto · %d omitidos · %d señales · %d coincidencias fuera del límite\n\n", "# ArrozTex · Privacy review\n\n%s · %d text files · %d skipped · %d signals · %d omitted matches\n\n"), r.When, r.Files, r.Skipped, len(r.Findings), r.Truncated)
	if r.Demo {
		b.WriteString(tr(lang, "**Demostración con datos ficticios.**\n\n", "**Demo with synthetic data.**\n\n"))
	}
	if r.External {
		b.WriteString(tr(lang, "Informe externo sin validación independiente. Cada código representa un hallazgo.\n\n", "External report without independent validation. Each code represents a finding.\n\n"))
	} else {
		b.WriteString(tr(lang, "Análisis estático por patrones. Se muestra la primera ubicación por regla y archivo o la primera entrada HAR de cada grupo. Revisar una señal no implica haberla corregido. No se incluyen nombres, contenido original ni resultados de IA.\n\n", "Static pattern review. Each group shows its first matching line or HAR entry. Reviewed signals may remain unresolved. File names, input content and AI output are excluded.\n\n"))
	}
	if d.Rows != nil {
		b.WriteString(d.summary(lang) + "\n\n")
	}
	codes := map[[32]byte]int{}
	status := map[int]bool{}
	for _, i := range done {
		status[i] = true
	}
	for i, f := range r.Findings {
		if codes[f.key] == 0 {
			codes[f.key] = len(codes) + 1
		}
		if lang == "en" {
			t := english[f.ID]
			f.Title, f.Why, f.Fix = t.Title, t.Why, t.Fix
		}
		state := tr(lang, "Pendiente", "Pending")
		if status[i] {
			state = tr(lang, "Revisada", "Reviewed")
		}
		fmt.Fprintf(&b, tr(lang, "## %02d · %s\n\n%s · Prioridad %s · %s · Archivo F%03d · %s\n\n%s\n\n%s\n\n", "## %02d · %s\n\n%s · Priority %s · %s · File F%03d · %s\n\n%s\n\n%s\n\n"), i+1, f.Title, f.ID, priority(lang, f.Level), state, codes[f.key], location(f, lang), f.Why, f.Fix)
	}
	if len(r.Findings) == 0 && !r.External {
		b.WriteString(tr(lang, "Sin coincidencias en las reglas aplicadas. Esto no certifica la seguridad del material.\n", "No matches under the current rules. This does not certify safety.\n"))
	}
	return b.String()
}
func (a *App) Export(k int, done []int, lang string, base int) (bool, error) {
	r, e := a.get(k)
	if e != nil {
		return false, e
	}
	d, e := a.Compare(base, k)
	if e != nil {
		return false, e
	}
	p, e := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: tr(lang, "Guardar informe sin nombres de archivo", "Save report without file names"), DefaultFilename: tr(lang, "ArrozTex-informe.md", "ArrozTex-report.md"), Filters: []runtime.FileFilter{{DisplayName: "Markdown", Pattern: "*.md"}}})
	if e != nil {
		return false, errors.New("No se pudo abrir el selector.")
	}
	if p == "" {
		return false, nil
	}
	finish := a.track("export")
	saved, e := writeReport(p, markdown(r, done, lang, d))
	finish(outcome{review: k, count: len(r.Findings), err: e})
	return saved, e
}
func writeReport(p, report string) (bool, error) {
	if !strings.EqualFold(filepath.Ext(p), ".md") {
		p += ".md"
	}
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return false, errors.New("Usa un nombre nuevo en una carpeta con permiso de escritura.")
	}
	_, e = f.WriteString(report)
	c := f.Close()
	if c != nil || e != nil {
		return false, errors.New("No se pudo completar el informe.")
	}
	return true, nil
}
