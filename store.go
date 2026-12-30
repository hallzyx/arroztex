package main

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
)

var errStorage = errors.New("No se pudo acceder a los proyectos locales.")

type storage struct {
	mu  sync.Mutex
	db  *sql.DB
	dir string
}

func (s *storage) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		s.db.Close()
		s.db = nil
	}
}

// Initialize only on a user request for local projects.
func (s *storage) open() (*sql.DB, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.db, nil
	}
	dir, e := s.configDir()
	if e != nil {
		return nil, e
	}
	if os.MkdirAll(dir, 0700) != nil {
		return nil, errStorage
	}
	file := filepath.Join(dir, "projects.sqlite3")
	if st, e := os.Lstat(file); e == nil && !st.Mode().IsRegular() {
		return nil, errStorage
	}
	f, e := os.OpenFile(file, os.O_RDWR|os.O_CREATE, 0600)
	if e != nil || f.Close() != nil {
		return nil, errStorage
	}
	db, e := driver.Open(file, func(conn *sqlite3.Conn) error {
		return conn.Exec("PRAGMA busy_timeout=4000; PRAGMA foreign_keys=ON; PRAGMA trusted_schema=OFF; PRAGMA secure_delete=ON;")
	})
	if e != nil {
		return nil, errStorage
	}
	db.SetMaxOpenConns(1)
	if migrate(db) != nil {
		db.Close()
		return nil, errStorage
	}
	s.db = db
	return db, nil
}
func migrate(db *sql.DB) error {
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var version int
	if e = tx.QueryRow("PRAGMA user_version").Scan(&version); e != nil {
		return e
	}
	switch version {
	case 0:
		_, e = tx.Exec(`CREATE TABLE workspaces(
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 name TEXT NOT NULL UNIQUE COLLATE NOCASE CHECK(length(name) BETWEEN 1 AND 80)
 );
 CREATE TABLE snapshots(
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 workspace INTEGER NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
 saved TEXT NOT NULL,
 snapshot BLOB NOT NULL CHECK(length(snapshot)<=12582912),
 summary TEXT NOT NULL
 );
 CREATE INDEX history ON snapshots(workspace,id);
 PRAGMA user_version=1;`)
		if e != nil {
			return e
		}
	case 1:
	default:
		return errStorage
	}
	return tx.Commit()
}

func (s *storage) configDir() (string, error) {
	dir := s.dir
	if dir == "" {
		root, err := os.UserConfigDir()
		if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
			root = os.Getenv("LOCALAPPDATA")
			err = nil
		}
		if err != nil || !filepath.IsAbs(root) {
			return "", errStorage
		}
		dir = filepath.Join(root, "ArrozTex")
	}
	return dir, nil
}
