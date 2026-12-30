package main

import (
	"encoding/json"
	"errors"
)

// The provider key is kept only when the person asks, in the operating system's
// credential store. It is never written to ArrozTex's own files.

var errKeystore = errors.New("No se pudo usar el almacén de credenciales del sistema.")

// CanRememberKey reports whether this system offers a credential store.
func (a *App) CanRememberKey() bool { return keystoreAvailable }

func (a *App) SaveKey(p Provider) error {
	if p.Key == "" {
		return errKeystore
	}
	if _, e := endpoint(p); e != nil {
		return e
	}
	blob, e := json.Marshal(p)
	if e != nil || len(blob) > 2400 {
		return errKeystore
	}
	return keystoreSave(a.keyName(), blob)
}

// LoadKey returns the remembered connection, or an empty one.
func (a *App) LoadKey() Provider {
	var p Provider
	blob, e := keystoreLoad(a.keyName())
	if e != nil || json.Unmarshal(blob, &p) != nil {
		return Provider{}
	}
	if _, e = endpoint(p); e != nil {
		return Provider{}
	}
	return p
}

func (a *App) ForgetKey() error { return keystoreDelete(a.keyName()) }

func (a *App) keyName() string {
	if a.credential != "" {
		return a.credential // tests only
	}
	return "ArrozTex/provider"
}
