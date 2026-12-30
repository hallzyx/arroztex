package main

import (
	"errors"
	"fmt"
)

type Change struct {
	Status   string
	Index    int
	Previous bool
}
type Changes struct {
	New, Persistent, Absent, Unknown int
	Rows                             []Change
	Partial                          bool
}

func (d Changes) summary(lang string) string {
	if d.Rows == nil {
		return ""
	}
	s := fmt.Sprintf(tr(lang, "Nuevas %d · Persistentes %d · Ya no detectadas %d · Sin verificar %d", "New %d · Persistent %d · No longer detected %d · Unverified %d"), d.New, d.Persistent, d.Absent, d.Unknown)
	if d.Partial {
		s += tr(lang, " · Cobertura parcial", " · Partial coverage")
	}
	return s + tr(lang, ". La ausencia de una señal no prueba la corrección.", ". A missing signal does not prove a fix.")
}

type match struct {
	Path [32]byte
	ID   string
	HAR  bool
}

func identity(f Finding) match {
	if f.Area == "Externo" {
		return match{Path: f.key, ID: "external"}
	}
	return match{f.key, f.ID, f.Line < 0}
}
func compare(old, now Report) Changes {
	d := Changes{Rows: []Change{}, Partial: old.Skipped+now.Skipped+old.Truncated+now.Truncated > 0}
	before := map[match]bool{}
	after := map[match]bool{}
	for _, f := range old.Findings {
		before[identity(f)] = true
	}
	for _, f := range now.Findings {
		after[identity(f)] = true
	}
	for i, f := range now.Findings {
		status := "unknown"
		switch {
		case now.covered[f.key] != 1 || old.covered[f.key] > 1:
			d.Unknown++
		case before[identity(f)]:
			d.Persistent++
			status = "persistent"
		case old.Truncated != 0 || old.covered[f.key] == 0 && old.Skipped != 0:
			d.Unknown++
		default:
			d.New++
			status = "new"
		}
		d.Rows = append(d.Rows, Change{status, i, false})
	}
	for i, f := range old.Findings {
		if after[identity(f)] {
			continue
		}
		status := "unknown"
		if now.Truncated == 0 && old.covered[f.key] == 1 && now.covered[f.key] == 1 {
			d.Absent++
			status = "absent"
		} else {
			d.Unknown++
		}
		d.Rows = append(d.Rows, Change{status, i, true})
	}
	return d
}
func (a *App) Compare(base, k int) (Changes, error) {
	if base == 0 {
		return Changes{}, nil
	}
	old, e := a.get(base)
	if e != nil {
		return Changes{}, e
	}
	now, e := a.get(k)
	if e != nil {
		return Changes{}, e
	}
	if !canCompare(old, now, base, k) {
		return Changes{}, errors.New("Revisiones incompatibles.")
	}
	return compare(old, now), nil
}
func (a *App) RecheckDemo() Project { return a.keep(sampleVersion(true)) }

func canCompare(old, now Report, base, k int) bool {
	return !(base >= k || old.CopyPair != now.CopyPair || (now.CopyPair != "" && (old.Redactions != 0 || now.Redactions == 0)) || old.External != now.External || old.Archive != now.Archive || old.Demo != now.Demo)
}
