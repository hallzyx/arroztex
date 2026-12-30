package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func wav(samples []int16) []byte {
	le := binary.LittleEndian
	b := append([]byte("RIFF"), le.AppendUint32(nil, uint32(36+2*len(samples)))...)
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, 16)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint32(b, sampleRate)
	b = le.AppendUint32(b, 2*sampleRate)
	b = le.AppendUint16(b, 2)
	b = le.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = le.AppendUint32(b, uint32(2*len(samples)))
	for _, s := range samples {
		b = le.AppendUint16(b, uint16(s))
	}
	return b
}

func tone() []int16 {
	s := make([]int16, sampleRate)
	for i := range s {
		s[i] = int16(3000 * (i%2*2 - 1))
	}
	return s
}

func speechApp(t *testing.T) (*App, []byte) {
	t.Setenv("HEX_APPLICATION_SUPPORT_DIR", t.TempDir())
	a := testApp(t)
	a.ctx = context.Background()
	body := []byte("synthetic model")
	sum := sha256.Sum256(body)
	a.speechTest = &speechArtifact{"m.gguf", "https://models.invalid/m.gguf", hex.EncodeToString(sum[:]), int64(len(body))}
	return a, body
}

func TestModelIsReusedFromHexAndVerified(t *testing.T) {
	a, body := speechApp(t)
	if s := a.Speech(); s.Source != "" {
		t.Fatal(s)
	}
	dir := hexModels()[0]
	os.MkdirAll(dir, 0700)
	path := filepath.Join(dir, "m.gguf")
	os.WriteFile(path, []byte("synthetic modeX"), 0600)
	if s := a.Speech(); s.Source != "" {
		t.Fatal("wrong hash accepted", s)
	}
	a.checked = verified{}
	os.WriteFile(path, body, 0600)
	if s := a.Speech(); s.Source != "hex" {
		t.Fatal(s)
	}
	if _, e := a.RemoveModel(); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(path); e != nil {
		t.Fatal("Hex file touched")
	}
}

func TestModelDownloadRejectsWrongBytes(t *testing.T) {
	a, body := speechApp(t)
	served := "synthetic modeX"
	a.transport = transport(func(*http.Request) (*http.Response, error) { return response(200, served), nil })
	if s, e := a.DownloadModel(); e == nil || s.Source != "" {
		t.Fatal("accepted", s, e)
	}
	served = string(body)
	s, e := a.DownloadModel()
	if e != nil || s.Source != "app" {
		t.Fatal(s, e)
	}
	own, _ := a.ownModel()
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(own), "*.part"))
	if len(left) != 0 {
		t.Fatal(left)
	}
	if s, e = a.RemoveModel(); e != nil || s.Source != "" {
		t.Fatal(s, e)
	}
}

func TestTranscribeGuardsInput(t *testing.T) {
	a, _ := speechApp(t)
	encode := base64.StdEncoding.EncodeToString
	broken := wav(tone())
	broken[22] = 2 // stereo
	for _, c := range []struct {
		audio, lang string
		want        error
	}{
		{"not base64", "es", errAudio},
		{encode([]byte("RIFF")), "es", errAudio},
		{encode(broken), "es", errAudio},
		{encode(wav(tone())), "fr", errAudio},
		{encode(wav(make([]int16, sampleRate))), "es", errSilence},
		{encode(wav(tone())), "es", errNoEngine},
	} {
		if _, e := a.Transcribe(c.audio, c.lang); e != c.want {
			t.Fatal(c.lang, e, c.want)
		}
	}
}

func TestEngineOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as a stand-in engine")
	}
	a, body := speechApp(t)
	dir := t.TempDir()
	a.speechEngine = filepath.Join(dir, "engine")
	seen := filepath.Join(dir, "args")
	os.WriteFile(a.speechEngine, []byte("#!/bin/sh\necho \"$@\" > "+seen+"\nprintf 'audio: x\\n  text: nested\\ntext: hola mundo\\n'\n"), 0700)
	a.transport = transport(func(*http.Request) (*http.Response, error) { return response(200, string(body)), nil })
	if _, e := a.DownloadModel(); e != nil {
		t.Fatal(e)
	}
	text, e := a.Transcribe(base64.StdEncoding.EncodeToString(wav(tone())), "es")
	if e != nil || text != "hola mundo" {
		t.Fatal(text, e)
	}
	args, _ := os.ReadFile(seen)
	if !strings.HasPrefix(string(args), "-m ") || !strings.Contains(string(args), " -l es -q ") {
		t.Fatal(string(args))
	}
	leftovers, _ := filepath.Glob(filepath.Join(os.TempDir(), "arroztex-voice-*"))
	if len(leftovers) != 0 {
		t.Fatal("audio left behind", leftovers)
	}
}

// Opt-in check with the real engine and model.
func TestLiveSpeech(t *testing.T) {
	engine, models, sample := os.Getenv("ARROZTEX_ENGINE"), os.Getenv("ARROZTEX_MODELS"), os.Getenv("ARROZTEX_SAMPLE")
	if engine == "" {
		t.Skip("set ARROZTEX_ENGINE, ARROZTEX_MODELS and ARROZTEX_SAMPLE")
	}
	t.Setenv("HEX_APPLICATION_SUPPORT_DIR", models)
	a := testApp(t)
	a.ctx = context.Background()
	a.speechEngine = engine
	data, e := os.ReadFile(sample)
	if e != nil {
		t.Fatal(e)
	}
	if s := a.Speech(); s.Source != "hex" {
		t.Fatal(s)
	}
	text, e := a.Transcribe(base64.StdEncoding.EncodeToString(data), "es")
	if e != nil {
		t.Fatal(e)
	}
	t.Log(text)
}
