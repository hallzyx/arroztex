package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
)

var errPackStore = errors.New("No se pudo verificar o guardar el paquete local.")
var errPackState = errors.New("La vista previa o la configuración cambió. Vuelve a revisar el paquete.")
var errPackRevision = errors.New("Para actualizar el mismo paquete, aumenta la revisión.")

type PackState struct {
	Current, Previous *PackPreview
	Enabled           bool
	Token             string
}

type packRecord struct {
	PackState
	data, previous []byte
}

func (a *App) packDB(create bool) (*sql.DB, error) {
	dir, e := a.store.configDir()
	if e != nil {
		return nil, errPackStore
	}
	path := filepath.Join(dir, "display-packs.sqlite3")
	info, e := os.Lstat(path)
	if os.IsNotExist(e) {
		if !create {
			return nil, nil
		}
		if os.MkdirAll(dir, 0700) != nil {
			return nil, errPackStore
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if err != nil || f.Close() != nil {
			return nil, errPackStore
		}
	} else if e != nil || !info.Mode().IsRegular() {
		return nil, errPackStore
	}
	db, e := driver.Open(path, func(c *sqlite3.Conn) error {
		return c.Exec("PRAGMA trusted_schema=OFF; PRAGMA busy_timeout=3000; PRAGMA synchronous=FULL; PRAGMA secure_delete=ON;")
	})
	if e != nil {
		return nil, errPackStore
	}
	db.SetMaxOpenConns(1)
	// 0.8 and 0.9 left user_version unset. Preserve that layout for rollback.
	var version int
	if db.QueryRow("PRAGMA user_version").Scan(&version) != nil || version != 0 {
		db.Close()
		return nil, errPackStore
	}
	if create {
		_, e = db.Exec(`CREATE TABLE IF NOT EXISTS packs(
    id INTEGER PRIMARY KEY CHECK(id=1), token TEXT NOT NULL, enabled INTEGER NOT NULL CHECK(enabled IN (0,1)),
    data BLOB NOT NULL CHECK(length(data)<=65536), digest TEXT NOT NULL,
    previous BLOB CHECK(length(previous)<=65536), previous_digest TEXT NOT NULL)`)
		if e != nil {
			db.Close()
			return nil, errPackStore
		}
	}
	return db, nil
}

func loadPack(tx *sql.Tx) (packRecord, error) {
	var r packRecord
	var now, old string
	e := tx.QueryRow(`SELECT token,enabled,CASE WHEN length(data)<=65536 THEN data END,digest,
 CASE WHEN length(previous)<=65536 THEN previous END,previous_digest FROM packs WHERE id=1`).Scan(&r.Token, &r.Enabled, &r.data, &now, &r.previous, &old)
	if e == sql.ErrNoRows {
		return r, nil
	}
	if e != nil || len(r.Token) < 16 || len(r.Token) > 64 {
		return packRecord{}, errPackStore
	}
	active, e := inspectPackBytes(r.data)
	if e != nil || now != active.Digest {
		return packRecord{}, errPackStore
	}
	r.Current = &active
	if old != "" || len(r.previous) > 0 {
		prior, e := inspectPackBytes(r.previous)
		if e != nil || prior.Digest != old {
			return packRecord{}, errPackStore
		}
		r.Previous = &prior
	}
	return r, nil
}
func (a *App) DisplayPacks() (PackState, error) {
	a.packMu.Lock()
	defer a.packMu.Unlock()
	db, e := a.packDB(false)
	if e != nil || db == nil {
		return PackState{}, e
	}
	defer db.Close()
	tx, e := db.Begin()
	if e != nil {
		return PackState{}, errPackStore
	}
	defer tx.Rollback()
	r, e := loadPack(tx)
	return r.PackState, e
}

// Only activate the precise immutable bytes previewed by the user.
// A stale window cannot replace another window's choice.
func (a *App) ChangePack(action, token string, ticket int, digest string) (PackState, error) {
	a.packMu.Lock()
	defer a.packMu.Unlock()
	var draft *packDraft
	if action == "activate" {
		a.mu.Lock()
		if d := a.packDraft; d != nil && ticket == d.preview.Ticket && digest == d.preview.Digest {
			draft = d
			a.packDraft = nil
		}
		a.mu.Unlock()
		if draft == nil {
			return PackState{}, errPackState
		}
	}
	db, e := a.packDB(draft != nil)
	if e != nil || db == nil {
		return PackState{}, errPackStore
	}
	defer db.Close()
	tx, e := db.Begin()
	if e != nil {
		return PackState{}, errPackStore
	}
	defer tx.Rollback()
	r, e := loadPack(tx)
	if e != nil {
		return PackState{}, e
	}
	if r.Token != token || (r.Current == nil && draft == nil) {
		return PackState{}, errPackState
	}
	switch action {
	case "activate":
		next, e := inspectPackBytes(draft.data)
		if e != nil || next.Digest != digest {
			return PackState{}, errPackState
		}
		if r.Current != nil && next.Pack.ID == r.Current.Pack.ID && next.Pack.Revision <= r.Current.Pack.Revision {
			return PackState{}, errPackRevision
		}
		r.previous, r.Previous = r.data, r.Current
		r.data, r.Current, r.Enabled = draft.data, &next, true
	case "disable":
		r.Enabled = false
	case "enable":
		r.Enabled = true
	case "rollback":
		if r.Previous == nil {
			return PackState{}, errPackState
		}
		r.Current, r.data = r.Previous, r.previous
		r.Previous, r.previous = nil, nil
	case "remove":
		if _, e = tx.Exec("DELETE FROM packs WHERE id=1"); e != nil || tx.Commit() != nil {
			return PackState{}, errPackStore
		}
		return PackState{}, nil
	default:
		return PackState{}, errPackState
	}
	r.Token = rand.Text()
	old := ""
	if r.Previous != nil {
		old = r.Previous.Digest
	}
	_, e = tx.Exec("INSERT OR REPLACE INTO packs(id,token,enabled,data,digest,previous,previous_digest) VALUES(1,?,?,?,?,?,?)", r.Token, r.Enabled, r.data, r.Current.Digest, r.previous, old)
	if e != nil || tx.Commit() != nil {
		return PackState{}, errPackStore
	}
	return r.PackState, nil
}
