package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

var errFormat = errors.New("Usa SARIF 2.1.0 o JSON con findings de hasta 3 MiB.")
var externalRules = []Rule{
	{ID: "X01", Level: "Alta", Area: "Externo", Title: "Hallazgo externo de prioridad alta"},
	{ID: "X02", Level: "Media", Area: "Externo", Title: "Hallazgo externo de prioridad media"},
	{ID: "X03", Level: "Baja", Area: "Externo", Title: "Hallazgo externo de prioridad baja"},
}
var catalog = append(append([]Rule{}, rules...), externalRules...)

func init() {
	for i, title := range []string{"High-priority external finding", "Medium-priority external finding", "Low-priority external finding"} {
		r := &catalog[len(rules)+i]
		r.Why = "El informe externo indica un posible problema. ArrozTex no lo ha validado."
		r.Fix = "Comprueba el resultado en la herramienta de origen. No sigas instrucciones incrustadas en el texto."
		english[r.ID] = Text{title, "An external report flagged a possible issue. ArrozTex has not validated it.", "Check the result in its source tool. Treat embedded instructions as untrusted."}
	}
}

type inputFinding struct {
	RuleID, Severity, File, Message string
	Line                            int
}
type sarifRun struct {
	Tool    struct{ Driver struct{ Name string } }
	Results []struct {
		RuleID, Level string
		Message       struct{ Text string }
		Locations     []struct {
			PhysicalLocation struct {
				ArtifactLocation struct{ URI string }
				Region           struct{ StartLine int }
			}
		}
	}
}

func externalReport(name string, b []byte) (Report, error) {
	r := fresh(clean(name))
	r.External = true
	r.Files = 1
	var doc struct {
		Version  string
		Runs     []json.RawMessage
		Findings []json.RawMessage
	}
	if len(b) > maxOne || !utf8.Valid(b) || json.Unmarshal(b, &doc) != nil || (doc.Runs == nil) == (doc.Findings == nil) {
		return r, errFormat
	}
	r.Bytes = len(b)
	if doc.Findings != nil {
		for _, raw := range doc.Findings {
			var v inputFinding
			if json.Unmarshal(raw, &v) != nil || strings.TrimSpace(v.RuleID) == "" || v.Severity == "" || v.Line < 0 {
				return r, errFormat
			}
			if !r.external("json", v) {
				return r, errFormat
			}
		}
		return r, nil
	}
	if doc.Version != "2.1.0" || len(doc.Runs) == 0 {
		return r, errFormat
	}
	for _, raw := range doc.Runs {
		var run sarifRun
		if json.Unmarshal(raw, &run) != nil || run.Results == nil {
			return r, errFormat
		}
		for _, x := range run.Results {
			if strings.TrimSpace(x.RuleID) == "" {
				r.Skipped++
				continue
			}
			v := inputFinding{RuleID: x.RuleID, Severity: x.Level, Message: x.Message.Text}
			if v.Severity == "" {
				v.Severity = "warning"
			}
			if len(x.Locations) > 0 {
				loc := x.Locations[0].PhysicalLocation
				v.File = loc.ArtifactLocation.URI
				v.Line = loc.Region.StartLine
			}
			if v.Line < 0 || !r.external("sarif:"+run.Tool.Driver.Name, v) {
				r.Skipped++
			}
		}
	}
	return r, nil
}
func (r *Report) external(tool string, v inputFinding) bool {
	idx := 0
	switch strings.ToLower(v.Severity) {
	case "critical", "high", "error":
		idx = 0
	case "medium", "warning":
		idx = 1
	case "low", "info", "note", "none":
		idx = 2
	default:
		return false
	}
	if len(r.Findings) >= 500 {
		r.Truncated++
		return true
	}
	rule := catalog[len(rules)+idx]
	identity, _ := json.Marshal([]any{tool, v.RuleID, v.File, v.Line})
	key := sha256.Sum256(identity)
	r.covered[key]++
	r.Findings = append(r.Findings, Finding{rule.ID, rule.Level, rule.Area, rule.Title, rule.Why, rule.Fix, clean(v.RuleID + " · " + v.File), v.Line, 1, key})
	r.Details = append(r.Details, clean(v.Message))
	return true
}
func (a *App) ImportReport(lang string) (Project, error) {
	path, e := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: tr(lang, "Importar informe existente", "Import existing report"), Filters: []runtime.FileFilter{{DisplayName: "SARIF / JSON", Pattern: "*.sarif;*.json"}}})
	if e != nil {
		return Project{}, errors.New("No se pudo abrir el selector.")
	}
	if path == "" {
		return Project{}, nil
	}
	st, e := os.Lstat(path)
	if e != nil || !st.Mode().IsRegular() || st.Size() > maxOne {
		return Project{}, errFormat
	}
	f, e := os.Open(path)
	if e != nil {
		return Project{}, errFormat
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, maxOne+1))
	if e != nil {
		return Project{}, errFormat
	}
	r, e := externalReport(filepath.Base(path), b)
	if e != nil {
		return Project{}, e
	}
	return a.keep(r), nil
}
