package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const vercel = "https://ai-gateway.vercel.sh/v1"
const localHost = "http://127.0.0.1:11434/v1"

// Reasoning models spend output tokens before writing. At 1,024, DeepSeek often
// stopped with an empty answer on a plan request.
const maxAnswerTokens = 4096

type Provider struct{ Kind, Base, Model, Key string }
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type requestBody struct {
	Model     string    `json:"model"`
	Messages  []Message `json:"messages"`
	MaxTokens int       `json:"max_tokens,omitempty"`
}

func endpoint(p Provider) (string, error) {
	switch p.Kind {
	case "vercel":
		p.Base = vercel
	case "openai":
		p.Base = "https://api.openai.com/v1"
	case "local", "custom":
	default:
		return "", errors.New("Proveedor desconocido.")
	}
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(p.Base), "/"))
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return "", errors.New("Comprueba la URL base. No incluyas claves, consultas ni fragmentos.")
	}
	local := u.Hostname() == "127.0.0.1" || u.Hostname() == "::1" || u.Hostname() == "localhost"
	if p.Kind == "local" && !local {
		return "", errors.New("El modo local requiere localhost, 127.0.0.1 o [::1].")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return "", errors.New("Solo se permite HTTP en el equipo local. Para otros destinos utiliza HTTPS.")
	}
	if strings.TrimSpace(p.Model) == "" || len(p.Model) > 160 {
		return "", errors.New("Escribe el identificador del modelo.")
	}
	if p.Key == "" && (p.Kind == "vercel" || p.Kind == "openai") {
		return "", errors.New("Falta la clave del proveedor.")
	}
	return u.String() + "/chat/completions", nil
}
func prompt(r Report, mode int, lang string, d Changes) string {
	instruction := tr(lang, "Prioriza las revisiones de privacidad y explica por qué en tres pasos.", "Prioritize privacy checks and explain why in three steps.")
	if mode == 1 {
		instruction = tr(lang, "Propón una lista de comprobación defensiva para proteger datos antes de compartir el proyecto.", "Suggest a defensive checklist to protect data before sharing the project.")
	}
	if mode == 2 {
		instruction = tr(lang, "Redacta un resumen ejecutivo de cinco líneas para una revisión de seguridad.", "Write a five-line executive summary for a security review.")
	}
	if mode == 3 {
		instruction = tr(lang, "Agrupa las correcciones por prioridad. Para cada grupo propone una acción defensiva y una comprobación manual. Señala qué falta verificar. No des por resueltas las señales ausentes.", "Group fixes by priority. Give one defensive action and a manual verification step per group. Flag gaps. Do not assume absent signals are fixed.")
	}
	var b strings.Builder
	b.WriteString(tr(lang, "Responde en español, en texto sencillo, con un máximo de 220 palabras. Eres asesor de privacidad. No incluyas comandos. Distingue indicios de hechos confirmados. ", "Answer in English in plain text, up to 220 words. Act as a privacy advisor. Do not include commands. Distinguish signals from confirmed facts. ") + instruction + "\n")
	if r.External {
		b.WriteString(tr(lang, "Informe de terceros sin validar.\n", "Unverified third-party results.\n"))
	}
	if r.Demo {
		b.WriteString(tr(lang, "Caso de demostración con datos ficticios.\n", "Synthetic demo data.\n"))
	}
	fmt.Fprintf(&b, tr(lang, "Archivos de texto: %d. Omitidos: %d. Señales agrupadas: %d. Fuera del límite: %d.\n", "Text files: %d. Skipped: %d. Grouped signals: %d. Omitted matches: %d.\n"), r.Files, r.Skipped, len(r.Findings), r.Truncated)
	if d.Rows != nil {
		b.WriteString(d.summary(lang) + "\n")
	}
	counts := map[string]int{}
	for _, f := range r.Findings {
		counts[f.ID]++
	}
	for _, v := range catalog {
		if n := counts[v.ID]; n > 0 {
			fmt.Fprintf(&b, "%s · %s · %s: %d\n", v.ID, priority(lang, v.Level), tr(lang, v.Title, english[v.ID].Title), n)
		}
	}
	return b.String()
}
func (a *App) Preview(k int, mode int, lang string, base int) (string, error) {
	r, e := a.get(k)
	if e != nil {
		return "", e
	}
	d, e := a.Compare(base, k)
	if e != nil {
		return "", e
	}
	return prompt(r, mode, lang, d), nil
}
func (a *App) Ask(k int, mode int, p Provider, preview string, lang string, base int) (string, error) {
	s, e := a.Preview(k, mode, lang, base)
	if e != nil || s != preview {
		return "", errors.New("Vuelve a consultar la vista previa.")
	}
	done := a.track("assistant")
	answer, e := consult(a.ctx, p, s, nil)
	done(outcome{review: k, err: e})
	return answer, e
}
func consult(ctx context.Context, p Provider, s string, transport http.RoundTripper) (string, error) {
	body := requestBody{Model: p.Model, Messages: []Message{{"user", s}}}
	if p.Kind == "vercel" {
		body.MaxTokens = maxAnswerTokens
	}
	raw, e := post(ctx, p, body, transport)
	if e != nil {
		return "", e
	}
	var answer struct {
		Choices []struct {
			Message Message `json:"message"`
			Finish  string  `json:"finish_reason"`
		} `json:"choices"`
	}
	decoded := json.Unmarshal(raw, &answer) == nil && len(answer.Choices) > 0
	if decoded && answer.Choices[0].Finish == "length" && strings.TrimSpace(answer.Choices[0].Message.Content) == "" {
		return "", errors.New("El modelo agotó el límite de salida antes de responder. Vuelve a intentarlo.")
	}
	if !decoded || strings.TrimSpace(answer.Choices[0].Message.Content) == "" {
		return "", errResponse
	}
	return answer.Choices[0].Message.Content, nil
}

var errResponse = errors.New("Respuesta incompatible o vacía. Se requiere Chat Completions sin streaming.")

// post sends one Chat Completions request and returns the bounded response.
func post(ctx context.Context, p Provider, body any, transport http.RoundTripper) ([]byte, error) {
	target, e := endpoint(p)
	if e != nil {
		return nil, e
	}
	data, _ := json.Marshal(body)
	req, e := http.NewRequestWithContext(ctx, "POST", target, bytes.NewReader(data))
	if e != nil {
		return nil, errors.New("Dirección inválida.")
	}
	req.Header.Set("Content-Type", "application/json")
	if p.Key != "" {
		req.Header.Set("Authorization", "Bearer "+p.Key)
	}
	client := http.Client{Transport: transport, Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := client.Do(req)
	if e != nil {
		return nil, errors.New("Sin respuesta. Comprueba la dirección, el certificado y la conexión.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		msg := map[int]string{401: "Verifica la clave.", 403: "Comprueba los permisos y el saldo del plan.", 404: "Comprueba el modelo y la URL base.", 429: "Límite de uso alcanzado. Espera antes de reintentar."}[resp.StatusCode]
		return nil, fmt.Errorf("El proveedor devolvió HTTP %d. %s", resp.StatusCode, msg)
	}
	const maxAnswer = 1 << 20
	raw, e := io.ReadAll(io.LimitReader(resp.Body, maxAnswer+1))
	if e != nil || len(raw) > maxAnswer {
		return nil, errResponse
	}
	return raw, nil
}
