package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The agent can only propose a change. Nothing is written until the person
// approves that exact change after seeing the old and new lines. Writes stay
// inside the folder or file the person loaded, keep a backup and can be undone.

const (
	maxProposals = 40
	editLines    = 120
	editChars    = 4000
	maxEditFile  = 3 << 20
)

// Edit is one proposed replacement of a range of lines.
type Edit struct {
	ID, Start, End                          int
	Path, Old, New, Reason, Status, Caution string
}

type pendingEdit struct {
	Edit
	review        int
	kind, at      string
	before, after []byte
}

var (
	errEdit      = errors.New("Ese cambio ya no está disponible.")
	errEditStale = errors.New("El archivo cambió desde la propuesta. Vuelve a cargar el código e investiga otra vez.")
	errUndo      = errors.New("No se puede deshacer porque el archivo cambió después. Deshaz primero los cambios más nuevos.")
	errEditWrite = errors.New("No se pudo escribir el archivo. Comprueba los permisos y que no esté abierto en otro programa.")
)

// editable reports whether the loaded origin can be written back.
func editable(o origin) bool {
	return o.kind == "folder" || o.kind == "file" && !strings.HasSuffix(strings.ToLower(o.at), ".zip")
}

// openTarget pins the loaded folder, so a name can never leave it.
func openTarget(kind, at, name string) (*os.Root, string, error) {
	dir := at
	if kind == "file" {
		dir, name = filepath.Dir(at), filepath.Base(at)
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return nil, "", errEditWrite
	}
	return root, filepath.FromSlash(name), nil
}

func readTarget(root *os.Root, name string) ([]byte, os.FileMode, error) {
	info, e := root.Lstat(name)
	if e != nil || !info.Mode().IsRegular() || info.Size() > maxEditFile {
		return nil, 0, errEditStale
	}
	f, e := root.Open(name)
	if e != nil {
		return nil, 0, errEditWrite
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, maxEditFile+1))
	if e != nil || len(data) > maxEditFile || !utf8.Valid(data) {
		return nil, 0, errEditStale
	}
	return data, info.Mode().Perm(), nil
}

// replaceFile writes beside the target and renames over it.
func replaceFile(root *os.Root, name string, data []byte, mode os.FileMode) error {
	temp := name + ".arroztex-tmp"
	f, e := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if e != nil {
		return errEditWrite
	}
	_, e = f.Write(data)
	if c := f.Close(); e == nil {
		e = c
	}
	if e == nil {
		e = root.Rename(temp, name)
	}
	if e != nil {
		root.Remove(temp)
		return errEditWrite
	}
	return nil
}

func plainLines(data []byte) []string {
	lines := strings.Split(string(data), "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	return lines
}

// safeText rejects controls and invisible marks, which could hide what a change
// really does from the person approving it.
func safeText(s string) bool {
	for _, c := range s {
		if c != '\n' && c != '\t' && (unicode.IsControl(c) || unicode.In(c, unicode.Cf, unicode.Zl, unicode.Zp)) {
			return false
		}
	}
	return utf8.ValidString(s)
}

// caution names files whose content can run on install, build or deploy.
func caution(name string) string {
	lower := strings.ToLower(name)
	base := path.Base(lower)
	switch {
	case base == "package.json", base == "makefile", strings.HasPrefix(base, "dockerfile"),
		strings.HasPrefix(base, "docker-compose"), strings.HasPrefix(base, "compose."),
		strings.HasSuffix(base, ".sh"), strings.HasSuffix(base, ".ps1"), strings.HasSuffix(base, ".bat"),
		strings.HasPrefix(lower, ".github/"), strings.Contains(lower, "/.github/"), strings.HasPrefix(lower, ".husky/"),
		base == "manifest.json", strings.HasPrefix(base, ".env"):
		return "run"
	}
	return ""
}

// propose validates one change from the model against the file on disk. The
// answer to the model never includes the real content.
func (a *App) propose(review int, files []sourceFile, arguments, lang string) string {
	no := func(es, en string) string { return tr(lang, es, en) }
	var in struct {
		Path, Text, Reason string
		Start, End         int
	}
	if json.Unmarshal([]byte(arguments), &in) != nil {
		return no("Argumentos no válidos.", "Invalid arguments.")
	}
	r, e := a.get(review)
	if e != nil || !editable(r.origin) {
		return no("Este origen no se puede editar. Solo una carpeta o un archivo local.", "This source cannot be edited. Only a local folder or file.")
	}
	seen := ""
	found := false
	for _, f := range files {
		if f.name == in.Path {
			seen, found = f.text, true
		}
	}
	lower := strings.ToLower(in.Path)
	if !found || lower == ".git" || strings.HasPrefix(lower, ".git/") || strings.Contains(lower, "/.git/") {
		return no("Ese archivo no se puede editar.", "That file cannot be edited.")
	}
	text := strings.ReplaceAll(in.Text, "\r\n", "\n")
	text = strings.TrimSuffix(text, "\n")
	if utf8.RuneCountInString(text) > editChars || strings.Count(text, "\n") >= editLines || !safeText(text) {
		return no("El texto nuevo es demasiado largo o tiene caracteres invisibles.", "The new text is too long or has invisible characters.")
	}
	if strings.Contains(text, hiddenLine) || strings.Contains(text, "[oculto]") {
		return no("No copies marcas de líneas ocultas en el texto nuevo.", "Do not copy hidden-line markers into the new text.")
	}
	root, name, e := openTarget(r.origin.kind, r.origin.at, in.Path)
	if e != nil {
		return no("No se pudo leer el archivo.", "Could not read the file.")
	}
	defer root.Close()
	data, _, e := readTarget(root, name)
	if e != nil || hideSecrets(in.Path, string(data)) != seen {
		return no("El archivo cambió en disco. La persona debe volver a cargar el código.", "The file changed on disk. The person must load the code again.")
	}
	lines := plainLines(data)
	if in.Start < 1 || in.End < in.Start || in.End > len(lines) || in.End-in.Start >= editLines {
		return no("Rango de líneas no válido.", "Invalid line range.")
	}
	old := strings.Join(lines[in.Start-1:in.End], "\n")
	if old == text {
		return no("El cambio no modifica nada.", "The change does nothing.")
	}
	reason, _ := oneLine(in.Reason, 300)
	a.mu.Lock()
	defer a.mu.Unlock()
	// Old decisions make room; pending ones are never dropped.
	for i := 0; i < len(a.edits) && len(a.edits) >= maxProposals; i++ {
		if a.edits[i].Status != "proposed" {
			a.edits = append(a.edits[:i:i], a.edits[i+1:]...)
			i--
		}
	}
	if len(a.edits) >= maxProposals {
		return no("Hay demasiados cambios pendientes.", "Too many pending changes.")
	}
	a.sequence++
	a.edits = append(a.edits, &pendingEdit{
		Edit:   Edit{ID: a.sequence, Start: in.Start, End: in.End, Path: in.Path, Old: old, New: text, Reason: reason, Status: "proposed", Caution: caution(in.Path)},
		review: review, kind: r.origin.kind, at: r.origin.at,
	})
	return fmt.Sprintf(tr(lang, "Propuesta %d registrada. La persona decidirá; todavía NO está aplicada.", "Proposal %d recorded. The person will decide; it is NOT applied yet."), a.sequence)
}

func oneLine(s string, limit int) (string, bool) {
	s = strings.ReplaceAll(s, "\n", " ")
	if runes := []rune(s); len(runes) > limit {
		s = string(runes[:limit-1]) + "…"
	}
	return text(s, limit)
}

// Edits lists the changes proposed for the same loaded folder or file, so they
// stay available after it is read again.
func (a *App) Edits(review int) []Edit {
	out := []Edit{}
	r, e := a.get(review)
	if e != nil {
		return out
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, p := range a.edits {
		if p.at == r.origin.at && p.kind == r.origin.kind {
			out = append(out, p.Edit)
		}
	}
	return out
}

func (a *App) edit(id int) *pendingEdit {
	for _, p := range a.edits {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// locate finds the old block where it was, or in its only other place.
func locate(lines, old []string, at int) int {
	same := func(i int) bool {
		if i < 0 || i+len(old) > len(lines) {
			return false
		}
		for j := range old {
			if strings.TrimSuffix(lines[i+j], "\r") != old[j] {
				return false
			}
		}
		return true
	}
	if same(at) {
		return at
	}
	found := -1
	for i := range lines {
		if same(i) {
			if found >= 0 {
				return -1
			}
			found = i
		}
	}
	return found
}

// ApplyEdit writes one approved change after saving a backup.
func (a *App) ApplyEdit(id int) (Edit, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.edit(id)
	if p == nil || p.Status != "proposed" && p.Status != "undone" {
		return Edit{}, errEdit
	}
	root, name, e := openTarget(p.kind, p.at, p.Path)
	if e != nil {
		return Edit{}, e
	}
	defer root.Close()
	data, mode, e := readTarget(root, name)
	if e != nil {
		return Edit{}, e
	}
	lines := strings.Split(string(data), "\n")
	old := strings.Split(p.Old, "\n")
	at := locate(lines, old, p.Start-1)
	if at < 0 {
		return Edit{}, errEditStale
	}
	end := ""
	if strings.HasSuffix(lines[at], "\r") {
		end = "\r"
	}
	fresh := []string{}
	if p.New != "" {
		for _, line := range strings.Split(p.New, "\n") {
			fresh = append(fresh, line+end)
		}
	}
	next := append(append(append([]string{}, lines[:at]...), fresh...), lines[at+len(old):]...)
	after := []byte(strings.Join(next, "\n"))
	if e = a.backup(p.ID, data); e != nil {
		return Edit{}, e
	}
	if e = replaceFile(root, name, after, mode); e != nil {
		return Edit{}, e
	}
	p.before, p.after, p.Status = data, after, "applied"
	a.refreshLocked(p, after)
	return p.Edit, nil
}

// UndoEdit restores the file if nobody changed it after the edit.
func (a *App) UndoEdit(id int) (Edit, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.edit(id)
	if p == nil || p.Status != "applied" {
		return Edit{}, errEdit
	}
	root, name, e := openTarget(p.kind, p.at, p.Path)
	if e != nil {
		return Edit{}, e
	}
	defer root.Close()
	data, mode, e := readTarget(root, name)
	if e != nil {
		return Edit{}, e
	}
	if !bytes.Equal(data, p.after) {
		return Edit{}, errUndo
	}
	if e = replaceFile(root, name, p.before, mode); e != nil {
		return Edit{}, e
	}
	p.Status = "undone"
	a.refreshLocked(p, p.before)
	return p.Edit, nil
}

func (a *App) RejectEdit(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.edit(id)
	if p == nil || p.Status != "proposed" && p.Status != "undone" {
		return errEdit
	}
	p.Status = "rejected"
	return nil
}

// refreshLocked keeps the masked copy the agent reads in step with the disk.
func (a *App) refreshLocked(p *pendingEdit, data []byte) {
	masked := hideSecrets(p.Path, string(data))
	update := func(files []sourceFile) []sourceFile {
		out := append([]sourceFile{}, files...)
		for i := range out {
			if out[i].name == p.Path {
				out[i].text = masked
			}
		}
		return out
	}
	if r, ok := a.reports[p.review]; ok {
		r.source = update(r.source)
		a.reports[p.review] = r
	}
	if a.agent != nil && a.agent.review == p.review && !a.agent.busy {
		a.agent.files = update(a.agent.files)
	}
}

// backup keeps the original bytes in the private data folder. The last 40 stay.
func (a *App) backup(id int, data []byte) error {
	base, e := a.store.configDir()
	if e != nil {
		return errEditWrite
	}
	dir := filepath.Join(base, "backups")
	if os.MkdirAll(dir, 0700) != nil {
		return errEditWrite
	}
	name := fmt.Sprintf("%s-%06d.bak", time.Now().UTC().Format("20060102T150405.000000000"), id)
	if os.WriteFile(filepath.Join(dir, name), data, 0600) != nil {
		return errEditWrite
	}
	entries, e := os.ReadDir(dir)
	if e == nil {
		for i := 0; i < len(entries)-maxProposals; i++ {
			os.Remove(filepath.Join(dir, entries[i].Name()))
		}
	}
	return nil
}
