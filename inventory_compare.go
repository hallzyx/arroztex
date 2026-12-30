package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var errInventoryPair = errors.New("Abre dos inventarios locales o las dos demos y vuelve a comparar.")

type InventoryChange struct {
	A, B   []int
	Status string
}
type InventoryDiff struct {
	Added, Removed, Changed, Same, Uncertain int
	Rows                                     []InventoryChange
	Preview                                  string
}

// Match declared identity exactly. Document-local IDs and bom-ref have no
// meaning across documents. Multiple candidates form one uncertain group.
func inventoryDiff(a, b *Inventory, lang string) InventoryDiff {
	type identity struct{ kind, group, name string }
	index := map[identity]int{}
	var d InventoryDiff
	for i, inv := range []*Inventory{a, b} {
		for _, n := range inv.Nodes {
			key := identity{n.Type, n.Group, n.Name}
			row, found := index[key]
			if !found {
				row = len(d.Rows)
				index[key] = row
				d.Rows = append(d.Rows, InventoryChange{})
			}
			r := &d.Rows[row]
			if i == 0 {
				r.A = append(r.A, n.ID)
			} else {
				r.B = append(r.B, n.ID)
			}
		}
	}
	for i := range d.Rows {
		r := &d.Rows[i]
		switch {
		case len(r.A) > 1 || len(r.B) > 1:
			r.Status = "uncertain"
		case len(r.A) == 0:
			r.Status = "added"
			d.Added++
		case len(r.B) == 0:
			r.Status = "removed"
			d.Removed++
		default:
			old, now := a.Nodes[r.A[0]-1].Version, b.Nodes[r.B[0]-1].Version
			switch {
			case old == "" || now == "":
				r.Status = "uncertain"
			case old != now:
				r.Status = "changed"
				d.Changed++
			default:
				r.Status = "same"
				d.Same++
			}
		}
		if r.Status == "uncertain" {
			d.Uncertain++
		}
	}
	d.Preview = d.summary(a, b, lang)
	return d
}
func (d InventoryDiff) summary(a, b *Inventory, lang string) string {
	var out strings.Builder
	fmt.Fprintln(&out, tr(lang, "ArrozTex · Inventarios A → B", "ArrozTex · Inventories A → B"))
	if a.Demo {
		fmt.Fprintln(&out, "DEMO")
	}
	for i, inv := range []*Inventory{a, b} {
		s := inv.Stats
		fmt.Fprintf(&out, tr(lang,
			"\n%c · Componentes %d · Relaciones %d · Grupos %d · Grupos cíclicos %d · Aislados %d · Autorreferencias %d\n",
			"\n%c · Components %d · Edges %d · Groups %d · Cyclic groups %d · Isolated %d · Self-links %d\n"),
			'A'+i, len(inv.Nodes), s.Edges, s.Clusters, s.Cycles, s.Isolated, s.SelfLinks)
		fmt.Fprintf(&out, tr(lang,
			"Relaciones omitidas · Sin resolver %d · Ambiguas %d · Repetidas %d\nServicios omitidos %d · provides omitidos %d · Registros con origen sin resolver %d\nReferencias ausentes %d · Componentes con referencia duplicada %d\n",
			"Omitted edges · Unresolved %d · Ambiguous %d · Repeated %d\nOmitted services %d · Omitted provides %d · Records with unresolved sources %d\nMissing refs %d · Components with duplicate refs %d\n"),
			s.Unresolved, s.Ambiguous, s.Repeated, inv.Services, inv.Provides, s.UnknownSources, s.MissingRefs, s.DuplicateRefs)
	}
	fmt.Fprintf(&out, tr(lang,
		"\nIdentidades · Altas %d · Bajas %d · Otra versión %d · Misma versión %d · Por revisar %d\n",
		"\nIdentities · Added %d · Removed %d · Different version %d · Same version %d · Uncertain %d\n"),
		d.Added, d.Removed, d.Changed, d.Same, d.Uncertain)
	fmt.Fprintln(&out, tr(lang, "Solo se comparan tipo, grupo y nombre exactos. Se omiten nombres, rutas, versiones, enlaces y referencias. La cobertura depende de los datos declarados.", "Only exact type, group and name are matched. Names, paths, versions, URLs and references are excluded. Coverage depends on the declared data."))
	return out.String()
}

func (a *App) CompareInventories(first, second int, lang string) (InventoryDiff, error) {
	a.mu.Lock()
	left, right := a.inventories[0], a.inventories[1]
	a.mu.Unlock()
	if left == nil || right == nil || left.Key != first || right.Key != second || left.Demo != right.Demo {
		return InventoryDiff{}, errInventoryPair
	}
	return inventoryDiff(left, right, lang), nil
}
func (a *App) ExportInventory(first, second int, lang, preview string) (bool, error) {
	return a.exportInventory(first, second, lang, preview, func() (string, error) {
		return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
			Title:           tr(lang, "Guardar recuentos", "Save counts"),
			DefaultFilename: "ArrozTex-inventory.txt", Filters: []runtime.FileFilter{{DisplayName: "TXT", Pattern: "*.txt"}},
		})
	})
}
func (a *App) exportInventory(first, second int, lang, preview string, choose func() (string, error)) (bool, error) {
	current, e := a.CompareInventories(first, second, lang)
	if e != nil || current.Preview != preview {
		return false, errInventoryPair
	}
	path, e := choose()
	if e != nil {
		return false, errCopyPath
	}
	if path == "" {
		return false, nil
	}
	if filepath.Ext(path) == "" {
		path += ".txt"
	}
	if !strings.EqualFold(filepath.Ext(path), ".txt") {
		return false, errCopyPath
	}
	current, e = a.CompareInventories(first, second, lang)
	if e != nil || current.Preview != preview {
		return false, errInventoryPair
	}
	expected := []byte(current.Preview)
	info, e := createCopy(path, expected)
	if e != nil {
		return false, e
	}
	actual, check, e := readCopySource(path)
	if e != nil || !os.SameFile(info, check) || !bytes.Equal(expected, actual) {
		return false, errUnverified
	}
	return true, nil
}
