package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
)

// Parse a public repository identifier, never a user-selected HTTP destination.
var githubURL = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9][A-Za-z0-9-]{0,38})/([A-Za-z0-9_.-]{1,104})/?$`)

func (a *App) ImportGitHub(raw, lang string) (Project, error) {
	return a.importGitHub(raw, lang, nil)
}

func (a *App) importGitHub(raw, lang string, rt http.RoundTripper) (Project, error) {
	done := a.track("github")
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	a.mu.Lock()
	a.stopImport = cancel
	a.mu.Unlock()
	a.progress("validate", 0)
	p, err := a.fetchGitHub(ctx, raw, lang, rt)
	a.mu.Lock()
	a.stopImport = nil
	a.mu.Unlock()
	if err == nil {
		a.setOrigin(p.Key, "github", strings.TrimSpace(raw))
	}
	o := reviewed(p, err)
	if err != nil && ctx.Err() != nil {
		o.canceled = true
		err = errors.New(tr(lang, "Importación cancelada.", "Import canceled."))
	}
	done(o)
	return p, err
}

func (a *App) fetchGitHub(ctx context.Context, raw, lang string, rt http.RoundTripper) (Project, error) {
	invalid := errors.New(tr(lang, "Usa https://github.com/usuario/repositorio sin claves ni parámetros.", "Use https://github.com/owner/repository without credentials or parameters."))
	m := githubURL.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return Project{}, invalid
	}
	repo := strings.TrimSuffix(m[2], ".git")
	if repo == "" || repo == "." || repo == ".." || len(repo) > 100 {
		return Project{}, invalid
	}
	name := m[1] + "/" + repo
	failure := errors.New(tr(lang, "No se pudo descargar el repositorio público. Comprueba la conexión o abre la carpeta local.", "Could not download the public repository. Check your connection or open a local folder."))
	client := http.Client{
		Timeout: 60 * time.Second, Transport: rt,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			u := next.URL
			// net/http resolves dot segments before invoking CheckRedirect.
			if next.Response == nil || next.Response.StatusCode != http.StatusFound || next.Response.Header.Get("Location") != u.String() {
				return failure
			}
			if len(via) != 1 || u.Scheme != "https" || u.Host != "codeload.github.com" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(u.Path, "\\") || path.Clean(u.Path) != u.Path {
				return failure
			}
			parts := strings.SplitN(strings.TrimPrefix(u.Path, "/"), "/", 4)
			if len(parts) != 4 || !strings.EqualFold(parts[0]+"/"+parts[1], name) || (parts[2] != "legacy.zip" && parts[2] != "zip") {
				return failure
			}
			return nil
		},
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+name+"/zipball", nil)
	if e != nil {
		return Project{}, failure
	}
	req.Header.Set("User-Agent", "ArrozTex-Desktop")
	req.Header.Set("Accept", "application/vnd.github+json")
	a.progress("download", 0)
	resp, e := client.Do(req)
	if e != nil {
		return Project{}, failure
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return Project{}, errors.New(tr(lang, "Comprueba que el repositorio exista, sea público y tenga archivos. Para repositorios privados abre una carpeta local.", "Check that the repository exists, is public and has files. For private repositories open a local folder."))
	case http.StatusForbidden, http.StatusTooManyRequests:
		return Project{}, errors.New(tr(lang, "GitHub limitó el acceso. Inténtalo más tarde o abre la carpeta local.", "GitHub restricted access. Try later or open a local folder."))
	default:
		return Project{}, failure
	}
	const limit = 64 << 20
	large := errors.New(tr(lang, "La descarga supera los 64 MiB. Abre una carpeta más pequeña.", "The download exceeds 64 MiB. Open a smaller folder."))
	if resp.ContentLength > limit {
		return Project{}, large
	}
	data, e := io.ReadAll(io.LimitReader(&counted{r: resp.Body, report: a.progress}, limit+1))
	if e != nil {
		return Project{}, failure
	}
	if len(data) > limit {
		return Project{}, large
	}
	a.progress("inspect", int64(len(data)))
	r, e := inspectArchive(fresh(name), bytes.NewReader(data), int64(len(data)), true)
	if e != nil {
		return Project{}, errors.New(tr(lang, "La copia de GitHub no contiene texto compatible o supera los límites del ZIP.", "The GitHub archive has no supported text or exceeds ZIP limits."))
	}
	if ctx.Err() != nil {
		return Project{}, failure
	}
	return a.keep(r), nil
}

// counted reports download progress at most once per 256 KiB.
type counted struct {
	r           io.Reader
	total, last int64
	report      func(string, int64)
}

func (c *counted) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.total += int64(n)
	if c.total-c.last >= 256<<10 {
		c.last = c.total
		c.report("download", c.total)
	}
	return n, err
}
