package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// Persist only the fields required to rebuild a local review. Original names,
// HAR fields, arbitrary text and assistant output are deliberately excluded.
type storedFinding struct {
	ID          string
	Key         [32]byte
	Line, Count int
}
type coverage struct {
	Key [32]byte
	N   int
}
type storedReview struct {
	CopyPair                  string
	Redactions                int
	Demo, Archive, External   bool
	Files, Skipped, Truncated int
	Findings                  []storedFinding
	Coverage                  []coverage
}
type Annotation struct {
	Index          int
	Working        bool
	Priority, Note string
}
type Evidence struct {
	Stage   int
	Checked bool
	Note    string
}
type ReviewMeta struct {
	CopyNote    string
	Evidence    []Evidence
	Done        []int
	Annotations []Annotation
}
type snapshot struct {
	Version  int
	Current  storedReview
	Baseline *storedReview
	Meta     ReviewMeta
}
type Summary struct {
	Redactions                                                       int
	ID                                                               int
	Saved                                                            string
	External, Demo, Pair, Partial                                    bool
	Total, Working, Reviewed, High, New, Persistent, Absent, Unknown int
}
type Restored struct {
	Current  Project
	Baseline *Project
	Meta     ReviewMeta
}

func freeze(r Report) storedReview {
	s := storedReview{CopyPair: r.CopyPair, Redactions: r.Redactions, External: r.External, Demo: r.Demo, Archive: r.Archive, Files: r.Files, Skipped: r.Skipped, Truncated: r.Truncated}
	for _, f := range r.Findings {
		s.Findings = append(s.Findings, storedFinding{f.ID, f.key, f.Line, f.Count})
	}
	for k, v := range r.covered {
		s.Coverage = append(s.Coverage, coverage{k, v})
	}
	return s
}
func (s storedReview) restore(name, when string) (Report, error) {
	r := fresh(name)
	r.When = when
	if s.Redactions < 0 || s.Redactions > maxEdits || (s.Redactions > 0 && s.CopyPair == "") || len(s.CopyPair) > 64 {
		return r, errStorage
	}
	r.CopyPair, r.Redactions = s.CopyPair, s.Redactions
	r.External = s.External
	r.Archive, r.Demo = s.Archive, s.Demo
	r.Files, r.Skipped, r.Truncated = s.Files, s.Skipped, s.Truncated
	if len(s.Findings) > 500 || len(s.Coverage) > 8000 {
		return r, errStorage
	}
	for _, v := range s.Coverage {
		r.covered[v.Key] = v.N
	}
	for _, v := range s.Findings {
		var rule Rule
		for _, candidate := range catalog {
			if candidate.ID == v.ID {
				rule = candidate
				break
			}
		}
		if rule.ID == "" || r.covered[v.Key] < 1 || v.Count < 1 {
			return r, errStorage
		}
		r.Findings = append(r.Findings, Finding{rule.ID, rule.Level, rule.Area, rule.Title, rule.Why, rule.Fix, fmt.Sprintf("F-%x", v.Key[:5]), v.Line, v.Count, v.Key})
	}
	return r, nil
}
func (m ReviewMeta) valid(n int) bool {
	if len([]rune(m.CopyNote)) > 1000 {
		return false
	}
	stages := [stageCount]bool{}
	for _, v := range m.Evidence {
		if v.Stage < 0 || v.Stage >= stageCount || stages[v.Stage] || len([]rune(v.Note)) > 1000 {
			return false
		}
		stages[v.Stage] = true
	}
	seen := map[int]bool{}
	for _, i := range m.Done {
		if i < 0 || i >= n || seen[i] {
			return false
		}
		seen[i] = true
	}
	indices := map[int]bool{}
	for _, a := range m.Annotations {
		if a.Index < 0 || a.Index >= n || indices[a.Index] || a.Working && seen[a.Index] || len([]rune(a.Note)) > 1000 {
			return false
		}
		switch a.Priority {
		case "", "Alta", "Media", "Baja":
		default:
			return false
		}
		indices[a.Index] = true
	}
	return true
}
func (a *App) SaveReview(workspace, k, base int, meta ReviewMeta) error {
	r, e := a.get(k)
	if e != nil {
		return e
	}
	if meta.CopyNote != "" && r.Redactions == 0 || !meta.valid(len(r.Findings)) {
		return errStorage
	}
	s := snapshot{Version: 1, Current: freeze(r), Meta: meta}
	d, e := a.Compare(base, k)
	if e != nil {
		return e
	}
	if base != 0 {
		prev, err := a.get(base)
		if err != nil {
			return err
		}
		b := freeze(prev)
		s.Baseline = &b
	}
	summary := Summary{Redactions: r.Redactions, External: r.External, Demo: r.Demo, Total: len(r.Findings), Reviewed: len(meta.Done), Partial: d.Partial || r.Skipped+r.Truncated > 0, Pair: base != 0, New: d.New, Persistent: d.Persistent, Absent: d.Absent, Unknown: d.Unknown}
	priorities := map[int]string{}
	for _, a := range meta.Annotations {
		priorities[a.Index] = a.Priority
		if a.Working {
			summary.Working++
		}
	}
	for i, f := range r.Findings {
		priority := priorities[i]
		if priority == "" {
			priority = f.Level
		}
		if priority == "Alta" {
			summary.High++
		}
	}
	blob, e := json.Marshal(s)
	if e != nil {
		return errStorage
	}
	counts, e := json.Marshal(summary)
	if e != nil {
		return errStorage
	}
	db, e := a.store.open()
	if e != nil {
		return e
	}
	result, err := db.Exec("INSERT INTO snapshots(workspace,saved,snapshot,summary) VALUES(?,?,?,?)", workspace, time.Now().Format("2006-01-02 15:04:05"), blob, string(counts))
	if changed(result, err) != nil {
		return errStorage
	}
	id, err := result.LastInsertId()
	if err != nil {
		return errStorage
	}
	a.linkSaved(workspace, int(id), k, base)
	return nil
}
func (a *App) History(workspace int) ([]Summary, error) {
	db, e := a.store.open()
	if e != nil {
		return nil, e
	}
	rows, e := db.Query("SELECT id,saved,summary FROM snapshots WHERE workspace=? ORDER BY id DESC", workspace)
	if e != nil {
		return nil, errStorage
	}
	defer rows.Close()
	list := []Summary{}
	for rows.Next() {
		var id int
		var saved string
		var b []byte
		var v Summary
		if rows.Scan(&id, &saved, &b) != nil || json.Unmarshal(b, &v) != nil {
			return nil, errStorage
		}
		v.ID, v.Saved = id, saved
		list = append(list, v)
	}
	if rows.Err() != nil {
		return nil, errStorage
	}
	return list, nil
}
func (a *App) DeleteReview(workspace, id int) error {
	db, e := a.store.open()
	if e != nil {
		return e
	}
	e = changed(db.Exec("DELETE FROM snapshots WHERE workspace=? AND id=?", workspace, id))
	if e == nil {
		a.unlinkSaved(workspace, id)
	}
	return e
}
func (a *App) RestoreReview(workspace, id int) (Restored, error) {
	var out Restored
	db, e := a.store.open()
	if e != nil {
		return out, e
	}
	var b []byte
	var saved string
	var s snapshot
	if db.QueryRow("SELECT saved,snapshot FROM snapshots WHERE workspace=? AND id=?", workspace, id).Scan(&saved, &b) != nil || json.Unmarshal(b, &s) != nil || s.Version != 1 || !s.Meta.valid(len(s.Current.Findings)) {
		return out, errStorage
	}
	name := fmt.Sprintf("#%d · %s", id, saved)
	r, e := s.Current.restore(name, saved)
	if e != nil {
		return out, e
	}
	if s.Meta.CopyNote != "" && r.Redactions == 0 {
		return out, errStorage
	}
	if s.Baseline != nil {
		prev, err := s.Baseline.restore(name+" (A)", saved)
		if err != nil || !canCompare(prev, r, 1, 2) {
			return out, errStorage
		}
		p := a.keep(prev)
		out.Baseline = &p
	}
	out.Current = a.keep(r)
	baseline := 0
	if out.Baseline != nil {
		baseline = out.Baseline.Key
	}
	a.linkSaved(workspace, id, out.Current.Key, baseline)
	out.Meta = s.Meta
	return out, nil
}
