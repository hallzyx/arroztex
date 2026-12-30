package main

import (
	"database/sql"
	"errors"
	"path/filepath"
)

// A project remembers where its code was loaded from, so it can be read again.
// Only the location is stored, on this device: never contents. The webview
// cannot choose it; it comes from a native picker or a validated public URL.

type origin struct{ kind, at string }

type SourceInfo struct{ Kind, Name string }

var errSource = errors.New("No se pudo recordar el origen del código en este proyecto.")

func (o origin) info() SourceInfo {
	switch o.kind {
	case "folder", "file":
		return SourceInfo{o.kind, clean(filepath.Base(o.at))}
	case "github":
		if m := githubURL.FindStringSubmatch(o.at); m != nil {
			return SourceInfo{o.kind, clean(m[1] + "/" + m[2])}
		}
	case "demo":
		return SourceInfo{o.kind, "Atlas"}
	}
	return SourceInfo{}
}

func (a *App) setOrigin(key int, kind, at string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if r, ok := a.reports[key]; ok {
		r.origin = origin{kind, at}
		a.reports[key] = r
	}
}

// RememberSource links the open review's origin to a saved project.
func (a *App) RememberSource(review, workspace int) (SourceInfo, error) {
	r, e := a.get(review)
	if e != nil {
		return SourceInfo{}, e
	}
	info := r.origin.info()
	if info.Kind == "" {
		return SourceInfo{}, nil
	}
	spaces, e := a.Workspaces()
	if e != nil {
		return SourceInfo{}, e
	}
	found := false
	for _, w := range spaces {
		found = found || w.ID == workspace
	}
	if !found {
		return SourceInfo{}, errSource
	}
	db, e := a.sessionDB()
	if e != nil {
		return SourceInfo{}, e
	}
	defer db.Close()
	if _, e = db.Exec("INSERT OR REPLACE INTO sources(workspace,kind,location) VALUES(?,?,?)", workspace, r.origin.kind, r.origin.at); e != nil {
		return SourceInfo{}, errSource
	}
	return info, nil
}

func (a *App) storedOrigin(workspace int) (origin, error) {
	db, e := a.sessionDB()
	if e != nil {
		return origin{}, e
	}
	defer db.Close()
	var o origin
	e = db.QueryRow("SELECT kind,location FROM sources WHERE workspace=?", workspace).Scan(&o.kind, &o.at)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return origin{}, errSource
	}
	return o, nil
}

// ProjectSource names the remembered origin, without revealing the full path.
func (a *App) ProjectSource(workspace int) (SourceInfo, error) {
	o, e := a.storedOrigin(workspace)
	return o.info(), e
}

func (a *App) ForgetSource(workspace int) error {
	db, e := a.sessionDB()
	if e != nil {
		return e
	}
	defer db.Close()
	if _, e = db.Exec("DELETE FROM sources WHERE workspace=?", workspace); e != nil {
		return errSource
	}
	return nil
}

// ReloadSource reads the remembered origin again with the usual limits.
func (a *App) ReloadSource(workspace int, lang string) (Project, error) {
	o, e := a.storedOrigin(workspace)
	if e != nil {
		return Project{}, e
	}
	var r Report
	switch o.kind {
	case "demo":
		p := a.Demo()
		return p, nil
	case "github":
		return a.ImportGitHub(o.at, lang)
	case "folder", "file":
		done := a.track(o.kind)
		a.progress("inspect", 0)
		if o.kind == "folder" {
			r, e = inspectFolder(o.at, lang)
		} else {
			r, e = inspect(o.at)
		}
		if e != nil {
			done(outcome{err: e})
			return Project{}, e
		}
		r.origin = o
		p := a.keep(r)
		done(reviewed(p, nil))
		return p, nil
	}
	return Project{}, errors.New("Este proyecto todavía no recuerda ningún código.")
}
