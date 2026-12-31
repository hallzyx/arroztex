package main

import (
	"fmt"
	"strings"
)

type PlanStep struct {
	Title, Goal string
	Items       []string
}
type stageTemplate struct{ title, goal [2]string }

var stageTemplates = [stageCount]stageTemplate{
	{[2]string{"Priorizar", "Triage"}, [2]string{"Ordena los indicios por prioridad. Explica qué validar primero y por qué.", "Rank the signals by priority. Explain what to validate first and why."}},
	{[2]string{"Corregir", "Remediation"}, [2]string{"Propón medidas defensivas reversibles por categoría. Indica qué debe aprobar una persona.", "Suggest reversible defensive measures by category. Identify what requires human approval."}},
	{[2]string{"Verificar", "Verification"}, [2]string{"Propón comprobaciones manuales con evidencia observable. Señala la cobertura que falta. No declares una corrección verificada.", "Suggest manual checks with observable evidence. Flag coverage gaps. Never declare a fix verified."}},
}

var manualChecks = map[string][2]string{
	"S01": {"Comprueba que la copia omita el valor y confirma la revocación si hubo exposición.", "Check that the copy omits the value and confirm revocation if it was exposed."},
	"S02": {"Abre la copia local y revisa cabeceras, cookies y cuerpos sin compartir la captura.", "Inspect headers, cookies and bodies in the local copy without sharing it."},
	"P01": {"Confirma en la configuración revisada que no se monte el socket de administración.", "Confirm the reviewed configuration does not mount the management socket."},
	"P02": {"Contrasta cada permiso solicitado con las funciones necesarias.", "Match each requested permission to a required capability."},
	"I01": {"Comprueba con datos ficticios que el contenido externo se trate como datos.", "Use a synthetic sample to check that external content is treated as data."},
	"I02": {"Revisa los caracteres invisibles y justifica cada marca que permanezca.", "Inspect invisible characters and account for each remaining mark."},
	"D01": {"Verifica la procedencia y la integridad del recurso sin ejecutarlo.", "Check origin and integrity without running the resource."},
	"D02": {"Confirma que se hayan revisado las tareas de instalación y sus archivos.", "Confirm installation hooks and referenced files were reviewed."},
	"D03": {"Compara la versión declarada con la versión exacta aprobada.", "Compare the declared version with the approved version."},
	"S03": {"Comprueba que la clave antigua ya no se acepta.", "Check that the old key is no longer accepted."},
	"S04": {"Confirma en el proveedor que está revocada.", "Confirm at the provider that it is revoked."},
	"T01": {"Prueba con un certificado inválido: debe fallar.", "Try an invalid certificate: it must fail."},
	"C01": {"Arranca el servicio sin ellos y prueba sus funciones.", "Start the service without them and test it."},
	"W01": {"Provoca un error y confirma que no se muestran detalles.", "Trigger an error and confirm no details are shown."},
	"W02": {"Pide desde otro origen y confirma que se rechaza.", "Request from another origin and confirm it is refused."},
	"G01": {"Abre un cambio de prueba y revisa qué permisos recibe.", "Open a test change and check its permissions."},
}

func localized(lang string, pair [2]string) string { return tr(lang, pair[0], pair[1]) }
func (f planFacts) coverage(lang string) string {
	var messages []string
	if f.Demo {
		messages = append(messages, tr(lang, "Datos ficticios.", "Synthetic data."))
	}
	if f.External {
		messages = append(messages, tr(lang, "Informe externo sin validar.", "Unverified third-party report."))
	}
	if f.Partial {
		messages = append(messages, tr(lang, "Cobertura parcial. Revisa las omisiones.", "Partial coverage. Review omissions."))
	}
	if f.Compared {
		d := Changes{Rows: []Change{}, New: f.New, Persistent: f.Persistent, Absent: f.Absent, Unknown: f.Unknown}
		messages = append(messages, d.summary(lang))
	}
	return strings.Join(messages, " ")
}
func (f planFacts) checklist(lang string) []PlanStep {
	steps := make([]PlanStep, stageCount)
	for i, s := range stageTemplates {
		steps[i] = PlanStep{Title: localized(lang, s.title), Goal: localized(lang, s.goal), Items: []string{}}
	}
	if f.Total == 0 {
		steps[0].Items = append(steps[0].Items, tr(lang, "Sin señales. Comprueba el alcance y los archivos omitidos.", "No signals. Check scope and skipped files."))
		steps[1].Items = append(steps[1].Items, tr(lang, "Evita modificar archivos sin evidencia de un problema.", "Avoid changing files without evidence of an issue."))
	}
	for _, level := range []string{"Alta", "Media", "Baja"} {
		for _, rule := range catalog {
			n := f.Counts[rule.ID]
			if rule.Level != level || n == 0 {
				continue
			}
			translation := english[rule.ID]
			title := tr(lang, rule.Title, translation.Title)
			steps[0].Items = append(steps[0].Items, fmt.Sprintf("%s · %s · %s × %d", priority(lang, level), rule.ID, title, n))
			steps[1].Items = append(steps[1].Items, rule.ID+" · "+tr(lang, rule.Fix, translation.Fix))
			check, ok := manualChecks[rule.ID]
			if !ok {
				check = [2]string{"Contrasta el hallazgo con la evidencia original en una herramienta de confianza.", "Compare the finding with the original evidence in a trusted tool."}
			}
			steps[2].Items = append(steps[2].Items, rule.ID+" · "+localized(lang, check))
		}
	}
	steps[2].Items = append(steps[2].Items, tr(lang, "Registra qué comprobaste y qué sigue sin verificar. Revisa otra copia antes de concluir.", "Record what you checked and what remains unverified. Review a separate copy before drawing conclusions."))
	if f.Partial || f.Unknown > 0 {
		steps[2].Items = append(steps[2].Items, tr(lang, "Revisa la cobertura incompleta antes de cerrar el caso.", "Review incomplete coverage before closing the case."))
	}
	return steps
}

// Each request starts with the same trusted aggregate. Other stages' outputs
// and user annotations have no path to this function.
func (f planFacts) prompt(stage int, lang string) string {
	if stage < 0 || stage >= stageCount {
		return ""
	}
	var b strings.Builder
	b.WriteString(tr(lang, "Asesora sobre privacidad en español. Máximo 220 palabras, texto sencillo, sin comandos. Distingue indicios de hechos. ", "Give privacy guidance in English. Use plain text, at most 220 words and no commands. Distinguish signals from facts. "))
	b.WriteString(localized(lang, stageTemplates[stage].goal) + "\n")
	fmt.Fprintf(&b, tr(lang, "Archivos %d · Señales %d · Omitidos %d · Fuera del límite %d\n", "Files %d · Signals %d · Skipped %d · Beyond limit %d\n"), f.Files, f.Total, f.Skipped, f.Truncated)
	if c := f.coverage(lang); c != "" {
		b.WriteString(c + "\n")
	}
	for _, rule := range catalog {
		if n := f.Counts[rule.ID]; n > 0 {
			fmt.Fprintf(&b, "%s · %s · %s × %d\n", rule.ID, priority(lang, rule.Level), tr(lang, rule.Title, english[rule.ID].Title), n)
		}
	}
	return strings.TrimSpace(b.String())
}
