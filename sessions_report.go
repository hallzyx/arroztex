package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// sessionReport writes what the person planned and kept. File names are replaced
// by identifiers unless they ask to include them.
func sessionReport(project string, s Session, names bool, lang string) string {
	var b strings.Builder
	fmt.Fprintf(&b, tr(lang, "# ArrozTex · Informe de sesión\n\n**%s**\n\nProyecto: %s · Actualizada: %s\n\n", "# ArrozTex · Session report\n\n**%s**\n\nProject: %s · Updated: %s\n\n"), s.Title, project, s.Updated)
	fmt.Fprintf(&b, tr(lang, "## Objetivo\n\n%s\n\n## Alcance\n\n%s\n\n## Plan\n\n", "## Goal\n\n%s\n\n## Scope\n\n%s\n\n## Plan\n\n"), s.Goal, s.Scope)
	status := map[string]string{"todo": tr(lang, "Pendiente", "To do"), "doing": tr(lang, "En curso", "In progress"), "review": tr(lang, "Por revisar", "To review"), "done": tr(lang, "Hecha", "Done")}
	for _, t := range s.Tasks {
		fmt.Fprintf(&b, "- [%s] %s\n", status[t.Status], t.Title)
	}
	b.WriteString(tr(lang, "\n## Resultados\n\n", "\n## Results\n\n"))
	state := map[string]string{"pending": tr(lang, "Sin verificar", "Unverified"), "confirmed": tr(lang, "Confirmado por la persona", "Confirmed by the person")}
	codes := map[string]int{}
	kept := 0
	for _, r := range s.Results {
		if r.Status == "discarded" {
			continue
		}
		kept++
		fmt.Fprintf(&b, "### %d. %s\n\n%s · %s\n\n", kept, r.Task, state[r.Status], r.When)
		// The answer is model text: a fence keeps it from becoming markup.
		fmt.Fprintf(&b, "~~~text\n%s\n~~~\n\n", strings.ReplaceAll(r.Answer, "~~~", "~ ~ ~"))
		for _, ref := range r.Refs {
			name, line, _ := strings.Cut(ref, ":")
			if !names {
				if codes[name] == 0 {
					codes[name] = len(codes) + 1
				}
				ref = fmt.Sprintf(tr(lang, "Archivo F%03d", "File F%03d"), codes[name])
				if line != "" {
					ref += tr(lang, ", línea ", ", line ") + line
				}
			}
			fmt.Fprintf(&b, "- %s\n", ref)
		}
		b.WriteString("\n")
	}
	if kept == 0 {
		b.WriteString(tr(lang, "Sin resultados guardados.\n", "No saved results.\n"))
	}
	b.WriteString(tr(lang, "\nLas respuestas vienen de un modelo de IA y pueden citar nombres de archivos. Revisa el informe antes de compartirlo.\n", "\nAnswers come from an AI model and may mention file names. Review this report before sharing it.\n"))
	return b.String()
}

func (a *App) ExportSession(workspace, id int, names bool, lang string) (bool, error) {
	list, e := a.Sessions(workspace)
	if e != nil {
		return false, e
	}
	spaces, e := a.Workspaces()
	if e != nil {
		return false, e
	}
	project := ""
	for _, w := range spaces {
		if w.ID == workspace {
			project = w.Name
		}
	}
	for _, s := range list {
		if s.ID != id {
			continue
		}
		p, e := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: tr(lang, "Guardar informe de la sesión", "Save session report"), DefaultFilename: tr(lang, "ArrozTex-sesion.md", "ArrozTex-session.md"), Filters: []runtime.FileFilter{{DisplayName: "Markdown", Pattern: "*.md"}}})
		if e != nil {
			return false, errors.New("No se pudo abrir el selector.")
		}
		if p == "" {
			return false, nil
		}
		finish := a.track("export")
		saved, e := writeReport(p, sessionReport(project, s, names, lang))
		finish(outcome{count: len(s.Results), err: e})
		return saved, e
	}
	return false, errSessions
}
