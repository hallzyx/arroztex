package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Local dictation. Audio never leaves the device: it goes to a temporary file,
// a bundled transcribe.cpp program reads it and the file is removed. The model
// is Cohere Transcribe 2 Nano; a copy already downloaded by Hex is reused.

type speechArtifact struct {
	name, url, sha256 string
	size              int64
}

var speechModel = speechArtifact{
	name:   "cohere-transcribe-2.0-nano-Q8_0.gguf",
	url:    "https://huggingface.co/handy-computer/cohere-transcribe-2.0-nano-gguf/resolve/e964315c3683c5c767418452ccce0819f455ac11/cohere-transcribe-2.0-nano-Q8_0.gguf",
	sha256: "2afb16bce03e75f2c25aefc3dbc0eaba8734a98a6ddb3bba50147d6b6fcbcd89",
	size:   527797280,
}

const (
	sampleRate = 16000
	maxSeconds = 120
)

var (
	errNoEngine = errors.New("Esta compilación no incluye el motor de voz.")
	errNoModel  = errors.New("Falta el modelo de voz. Descárgalo en Configuración.")
	errAudio    = errors.New("No se pudo leer el audio. Graba hasta dos minutos.")
	errSilence  = errors.New("No se detectó voz. Comprueba el micrófono y vuelve a grabar.")
	errSpeech   = errors.New("No se pudo transcribir el audio.")
	errDownload = errors.New("No se pudo descargar el modelo de voz. Comprueba la conexión y el espacio libre.")
)

type SpeechInfo struct {
	Engine        bool
	Source        string // "app", "hex" or empty
	Size          int64
	ModelName     string
	ModelLicense  string
	DownloadOwner string
}

type verified struct {
	path string
	size int64
	when time.Time
	ok   bool
}

func (a *App) enginePath() string {
	if a.speechEngine != "" {
		return a.speechEngine
	}
	self, e := os.Executable()
	if e != nil {
		return ""
	}
	name := "transcribe-cli"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(filepath.Dir(self), name)
	if info, e := os.Lstat(path); e != nil || !info.Mode().IsRegular() {
		return ""
	}
	return path
}

// hexModels lists the folders where Hex keeps speech models.
func hexModels() []string {
	if dir := os.Getenv("HEX_APPLICATION_SUPPORT_DIR"); filepath.IsAbs(dir) {
		return []string{filepath.Join(dir, "models")}
	}
	var out []string
	add := func(base string) {
		if filepath.IsAbs(base) {
			out = append(out, filepath.Join(base, "hex", "models"))
		}
	}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		add(os.Getenv("LOCALAPPDATA"))
		add(os.Getenv("APPDATA")) // older Hex versions
	case "darwin":
		add(filepath.Join(home, "Library", "Application Support"))
	default:
		if data := os.Getenv("XDG_DATA_HOME"); data != "" {
			add(data)
		} else {
			add(filepath.Join(home, ".local", "share"))
		}
	}
	return out
}

func (a *App) ownModel() (string, error) {
	dir, e := a.store.configDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(dir, "models", a.model().name), nil
}

func (a *App) model() speechArtifact {
	if a.speechTest != nil {
		return *a.speechTest
	}
	return speechModel
}

// intact checks size and SHA-256 once, then remembers the answer while the file
// stays unchanged.
func (a *App) intact(path string) bool {
	info, e := os.Stat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() != a.model().size {
		return false
	}
	a.mu.Lock()
	v := a.checked
	a.mu.Unlock()
	if v.path == path && v.size == info.Size() && v.when.Equal(info.ModTime()) {
		return v.ok
	}
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	sum := sha256.New()
	if _, e = io.Copy(sum, f); e != nil {
		return false
	}
	ok := hex.EncodeToString(sum.Sum(nil)) == a.model().sha256
	a.mu.Lock()
	a.checked = verified{path, info.Size(), info.ModTime(), ok}
	a.mu.Unlock()
	return ok
}

func (a *App) findModel() (path, source string) {
	if own, e := a.ownModel(); e == nil && a.intact(own) {
		return own, "app"
	}
	for _, dir := range hexModels() {
		if p := filepath.Join(dir, a.model().name); a.intact(p) {
			return p, "hex"
		}
	}
	return "", ""
}

func (a *App) Speech() SpeechInfo {
	_, source := a.findModel()
	return SpeechInfo{a.enginePath() != "", source, a.model().size, "Cohere Transcribe 2 Nano", "Apache 2.0", "handy-computer · Hugging Face"}
}

// DownloadModel runs only when the person asks. The file is checked before use.
func (a *App) DownloadModel() (SpeechInfo, error) {
	target, e := a.ownModel()
	if e != nil || os.MkdirAll(filepath.Dir(target), 0700) != nil {
		return a.Speech(), errDownload
	}
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	a.mu.Lock()
	if a.stopDownload != nil {
		a.mu.Unlock()
		return SpeechInfo{}, errBusy
	}
	a.stopDownload = cancel
	a.mu.Unlock()
	done := a.track("model")
	e = a.fetchModel(ctx, target)
	a.mu.Lock()
	a.stopDownload = nil
	a.mu.Unlock()
	canceled := ctx.Err() != nil
	if canceled {
		e = errCanceled
	}
	done(outcome{err: e, canceled: canceled})
	return a.Speech(), e
}

func (a *App) fetchModel(ctx context.Context, target string) error {
	model := a.model()
	req, e := http.NewRequestWithContext(ctx, "GET", model.url, nil)
	if e != nil {
		return errDownload
	}
	client := &http.Client{Transport: a.transport, CheckRedirect: func(next *http.Request, via []*http.Request) error {
		if next.URL.Scheme != "https" || len(via) > 5 {
			return errDownload
		}
		return nil
	}}
	resp, e := client.Do(req)
	if e != nil {
		return errDownload
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errDownload
	}
	part, e := os.CreateTemp(filepath.Dir(target), "model-*.part")
	if e != nil {
		return errDownload
	}
	defer os.Remove(part.Name())
	defer part.Close()
	sum := sha256.New()
	body := &counted{r: io.LimitReader(resp.Body, model.size+1), report: func(_ string, n int64) { a.progress("model", n) }}
	n, e := io.Copy(io.MultiWriter(part, sum), body)
	if e != nil || n != model.size || hex.EncodeToString(sum.Sum(nil)) != model.sha256 || part.Sync() != nil || part.Close() != nil {
		return errDownload
	}
	if os.Rename(part.Name(), target) != nil {
		return errDownload
	}
	return nil
}

func (a *App) CancelDownload() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopDownload == nil {
		return false
	}
	a.stopDownload()
	return true
}

// RemoveModel deletes the copy this app downloaded. Hex files are never touched.
func (a *App) RemoveModel() (SpeechInfo, error) {
	target, e := a.ownModel()
	if e == nil {
		e = os.Remove(target)
	}
	if e != nil && !os.IsNotExist(e) {
		return a.Speech(), errors.New("No se pudo eliminar el modelo de voz.")
	}
	return a.Speech(), nil
}

// speechSamples accepts only the WAV the interface writes: 16 kHz mono PCM16.
func speechSamples(data []byte) ([]int16, bool) {
	if len(data) < 44 || len(data) > 44+2*sampleRate*maxSeconds || len(data)%2 != 0 {
		return nil, false
	}
	le := binary.LittleEndian
	if string(data[:4]) != "RIFF" || string(data[8:16]) != "WAVEfmt " || le.Uint32(data[16:]) != 16 ||
		le.Uint16(data[20:]) != 1 || le.Uint16(data[22:]) != 1 || le.Uint32(data[24:]) != sampleRate ||
		le.Uint16(data[34:]) != 16 || string(data[36:40]) != "data" || int(le.Uint32(data[40:])) != len(data)-44 {
		return nil, false
	}
	out := make([]int16, (len(data)-44)/2)
	if binary.Read(bytes.NewReader(data[44:]), le, out) != nil {
		return nil, false
	}
	return out, true
}

// audible requires some 100 ms window above a very low level. The model writes
// invented, repeating sentences when it receives silence.
func audible(samples []int16) bool {
	const window = sampleRate / 10
	for i := 0; i+window <= len(samples); i += window {
		var sum float64
		for _, s := range samples[i : i+window] {
			sum += float64(s) * float64(s)
		}
		if math.Sqrt(sum/window) > 200 {
			return true
		}
	}
	return false
}

// Transcribe turns one recording into text. The text is returned for the person
// to edit; nothing is sent anywhere.
func (a *App) Transcribe(audio, lang string) (string, error) {
	if len(audio) > base64.StdEncoding.EncodedLen(44+2*sampleRate*maxSeconds) || lang != "es" && lang != "en" {
		return "", errAudio
	}
	data, e := base64.StdEncoding.DecodeString(audio)
	if e != nil {
		return "", errAudio
	}
	samples, ok := speechSamples(data)
	if !ok {
		return "", errAudio
	}
	if !audible(samples) {
		return "", errSilence
	}
	engine := a.enginePath()
	if engine == "" {
		return "", errNoEngine
	}
	model, _ := a.findModel()
	if model == "" {
		return "", errNoModel
	}
	ctx, cancel := context.WithTimeout(a.ctx, 3*time.Minute)
	defer cancel()
	a.mu.Lock()
	if a.stopSpeech != nil {
		a.mu.Unlock()
		return "", errBusy
	}
	a.stopSpeech = cancel
	a.mu.Unlock()
	done := a.track("speech")
	text, e := runEngine(ctx, engine, model, lang, data)
	a.mu.Lock()
	a.stopSpeech = nil
	a.mu.Unlock()
	canceled := errors.Is(ctx.Err(), context.Canceled)
	if canceled {
		text, e = "", errCanceled
	}
	done(outcome{err: e, canceled: canceled})
	return text, e
}

func runEngine(ctx context.Context, engine, model, lang string, wav []byte) (string, error) {
	dir, e := os.MkdirTemp("", "arroztex-voice-")
	if e != nil {
		return "", errSpeech
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "voice.wav")
	if os.WriteFile(path, wav, 0600) != nil {
		return "", errSpeech
	}
	// Fixed program and arguments. No shell is involved.
	cmd := exec.CommandContext(ctx, engine, "-m", model, "-l", lang, "-q", path)
	hideWindow(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	if cmd.Run() != nil || out.Len() > 1<<20 {
		return "", errSpeech
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if text, ok := strings.CutPrefix(line, "text: "); ok {
			text = strings.TrimSpace(text)
			if text == "" || text == "(empty)" {
				return "", errSilence
			}
			return text, nil
		}
	}
	return "", errSpeech
}

func (a *App) CancelSpeech() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopSpeech == nil {
		return false
	}
	a.stopSpeech()
	return true
}
