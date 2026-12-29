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

type Provider struct{ Kind, Base, Model, Key string }
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type requestBody struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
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
func prompt(r Report, mode int) string {
	instruction := "Prioriza las revisiones de privacidad y explica por qué en tres pasos."
	if mode == 1 {
		instruction = "Propón una lista de comprobación defensiva para proteger datos antes de compartir el proyecto."
	}
	if mode == 2 {
		instruction = "Redacta un resumen ejecutivo de cinco líneas para una revisión de seguridad."
	}
	var b strings.Builder
	b.WriteString("Responde en español, en texto sencillo, con un máximo de 220 palabras. Eres asesor de privacidad. No incluyas comandos. Distingue indicios de hechos confirmados. " + instruction + "\n")
	if r.Demo {
		b.WriteString("Caso de demostración con datos ficticios.\n")
	}
	fmt.Fprintf(&b, "Archivos de texto: %d. Omitidos: %d. Señales agrupadas: %d. Fuera del límite: %d.\n", r.Files, r.Skipped, len(r.Findings), r.Truncated)
	counts := map[string]int{}
	for _, f := range r.Findings {
		counts[f.ID]++
	}
	for _, v := range rules {
		if n := counts[v.ID]; n > 0 {
			fmt.Fprintf(&b, "%s · %s · %s: %d\n", v.ID, v.Level, v.Title, n)
		}
	}
	return b.String()
}
func (a *App) Preview(k int, mode int) (string, error) {
	r, e := a.get(k)
	if e != nil {
		return "", e
	}
	return prompt(r, mode), nil
}
func (a *App) Ask(k int, mode int, p Provider, preview string) (string, error) {
	s, e := a.Preview(k, mode)
	if e != nil || s != preview {
		return "", errors.New("Vuelve a consultar la vista previa.")
	}
	return consult(a.ctx, p, s, nil)
}
func consult(ctx context.Context, p Provider, s string, transport http.RoundTripper) (string, error) {
	target, e := endpoint(p)
	if e != nil {
		return "", e
	}
	data, _ := json.Marshal(requestBody{p.Model, []Message{{"user", s}}})
	req, e := http.NewRequestWithContext(ctx, "POST", target, bytes.NewReader(data))
	if e != nil {
		return "", errors.New("Dirección inválida.")
	}
	req.Header.Set("Content-Type", "application/json")
	if p.Key != "" {
		req.Header.Set("Authorization", "Bearer "+p.Key)
	}
	client := http.Client{Transport: transport, Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := client.Do(req)
	if e != nil {
		return "", errors.New("Sin respuesta. Comprueba la dirección, el certificado y la conexión.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		msg := map[int]string{401: "Verifica la clave.", 403: "Comprueba los permisos y el saldo del plan.", 404: "Comprueba el modelo y la URL base.", 429: "Límite de uso alcanzado. Espera antes de reintentar."}[resp.StatusCode]
		return "", fmt.Errorf("El proveedor devolvió HTTP %d. %s", resp.StatusCode, msg)
	}
	var answer struct {
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&answer) != nil || len(answer.Choices) == 0 || strings.TrimSpace(answer.Choices[0].Message.Content) == "" {
		return "", errors.New("Respuesta incompatible o vacía. Se requiere Chat Completions sin streaming.")
	}
	return answer.Choices[0].Message.Content, nil
}
