package main

import (
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"
)

type Workspace struct {
	ID      int
	Name    string
	Reviews int
}

var errName = errors.New("Usa un nombre único de 1 a 80 caracteres.")

func (a *App) Workspaces() ([]Workspace, error) {
	db, e := a.store.open()
	if e != nil {
		return nil, e
	}
	rows, e := db.Query("SELECT w.id,w.name,count(s.id) FROM workspaces w LEFT JOIN snapshots s ON s.workspace=w.id GROUP BY w.id ORDER BY w.name COLLATE NOCASE")
	if e != nil {
		return nil, errStorage
	}
	defer rows.Close()
	list := []Workspace{}
	for rows.Next() {
		var w Workspace
		if rows.Scan(&w.ID, &w.Name, &w.Reviews) != nil {
			return nil, errStorage
		}
		list = append(list, w)
	}
	if rows.Err() != nil {
		return nil, errStorage
	}
	return list, nil
}
func changed(res sql.Result, e error) error {
	if e == nil {
		if n, err := res.RowsAffected(); err == nil && n == 1 {
			return nil
		}
	}
	return errStorage
}
func (a *App) SaveWorkspace(id int, name string) (int, error) {
	name = strings.TrimSpace(name)
	if name == "" || name != clean(name) || utf8.RuneCountInString(name) > 80 {
		return 0, errName
	}
	db, e := a.store.open()
	if e != nil {
		return 0, e
	}
	var taken int
	if db.QueryRow("SELECT count(*) FROM workspaces WHERE name=? AND id<>?", name, id).Scan(&taken) != nil {
		return 0, errStorage
	}
	if taken > 0 {
		return 0, errName
	}
	if id != 0 {
		return id, changed(db.Exec("UPDATE workspaces SET name=? WHERE id=?", name, id))
	}
	result, e := db.Exec("INSERT INTO workspaces(name) VALUES(?)", name)
	if e != nil {
		return 0, errStorage
	}
	newID, e := result.LastInsertId()
	if e != nil {
		return 0, errStorage
	}
	return int(newID), nil
}
func (a *App) DeleteWorkspace(id int, name string) error {
	db, e := a.store.open()
	if e != nil {
		return e
	}
	e = changed(db.Exec("DELETE FROM workspaces WHERE id=? AND name=? COLLATE BINARY", id, name))
	if e == nil {
		a.unlinkSaved(id, 0)
		e = a.dropSessions(id)
	}
	return e
}
