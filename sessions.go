package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
)

// Sessions live in their own database. projects.sqlite3 keeps user_version 1,
// so earlier releases can still open saved projects after a rollback.

const (
	maxTasks    = 20
	maxSessions = 100
	maxResults  = 5
	maxRefs     = 20
)

// Result is one agent answer kept with its session. The person decides whether
// it is confirmed; nothing is marked verified automatically.
type Result struct {
	Task, Answer, Status, When string
	Refs                       []string
}

var resultStatus = map[string]bool{"pending": true, "confirmed": true, "discarded": true}

const (
	answerChars = 3000
)

type Task struct{ Title, Status, Source string }

type Session struct {
	ID, Workspace               int
	Title, Goal, Scope, Updated string
	// Mode sets how much the agent may do: "manual", "assist" or "auto".
	Mode string
	// CanEdit lets the agent propose file changes; each one still needs approval.
	CanEdit bool
	Tasks   []Task
	Results []Result
}

var (
	errSessions = errors.New("No se pudieron guardar las sesiones locales.")
	errSession  = errors.New("Revisa la sesión: título obligatorio, textos cortos y hasta 20 tareas.")
	errProposal = errors.New("El modelo no devolvió una lista de tareas utilizable. Vuelve a intentarlo.")
)

var taskStatus = map[string]bool{"todo": true, "doing": true, "review": true, "done": true}

// text trims a user field and keeps line breaks while dropping other controls.
func text(s string, limit int) (string, bool) {
	lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(s), "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.Map(func(c rune) rune {
			if unicode.IsControl(c) || unicode.Is(unicode.Cf, c) {
				return -1
			}
			return c
		}, lines[i])
	}
	s = strings.Join(lines, "\n")
	return s, utf8.RuneCountInString(s) <= limit
}

func (s Session) normalize() (Session, error) {
	var a, b, c bool
	s.Title, a = text(s.Title, 80)
	s.Goal, b = text(s.Goal, 600)
	s.Scope, c = text(s.Scope, 600)
	if !a || !b || !c || s.Title == "" || strings.Contains(s.Title, "\n") || len(s.Tasks) > maxTasks || s.Workspace <= 0 || s.ID < 0 {
		return s, errSession
	}
	if s.Mode == "" {
		s.Mode = "assist"
	}
	if s.Mode != "manual" && s.Mode != "assist" && s.Mode != "auto" {
		return s, errSession
	}
	tasks := make([]Task, 0, len(s.Tasks))
	for _, t := range s.Tasks {
		title, ok := text(t.Title, 160)
		if !ok || title == "" || !taskStatus[t.Status] || t.Source != "user" && t.Source != "agent" {
			return s, errSession
		}
		tasks = append(tasks, Task{title, t.Status, t.Source})
	}
	s.Tasks = tasks
	if len(s.Results) > maxResults {
		return s, errSession
	}
	results := make([]Result, 0, len(s.Results))
	for _, r := range s.Results {
		if runes := []rune(r.Answer); len(runes) > answerChars {
			r.Answer = string(runes[:answerChars-1]) + "…"
		}
		answer, ok := text(r.Answer, answerChars)
		task, tok := text(strings.ReplaceAll(r.Task, "\n", " "), 160)
		when, wok := text(r.When, 20)
		if !ok || !tok || !wok || answer == "" || !resultStatus[r.Status] || len(r.Refs) > maxRefs {
			return s, errSession
		}
		refs := []string{}
		for _, ref := range r.Refs {
			ref, ok := text(strings.ReplaceAll(ref, "\n", " "), 200)
			if !ok {
				return s, errSession
			}
			refs = append(refs, ref)
		}
		results = append(results, Result{task, answer, r.Status, when, refs})
	}
	s.Results = results
	return s, nil
}

// sourcesTable was added in 1.3. Earlier releases ignore it, so the version
// stays at 1 and a rollback still opens the sessions.
const sourcesTable = `CREATE TABLE IF NOT EXISTS sources(
 workspace INTEGER PRIMARY KEY,
 kind TEXT NOT NULL,
 location TEXT NOT NULL CHECK(length(location)<=4096));`

func (a *App) sessionDB() (*sql.DB, error) {
	dir, e := a.store.configDir()
	if e != nil || os.MkdirAll(dir, 0700) != nil {
		return nil, errSessions
	}
	path := filepath.Join(dir, "sessions.sqlite3")
	if info, e := os.Lstat(path); e == nil && !info.Mode().IsRegular() {
		return nil, errSessions
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil || f.Close() != nil {
		return nil, errSessions
	}
	db, e := driver.Open(path, func(c *sqlite3.Conn) error {
		return c.Exec("PRAGMA trusted_schema=OFF; PRAGMA busy_timeout=3000; PRAGMA synchronous=FULL; PRAGMA secure_delete=ON;")
	})
	if e != nil {
		return nil, errSessions
	}
	db.SetMaxOpenConns(1)
	var version int
	if db.QueryRow("PRAGMA user_version").Scan(&version) == nil {
		switch version {
		case 0:
			_, e = db.Exec(`BEGIN;
CREATE TABLE IF NOT EXISTS sessions(
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 workspace INTEGER NOT NULL,
 updated TEXT NOT NULL,
 data BLOB NOT NULL CHECK(length(data)<=65536));
PRAGMA user_version=1;
COMMIT;` + sourcesTable)
			if e == nil {
				return db, nil
			}
		case 1:
			if _, e = db.Exec(sourcesTable); e == nil {
				return db, nil
			}
		}
	}
	db.Close()
	return nil, errSessions
}

func (a *App) Sessions(workspace int) ([]Session, error) {
	db, e := a.sessionDB()
	if e != nil {
		return nil, e
	}
	defer db.Close()
	rows, e := db.Query("SELECT id,updated,data FROM sessions WHERE workspace=? ORDER BY updated DESC,id DESC", workspace)
	if e != nil {
		return nil, errSessions
	}
	defer rows.Close()
	list := []Session{}
	for rows.Next() {
		var id int
		var updated string
		var blob []byte
		var s Session
		if rows.Scan(&id, &updated, &blob) != nil || json.Unmarshal(blob, &s) != nil {
			return nil, errSessions
		}
		s.ID, s.Workspace, s.Updated = id, workspace, updated
		if s, e = s.normalize(); e != nil {
			return nil, errSessions
		}
		list = append(list, s)
	}
	if rows.Err() != nil {
		return nil, errSessions
	}
	return list, nil
}

func (a *App) SaveSession(s Session) (Session, error) {
	s, e := s.normalize()
	if e != nil {
		return Session{}, e
	}
	spaces, e := a.Workspaces()
	if e != nil {
		return Session{}, e
	}
	found := false
	for _, w := range spaces {
		found = found || w.ID == s.Workspace
	}
	if !found {
		return Session{}, errSessions
	}
	db, e := a.sessionDB()
	if e != nil {
		return Session{}, e
	}
	defer db.Close()
	s.Updated = time.Now().Format("2006-01-02 15:04:05")
	blob, e := json.Marshal(s)
	if e != nil {
		return Session{}, errSessions
	}
	if len(blob) > 65536 {
		return Session{}, errors.New("La sesión está llena. Quita algún resultado antes de guardar más.")
	}
	if s.ID != 0 {
		if changed(db.Exec("UPDATE sessions SET updated=?,data=? WHERE id=? AND workspace=?", s.Updated, blob, s.ID, s.Workspace)) != nil {
			return Session{}, errSessions
		}
		return s, nil
	}
	var n int
	if db.QueryRow("SELECT count(*) FROM sessions WHERE workspace=?", s.Workspace).Scan(&n) != nil || n >= maxSessions {
		return Session{}, errSessions
	}
	result, e := db.Exec("INSERT INTO sessions(workspace,updated,data) VALUES(?,?,?)", s.Workspace, s.Updated, blob)
	if e != nil {
		return Session{}, errSessions
	}
	id, e := result.LastInsertId()
	if e != nil {
		return Session{}, errSessions
	}
	s.ID = int(id)
	return s, nil
}

func (a *App) DeleteSession(workspace, id int) error {
	db, e := a.sessionDB()
	if e != nil {
		return e
	}
	defer db.Close()
	if changed(db.Exec("DELETE FROM sessions WHERE workspace=? AND id=?", workspace, id)) != nil {
		return errSessions
	}
	return nil
}

// dropSessions removes the sessions of a deleted project, if any were saved.
func (a *App) dropSessions(workspace int) error {
	dir, e := a.store.configDir()
	if e != nil {
		return errSessions
	}
	if _, e = os.Lstat(filepath.Join(dir, "sessions.sqlite3")); os.IsNotExist(e) {
		return nil
	}
	db, e := a.sessionDB()
	if e != nil {
		return e
	}
	defer db.Close()
	if _, e = db.Exec("DELETE FROM sources WHERE workspace=?", workspace); e != nil {
		return errSessions
	}
	if _, e = db.Exec("DELETE FROM sessions WHERE workspace=?", workspace); e != nil {
		return errSessions
	}
	return nil
}

// PreviewTasks builds the exact message sent to the model. It carries what the
// user typed in the session plus rule labels and counts of the open review.
// File contents, names and paths never enter it.
func (a *App) PreviewTasks(s Session, review int, lang string) (string, error) {
	s, e := s.normalize()
	if e != nil {
		return "", e
	}
	if s.Goal == "" {
		return "", errors.New("Escribe el objetivo de la sesión antes de pedir un plan.")
	}
	var b strings.Builder
	b.WriteString(tr(lang,
		"Eres un analista de seguridad defensiva. Propón un plan de revisión de 4 a 8 tareas concretas y verificables, ordenadas, para una persona. Escribe solo en español. No incluyas comandos ni acciones contra sistemas de terceros. Cada tarea tiene menos de 140 caracteres y empieza con un verbo. No des nada por comprobado. Responde únicamente con un arreglo JSON de cadenas, sin texto adicional.",
		"You are a defensive security analyst. Propose a review plan of 4 to 8 concrete, verifiable, ordered tasks for a person. Write in English only. No commands and no actions against third-party systems. Each task is under 140 characters and starts with a verb. Never claim anything is verified. Reply only with a JSON array of strings and no other text."))
	fmt.Fprintf(&b, "\n%s: %s\n%s: %s\n", tr(lang, "Objetivo", "Goal"), s.Goal, tr(lang, "Alcance", "Scope"), s.Scope)
	if review != 0 {
		r, e := a.get(review)
		if e != nil {
			return "", e
		}
		facts := aggregate(r, Changes{})
		fmt.Fprintf(&b, tr(lang, "Revisión abierta: %d archivos de texto, %d señales, %d omitidos.\n", "Open review: %d text files, %d signals, %d skipped.\n"), facts.Files, facts.Total, facts.Skipped)
		for _, rule := range catalog {
			if n := facts.Counts[rule.ID]; n > 0 {
				fmt.Fprintf(&b, "%s · %s × %d\n", rule.ID, tr(lang, rule.Title, english[rule.ID].Title), n)
			}
		}
	}
	return strings.TrimSpace(b.String()), nil
}

// parseTasks accepts a JSON array of strings, optionally inside a code fence.
// Model output is untrusted: every title is cleaned and bounded.
func parseTasks(answer string) ([]string, error) {
	from, to := strings.Index(answer, "["), strings.LastIndex(answer, "]")
	if from < 0 || to <= from {
		return nil, errProposal
	}
	var raw []string
	if json.Unmarshal([]byte(answer[from:to+1]), &raw) != nil {
		return nil, errProposal
	}
	out := []string{}
	for _, item := range raw {
		title, _ := text(strings.ReplaceAll(item, "\n", " "), len(item))
		if runes := []rune(title); len(runes) > 160 {
			title = string(runes[:159]) + "…"
		}
		if title != "" && len(out) < 8 {
			out = append(out, title)
		}
	}
	if len(out) == 0 {
		return nil, errProposal
	}
	return out, nil
}

// ProposeTasks sends the previewed message once. The result is a proposal: it
// is not stored until the user saves the session.
func (a *App) ProposeTasks(s Session, review int, p Provider, preview, lang string) ([]string, error) {
	current, e := a.PreviewTasks(s, review, lang)
	if e != nil || current != preview {
		return nil, errStalePlan
	}
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	a.mu.Lock()
	if a.stopProposal != nil {
		a.mu.Unlock()
		return nil, errBusy
	}
	a.stopProposal = cancel
	a.mu.Unlock()
	done := a.track("plan")
	answer, e := consult(ctx, p, current, a.transport)
	var tasks []string
	if e == nil {
		tasks, e = parseTasks(answer)
	}
	a.mu.Lock()
	a.stopProposal = nil
	a.mu.Unlock()
	canceled := ctx.Err() != nil
	if canceled {
		tasks, e = nil, errCanceled
	}
	done(outcome{review: review, count: len(tasks), err: e, canceled: canceled})
	return tasks, e
}

func (a *App) CancelTasks() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopProposal == nil {
		return false
	}
	a.stopProposal()
	return true
}
