package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/mail"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Small defensive tools. All work on pasted text or a chosen folder, offline.

// Check is one thing a tool found, with what to do about it.
type Check struct{ Level, Title, Detail, Fix string }
type ToolResult struct {
	Summary string
	Checks  []Check
	Output  string
}

const maxPaste = 1 << 20

var errPaste = errors.New("Pega un texto de hasta 1 MiB.")

type checks struct {
	lang string
	list []Check
}

func (c *checks) add(level, es, en, detail, fixES, fixEN string) {
	c.list = append(c.list, Check{level, tr(c.lang, es, en), shown(detail), tr(c.lang, fixES, fixEN)})
}
func (c *checks) result(output string) ToolResult {
	sort.SliceStable(c.list, func(i, j int) bool { return rank(c.list[i].Level) > rank(c.list[j].Level) })
	n := 0
	for _, v := range c.list {
		if v.Level != "OK" {
			n++
		}
	}
	if c.list == nil {
		c.list = []Check{}
	}
	return ToolResult{fmt.Sprintf(tr(c.lang, "%d cosas que revisar", "%d things to review"), n), c.list, output}
}

// CheckHeaders reviews the response headers of your own site.
func (a *App) CheckHeaders(input, lang string) (ToolResult, error) {
	if len(input) > maxPaste {
		return ToolResult{}, errPaste
	}
	h := map[string][]string{}
	for _, line := range strings.Split(input, "\n") {
		if name, value, ok := strings.Cut(strings.TrimSpace(line), ":"); ok && name != "" && !strings.ContainsAny(name, " /") {
			k := strings.ToLower(name)
			h[k] = append(h[k], strings.TrimSpace(value))
		}
	}
	if len(h) == 0 {
		return ToolResult{}, errors.New("No encontré cabeceras. Pega líneas con el formato Nombre: valor.")
	}
	c := &checks{lang: lang}
	first := func(k string) string {
		if len(h[k]) > 0 {
			return h[k][0]
		}
		return ""
	}
	csp := strings.ToLower(first("content-security-policy"))
	need := func(k, level, es, en, fixES, fixEN string) {
		if first(k) == "" {
			c.add(level, es, en, "", fixES, fixEN)
		} else {
			c.add("OK", es+": presente", en+": present", k+": "+first(k), "", "")
		}
	}
	need("strict-transport-security", "Media", "HTTPS obligatorio (HSTS)", "Forced HTTPS (HSTS)", "Añade Strict-Transport-Security: max-age=31536000", "Add Strict-Transport-Security: max-age=31536000")
	need("content-security-policy", "Media", "Política de contenido (CSP)", "Content policy (CSP)", "Define de dónde puede cargar scripts la página.", "Say where the page may load scripts from.")
	need("x-content-type-options", "Baja", "Tipo de contenido fijo", "Fixed content type", "Añade X-Content-Type-Options: nosniff", "Add X-Content-Type-Options: nosniff")
	need("referrer-policy", "Baja", "Qué dirección se comparte al salir", "Referrer sharing", "Añade Referrer-Policy: strict-origin-when-cross-origin", "Add Referrer-Policy: strict-origin-when-cross-origin")
	if first("x-frame-options") == "" && !strings.Contains(csp, "frame-ancestors") {
		c.add("Media", "Otra web puede enmarcar tu página", "Another site can frame your page", "", "Añade frame-ancestors 'none' a la CSP.", "Add frame-ancestors 'none' to the CSP.")
	}
	if strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "unsafe-eval") {
		c.add("Media", "La CSP permite código en línea", "The CSP allows inline code", csp, "Quita unsafe-inline y unsafe-eval; usa nonces.", "Drop unsafe-inline and unsafe-eval; use nonces.")
	}
	if first("access-control-allow-origin") == "*" {
		c.add("Media", "Cualquier web puede leer las respuestas", "Any site may read responses", "Access-Control-Allow-Origin: *", "Indica solo tus orígenes.", "List only your origins.")
	}
	for _, cookie := range h["set-cookie"] {
		name, _, _ := strings.Cut(cookie, "=")
		lower := strings.ToLower(cookie)
		var missing []string
		for _, flag := range []string{"Secure", "HttpOnly", "SameSite"} {
			if !strings.Contains(lower, "; "+strings.ToLower(flag)) && !strings.Contains(lower, ";"+strings.ToLower(flag)) {
				missing = append(missing, flag)
			}
		}
		if len(missing) > 0 {
			c.add("Media", "Cookie sin protecciones", "Unprotected cookie", clean(name)+": "+strings.Join(missing, ", "), "Añade esos atributos a la cookie.", "Add those attributes to the cookie.")
		}
	}
	for _, k := range []string{"server", "x-powered-by"} {
		if strings.ContainsAny(first(k), "0123456789") {
			c.add("Baja", "Anuncia su versión", "Announces its version", k+": "+first(k), "Oculta la versión en la configuración del servidor.", "Hide the version in the server settings.")
		}
	}
	return c.result(""), nil
}

var (
	urlShape    = regexp.MustCompile(`(?i)\bh(?:tt|xx)ps?://[^\s"'<>\)\]]+`)
	ipShape     = regexp.MustCompile(`\b(?:\d{1,3}(?:\.|\[\.\])){3}\d{1,3}\b`)
	mailShape   = regexp.MustCompile(`\b[\w.+-]+@[\w-]+(?:\.[\w-]+)+\b`)
	domainShape = regexp.MustCompile(`(?i)\b(?:[a-z0-9-]+(?:\.|\[\.\]))+(?:com|net|org|io|ru|cn|xyz|top|info|biz|co|pe|es|app|dev|online|site|example|test|invalid)\b`)
	hashShape   = regexp.MustCompile(`\b(?:[a-fA-F0-9]{64}|[a-fA-F0-9]{40}|[a-fA-F0-9]{32})\b`)
)

// defang writes an indicator so it cannot be clicked by accident.
func defang(s string) string {
	s = strings.ReplaceAll(s, "[.]", ".")
	s = strings.Replace(s, "http", "hxxp", 1)
	return strings.ReplaceAll(s, ".", "[.]")
}

// ExtractIndicators lists addresses, domains and hashes found in a text.
func (a *App) ExtractIndicators(input, lang string) (ToolResult, error) {
	if len(input) > maxPaste || strings.TrimSpace(input) == "" {
		return ToolResult{}, errPaste
	}
	c := &checks{lang: lang}
	var out strings.Builder
	group := func(es, en string, found []string, safe func(string) string) {
		seen := map[string]bool{}
		var list []string
		for _, v := range found {
			v = strings.TrimRight(strings.ReplaceAll(v, "[.]", "."), ".,;:")
			if v = safe(v); v != "" && !seen[v] && len(list) < 200 {
				seen[v] = true
				list = append(list, clean(v))
			}
		}
		if len(list) > 0 {
			slices.Sort(list)
			c.list = append(c.list, Check{"Baja", fmt.Sprintf("%s: %d", tr(lang, es, en), len(list)), strings.Join(list, "\n"), ""})
			fmt.Fprintf(&out, "# %s\n%s\n", tr(lang, es, en), strings.Join(list, "\n"))
		}
	}
	urls := urlShape.FindAllString(input, -1)
	group("Direcciones web", "Web addresses", urls, defang)
	group("Direcciones IP", "IP addresses", ipShape.FindAllString(input, -1), func(s string) string {
		if _, e := netip.ParseAddr(s); e != nil {
			return ""
		}
		return defang(s)
	})
	group("Correos", "Email addresses", mailShape.FindAllString(input, -1), func(s string) string { return defang(strings.Replace(s, "@", "[@]", 1)) })
	group("Dominios", "Domains", domainShape.FindAllString(input, -1), func(s string) string { return defang(strings.ToLower(s)) })
	group("Huellas (hash)", "Hashes", hashShape.FindAllString(input, -1), strings.ToLower)
	return c.result(out.String()), nil
}

// InspectToken decodes a JWT on this computer. It does not verify the signature.
func (a *App) InspectToken(input, lang string) (ToolResult, error) {
	input = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(input), "Bearer "))
	parts := strings.Split(input, ".")
	bad := errors.New("Esto no parece un token JWT (tres partes separadas por puntos).")
	if len(input) > 16<<10 || len(parts) != 3 {
		return ToolResult{}, bad
	}
	decode := func(s string) (map[string]any, error) {
		b, e := base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
		var m map[string]any
		if e != nil || json.Unmarshal(b, &m) != nil || m == nil {
			return nil, bad
		}
		return m, nil
	}
	head, e := decode(parts[0])
	if e != nil {
		return ToolResult{}, e
	}
	body, e := decode(parts[1])
	if e != nil {
		return ToolResult{}, e
	}
	c := &checks{lang: lang}
	alg, _ := head["alg"].(string)
	switch {
	case strings.EqualFold(alg, "none") || parts[2] == "":
		c.add("Alta", "Sin firma", "No signature", "alg: "+alg, "Tu servidor debe rechazar tokens sin firma.", "Your server must reject unsigned tokens.")
	case strings.HasPrefix(alg, "HS"):
		c.add("Baja", "Firma con clave compartida", "Shared-key signature", "alg: "+alg, "Usa una clave larga y aleatoria.", "Use a long random key.")
	}
	exp, ok := body["exp"].(float64)
	switch {
	case !ok:
		c.add("Media", "No caduca", "Never expires", "", "Añade exp con una duración corta.", "Add a short exp.")
	case time.Unix(int64(exp), 0).Before(time.Now()):
		c.add("OK", "Ya caducó", "Already expired", time.Unix(int64(exp), 0).UTC().Format(time.RFC3339), "", "")
	case time.Until(time.Unix(int64(exp), 0)) > 30*24*time.Hour:
		c.add("Media", "Dura más de 30 días", "Lasts more than 30 days", time.Unix(int64(exp), 0).UTC().Format(time.RFC3339), "Acorta la duración.", "Shorten it.")
	}
	for k := range body {
		if l := strings.ToLower(k); strings.Contains(l, "password") || strings.Contains(l, "secret") || l == "pin" || strings.Contains(l, "card") {
			c.add("Alta", "Dato sensible dentro del token", "Sensitive data inside the token", k, "Cualquiera que tenga el token puede leerlo. Quítalo.", "Anyone holding the token can read it. Remove it.")
		}
	}
	text, _ := json.MarshalIndent(map[string]any{"header": head, "payload": body}, "", "  ")
	out := c.result(string(text))
	out.Summary += tr(lang, ". La firma no se verificó.", ". The signature was not verified.")
	return out, nil
}

func domainOf(address string) string {
	_, d, _ := strings.Cut(address, "@")
	return strings.ToLower(d)
}

// CheckMailHeaders reads the headers of a suspicious message.
func (a *App) CheckMailHeaders(input, lang string) (ToolResult, error) {
	if len(input) > maxPaste {
		return ToolResult{}, errPaste
	}
	m, e := mail.ReadMessage(strings.NewReader(strings.TrimLeft(strings.ReplaceAll(input, "\r\n", "\n"), " \n\t") + "\n\n"))
	if e != nil || m.Header.Get("From") == "" {
		return ToolResult{}, errors.New("No encontré las cabeceras. Copia el mensaje original completo, incluida la línea From.")
	}
	h, c := m.Header, &checks{lang: lang}
	address := func(k string) string {
		if list, e := h.AddressList(k); e == nil && len(list) > 0 {
			return list[0].Address
		}
		return ""
	}
	from := address("From")
	for _, k := range []string{"Reply-To", "Return-Path"} {
		if other := address(k); other != "" && from != "" && domainOf(other) != domainOf(from) {
			c.add("Media", "Las respuestas van a otro dominio ("+k+")", "Replies go to another domain ("+k+")", from+" → "+other, "No respondas sin confirmar por otro canal.", "Do not reply before confirming another way.")
		}
	}
	auth := strings.ToLower(strings.Join(h["Authentication-Results"], " "))
	for _, check := range []string{"spf", "dkim", "dmarc"} {
		name := strings.ToUpper(check)
		switch {
		case strings.Contains(auth, check+"=pass"):
			c.add("OK", name+" correcto", name+" passed", "", "", "")
		case strings.Contains(auth, check+"=fail") || strings.Contains(auth, check+"=softfail"):
			c.add("Alta", name+" falló", name+" failed", "", "El remitente puede estar suplantado. No abras enlaces ni adjuntos.", "The sender may be forged. Do not open links or attachments.")
		default:
			c.add("Baja", name+" sin resultado", name+" not reported", "", "Sin ese dato no se puede confirmar el remitente.", "Without it the sender cannot be confirmed.")
		}
	}
	if strings.Contains(strings.ToLower(h.Get("From")), "xn--") || strings.Contains(domainOf(from), "xn--") {
		c.add("Alta", "Dominio con letras que imitan a otras", "Look-alike letters in the domain", from, "Verifica el dominio letra por letra.", "Check the domain letter by letter.")
	}
	out := c.result("")
	out.Summary += tr(lang, ". Solo se leen las cabeceras; un resultado correcto no hace seguro el contenido.", ". Only headers are read; a pass does not make the content safe.")
	return out, nil
}

// File integrity: remember what a folder looked like, then see what changed.

const (
	maxSnapshotFiles = 20000
	maxSnapshotBytes = 512 << 20
)

type folderPrint struct {
	Folder, When string
	Files        map[string]string
	Skipped      int
}
type Integrity struct {
	Folder, Before, After   string
	Total, Skipped          int
	First                   bool
	Added, Changed, Removed []string
}

func takeSnapshot(dir string) (folderPrint, error) {
	s := folderPrint{Folder: dir, When: time.Now().UTC().Format("2006-01-02 15:04:05") + " UTC", Files: map[string]string{}}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return s, errors.New("No se pudo abrir la carpeta.")
	}
	defer root.Close()
	total := int64(0)
	e = fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			s.Skipped++
			return nil
		}
		if d.IsDir() {
			// Git objects change on every commit; hooks and config stay included.
			if name == ".git/objects" || name == ".git/logs" || d.Name() == "node_modules" {
				s.Skipped++
				return fs.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil || !info.Mode().IsRegular() {
			s.Skipped++
			return nil
		}
		if len(s.Files) >= maxSnapshotFiles || total+info.Size() > maxSnapshotBytes {
			return errors.New("La carpeta es demasiado grande. Elige una subcarpeta.")
		}
		total += info.Size()
		f, err := root.Open(name)
		if err != nil {
			s.Skipped++
			return nil
		}
		defer f.Close()
		h := sha256.New()
		if _, err = io.Copy(h, io.LimitReader(f, maxSnapshotBytes)); err != nil {
			s.Skipped++
			return nil
		}
		s.Files[name] = hex.EncodeToString(h.Sum(nil))
		return nil
	})
	return s, e
}

// snapshotDir compares with the stored snapshot; save replaces it.
func (a *App) snapshotDir(dir string, save bool) (Integrity, error) {
	now, e := takeSnapshot(dir)
	if e != nil {
		return Integrity{}, e
	}
	base, e := a.store.configDir()
	if e != nil {
		return Integrity{}, errors.New("No se pudo guardar la foto.")
	}
	key := sha256.Sum256([]byte(filepath.Clean(dir)))
	file := filepath.Join(base, "snapshots", hex.EncodeToString(key[:16])+".json")
	out := Integrity{Folder: clean(filepath.Base(dir)), After: now.When, Total: len(now.Files), Skipped: now.Skipped, Added: []string{}, Changed: []string{}, Removed: []string{}}
	var old folderPrint
	blob, e := os.ReadFile(file)
	if e != nil || json.Unmarshal(blob, &old) != nil {
		out.First, save = true, true
	} else {
		out.Before = old.When
		for name, sum := range now.Files {
			if was, ok := old.Files[name]; !ok {
				out.Added = append(out.Added, clean(name))
			} else if was != sum {
				out.Changed = append(out.Changed, clean(name))
			}
		}
		for name := range old.Files {
			if _, ok := now.Files[name]; !ok {
				out.Removed = append(out.Removed, clean(name))
			}
		}
		for _, list := range [][]string{out.Added, out.Changed, out.Removed} {
			slices.Sort(list)
		}
	}
	if save {
		blob, e = json.Marshal(now)
		if e != nil || os.MkdirAll(filepath.Dir(file), 0700) != nil || os.WriteFile(file, blob, 0600) != nil {
			return out, errors.New("No se pudo guardar la foto.")
		}
	}
	return out, nil
}

// CheckIntegrity asks for a folder and compares it with its last snapshot.
func (a *App) CheckIntegrity(lang string) (Integrity, error) {
	dir, e := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: tr(lang, "Carpeta a vigilar", "Folder to watch")})
	if e != nil {
		return Integrity{}, errors.New("No se pudo abrir el selector.")
	}
	if dir == "" {
		return Integrity{}, nil
	}
	a.mu.Lock()
	a.watched = dir
	a.mu.Unlock()
	return a.snapshotDir(dir, false)
}

// SaveSnapshot accepts the current state of the last checked folder as good.
func (a *App) SaveSnapshot() (Integrity, error) {
	a.mu.Lock()
	dir := a.watched
	a.mu.Unlock()
	if dir == "" {
		return Integrity{}, errors.New("Elige primero una carpeta.")
	}
	return a.snapshotDir(dir, true)
}
