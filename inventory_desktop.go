package main

import (
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const demoInventoryA = `{"bomFormat":"CycloneDX","specVersion":"1.6",
"metadata":{"component":{"name":"Atlas","type":"application","version":"1.0","bom-ref":"app"}},
"components":[{"name":"Canvas","type":"library","version":"2.1","bom-ref":"canvas"},
{"name":"Prism","type":"library","version":"1.4","bom-ref":"prism"},
{"name":"Slate","type":"library","version":"1.2","bom-ref":"slate"},
{"name":"Archive","type":"library","version":"1.0","bom-ref":"archive"}],
"dependencies":[{"ref":"app","dependsOn":["canvas","prism","other"]},{"ref":"canvas","dependsOn":["slate"]},{"ref":"slate","dependsOn":["canvas"]}]}`
const demoInventoryB = `{"bomFormat":"CycloneDX","specVersion":"1.6",
"metadata":{"component":{"name":"Atlas","type":"application","version":"1.1","bom-ref":"app"}},
"components":[{"name":"Canvas","type":"library","version":"2.2","bom-ref":"canvas"},
{"name":"Prism","type":"library","version":"1.4","bom-ref":"prism"},
{"name":"Slate","type":"library","version":"1.2","bom-ref":"slate"},
{"name":"Lens","type":"library","version":"2.0","bom-ref":"lens"}],
"dependencies":[{"ref":"app","dependsOn":["canvas","prism","lens"]},{"ref":"canvas","dependsOn":["slate"]}]}`

func (a *App) ImportInventory(slot int, demo bool, lang string) (Inventory, error) {
	if slot < 0 || slot > 1 {
		return Inventory{}, errInventory
	}
	if demo {
		return a.keepInventory(slot, []byte([2]string{demoInventoryA, demoInventoryB}[slot]), true)
	}
	p, e := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   tr(lang, "Abrir inventario local", "Open local inventory"),
		Filters: []runtime.FileFilter{{DisplayName: "CycloneDX JSON", Pattern: "*.json"}},
	})
	if e != nil {
		return Inventory{}, errCopyPath
	}
	if p == "" {
		return Inventory{}, nil
	}
	if !strings.EqualFold(filepath.Ext(p), ".json") {
		return Inventory{}, errInventory
	}
	data, _, e := readLocalFile(p, inventoryBytes)
	if e == errLayout {
		return Inventory{}, errInventoryLimit
	}
	if e != nil {
		return Inventory{}, errCopyPath
	}
	return a.keepInventory(slot, data, false)
}

func (a *App) keepInventory(slot int, data []byte, demo bool) (Inventory, error) {
	b, e := inventoryGraph(data)
	if e != nil {
		return Inventory{}, e
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.sequence++
	b.Key = a.sequence
	b.Demo = demo
	a.inventories[slot] = &b
	return b, nil
}
func (a *App) CloseInventory(key int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, b := range a.inventories {
		if b != nil && b.Key == key {
			a.inventories[i] = nil
		}
	}
}
