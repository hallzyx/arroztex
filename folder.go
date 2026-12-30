package main

import (
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ImportFolder exposes only a native picker to the webview, never an arbitrary path.
func (a *App) ImportFolder(lang string) (Project, error) {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: tr(lang, "Elige la carpeta del proyecto", "Choose the project folder"),
	})
	if err != nil {
		return Project{}, errors.New(tr(lang, "No se pudo abrir el selector de carpetas.", "Could not open the folder picker."))
	}
	if dir == "" {
		return Project{}, nil
	}
	done := a.track("folder")
	a.progress("inspect", 0)
	r, err := inspectFolder(dir, lang)
	if err != nil {
		done(outcome{err: err})
		return Project{}, err
	}
	if abs, err := filepath.Abs(dir); err == nil {
		r.origin = origin{"folder", abs}
	}
	kept := a.keep(r)
	done(reviewed(kept, nil))
	return kept, nil
}

type folderReader struct {
	report                 Report
	entriesLeft, bytesLeft int
	limitError             error
}

func inspectFolder(dir, lang string) (Report, error) {
	failed := errors.New(tr(lang, "Elige una carpeta local legible sin enlaces simbólicos en su raíz.", "Choose a readable local folder whose root is not a symbolic link."))
	dir = filepath.Clean(dir)
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return Report{}, failed
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Report{}, failed
	}
	defer root.Close()
	reader := folderReader{
		report:      fresh(clean(filepath.Base(dir))),
		entriesLeft: 8000, bytesLeft: maxAll,
		limitError: errors.New(tr(lang, "La carpeta supera las 8.000 entradas. Elige una subcarpeta.", "The folder exceeds 8,000 entries. Choose a subfolder.")),
	}
	reader.report.Archive = true
	if err = reader.walk(root, info, "", 0); err != nil {
		return Report{}, err
	}
	if reader.report.Files == 0 {
		return Report{}, errors.New(tr(lang, "No se encontró texto UTF-8 legible dentro de los límites. Prueba con otra carpeta.", "No readable UTF-8 text within the limits. Try another folder."))
	}
	return reader.report, nil
}

// Open each child relative to the already pinned parent. Bound the directory
// listing itself before sorting so a huge directory cannot exhaust memory.
func (r *folderReader) walk(root *os.Root, expected os.FileInfo, prefix string, depth int) error {
	handle, err := root.Open(".")
	if err != nil {
		r.report.Skipped++
		return nil
	}
	actual, err := handle.Stat()
	if err != nil || !os.SameFile(expected, actual) {
		handle.Close()
		r.report.Skipped++
		return nil
	}
	entries, err := handle.ReadDir(r.entriesLeft + 1)
	handle.Close()
	if len(entries) > r.entriesLeft {
		return r.limitError
	}
	r.entriesLeft -= len(entries)
	if err != nil && err != io.EOF {
		r.report.Skipped++
		return nil
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		name := entry.Name()
		switch strings.ToLower(name) {
		case ".git", ".svn", ".hg", "node_modules", ".venv", "__pycache__":
			r.report.Skipped++
			continue
		}
		info, err := root.Lstat(name)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			r.report.Skipped++
			continue
		}
		relative := path.Join(prefix, name)
		if info.IsDir() {
			if depth >= 32 {
				r.report.Skipped++
				continue
			}
			child, err := root.OpenRoot(name)
			if err != nil {
				r.report.Skipped++
				continue
			}
			err = r.walk(child, info, relative, depth+1)
			child.Close()
			if err != nil {
				return err
			}
			continue
		}
		if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxOne || info.Size() > int64(r.bytesLeft) || strings.EqualFold(filepath.Ext(name), ".zip") {
			r.report.Skipped++
			continue
		}
		f, err := root.Open(name)
		if err != nil {
			r.report.Skipped++
			continue
		}
		opened, err := f.Stat()
		if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) || opened.Size() != info.Size() {
			f.Close()
			r.report.Skipped++
			continue
		}
		// Charge even binary and unreadable inputs to the aggregate budget.
		r.bytesLeft -= int(info.Size())
		data := make([]byte, int(info.Size()))
		_, err = io.ReadFull(f, data)
		after, statErr := f.Stat()
		f.Close()
		if err != nil || statErr != nil || after.Size() != opened.Size() || !after.ModTime().Equal(opened.ModTime()) {
			r.report.Skipped++
			continue
		}
		r.report.scan(relative, data)
	}
	return nil
}
