package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestHideSecrets(t *testing.T) {
	secrets := []string{
		`API_KEY=EXAMPLE_NOT_REAL`,
		`const dbPassword = "hunter22"`,
		`"client_secret": "abc"`,
		`Authorization: Bearer synthetic-value`,
		`url := "postgres://app:p4ss@db.local/x"`,
		`key: AKIAABCDEFGHIJKLMNOP`,
		`use ghp_abcdefghijklmnop`,
		`x = "Zm9vYmFyMTIzNDU2Nzg5MGFiY2RlZkdISUpL"`,
	}
	for _, line := range secrets {
		if got := hideSecrets("app.go", line); got != hiddenLine {
			t.Errorf("visible: %s -> %s", line, got)
		}
	}
	pem := hideSecrets("k.txt", "a\n-----BEGIN RSA PRIVATE KEY-----\nMIIabc\n-----END RSA PRIVATE KEY-----\nb")
	if strings.Contains(pem, "MIIabc") || strings.Count(pem, "\n") != 4 || !strings.HasSuffix(pem, "\nb") {
		t.Fatal(pem)
	}
	if got := hideSecrets(".env.local", "HOST=internal.example"); got != "HOST=[oculto]" {
		t.Fatal(got)
	}
	for _, plain := range []string{"func main() {", "see internal/very/long/path/to/some/module/file_v2.go", "replicas: 3"} {
		if got := hideSecrets("a.go", plain); got != plain {
			t.Errorf("hidden: %s", plain)
		}
	}
	if got := hideSecrets("a.md", "a\u202eb"); got != "a⟨U+202E⟩b" {
		t.Fatal(got)
	}
}

func agentReply(body string) *http.Response {
	return response(200, `{"choices":[{"message":`+body+`}]}`)
}

func TestAgentShowsResultsBeforeSending(t *testing.T) {
	a := testApp(t)
	a.ctx = context.Background()
	review := a.Demo().Key
	var bodies []string
	a.transport = transport(func(req *http.Request) (*http.Response, error) {
		b, e := io.ReadAll(req.Body)
		if e != nil {
			t.Fatal(e)
		}
		bodies = append(bodies, string(b))
		if len(bodies) == 1 {
			return agentReply(`{"role":"assistant","content":null,"reasoning":"keep-me","tool_calls":[{"id":"c1","type":"function","function":{"name":"search","arguments":"{\"query\":\"key\"}"}}]}`), nil
		}
		return agentReply(`{"role":"assistant","content":"Observado en config."}`), nil
	})
	preview, e := a.PreviewAgent(review, "Find secrets", "en", false)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.StartAgent(review, "Other goal", mockProvider, preview, "en", false); e == nil || len(bodies) != 0 {
		t.Fatal("stale preview sent")
	}
	v, e := a.StartAgent(review, "Find secrets", mockProvider, preview, "en", false)
	if e != nil || v.Status != "review" || len(v.Calls) != 1 || v.Calls[0].Sent {
		t.Fatal(v, e)
	}
	if len(bodies) != 1 || !strings.Contains(v.Calls[0].Output, hiddenLine) && v.Calls[0].Output == "" {
		t.Fatal(bodies, v.Calls)
	}
	other := mockProvider
	other.Base = "http://127.0.0.1:9999/v1"
	if _, e = a.ContinueAgent(v.ID, other); e == nil || len(bodies) != 1 {
		t.Fatal("destination changed halfway")
	}
	v, e = a.ContinueAgent(v.ID, mockProvider)
	if e != nil || v.Status != "done" || v.Answer != "Observado en config." || !v.Calls[0].Sent {
		t.Fatal(v, e)
	}
	for _, want := range []string{`"tool_call_id":"c1"`, `"reasoning":"keep-me"`} {
		if !strings.Contains(bodies[1], want) {
			t.Fatal("missing", want)
		}
	}
	for _, body := range bodies {
		if strings.Contains(body, "EXAMPLE_NOT_REAL") || strings.Contains(body, "synthetic_value") {
			t.Fatal("secret sent")
		}
	}
}

func TestAgentStopsAtTheRequestLimit(t *testing.T) {
	a := testApp(t)
	a.ctx = context.Background()
	review := a.Demo().Key
	n := 0
	a.transport = transport(func(req *http.Request) (*http.Response, error) {
		n++
		var body map[string]any
		if json.NewDecoder(req.Body).Decode(&body) != nil {
			t.Fatal("body")
		}
		if n == agentRequests {
			if body["tool_choice"] != "none" {
				t.Fatal("last request allows tools")
			}
			return agentReply(`{"content":"end"}`), nil
		}
		return agentReply(`{"tool_calls":[{"id":"c","function":{"name":"list_files","arguments":"{}"}}]}`), nil
	})
	preview, _ := a.PreviewAgent(review, "g", "en", false)
	v, e := a.StartAgent(review, "g", mockProvider, preview, "en", false)
	for e == nil && v.Status == "review" {
		v, e = a.ContinueAgent(v.ID, mockProvider)
	}
	if e != nil || v.Status != "done" || n != agentRequests {
		t.Fatal(v.Status, e, n)
	}
}

func TestAgentEndsWithItsReview(t *testing.T) {
	a := testApp(t)
	a.ctx = context.Background()
	review := a.Demo().Key
	a.transport = transport(func(*http.Request) (*http.Response, error) {
		return agentReply(`{"tool_calls":[{"id":"c","function":{"name":"list_signals","arguments":""}}]}`), nil
	})
	preview, _ := a.PreviewAgent(review, "g", "en", false)
	v, e := a.StartAgent(review, "g", mockProvider, preview, "en", false)
	if e != nil {
		t.Fatal(e)
	}
	a.CloseReview(review)
	if _, e = a.ContinueAgent(v.ID, mockProvider); e == nil {
		t.Fatal("closed review still readable")
	}
	if _, e = a.PreviewAgent(a.DemoHAR().Key, "g", "en", false); e != errNoSource {
		t.Fatal("HAR readable", e)
	}
}

// Opt-in calibration: an investigation of the synthetic demo with a real model.
func TestLiveAgent(t *testing.T) {
	if os.Getenv("ARROZTEX_LIVE") != "1" {
		t.Skip("set ARROZTEX_LIVE=1 to call the provider")
	}
	a := testApp(t)
	a.ctx = context.Background()
	review := a.Demo().Key
	provider := Provider{Kind: "vercel", Model: "deepseek/deepseek-v4.1-flash", Key: os.Getenv("ARROZTEX_LIVE_KEY")}
	for _, c := range []struct{ lang, goal string }{
		{"es", "Revisar secretos expuestos antes de publicar el repositorio"},
		{"es", "¿Hay instrucciones sospechosas o automatizaciones al instalar?"},
		{"en", "What should be fixed before running these containers?"},
	} {
		preview, e := a.PreviewAgent(review, c.goal, c.lang, false)
		if e != nil {
			t.Fatal(e)
		}
		v, e := a.StartAgent(review, c.goal, provider, preview, c.lang, false)
		for e == nil && v.Status == "review" {
			v, e = a.ContinueAgent(v.ID, provider)
		}
		t.Logf("%s | err=%v | requests=%d", c.goal, e, v.Used)
		for _, call := range v.Calls {
			t.Logf("  %s %s -> %d chars", call.Tool, call.Input, len(call.Output))
		}
		t.Log(v.Answer)
	}
}
