package main

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func githubFixture(t *testing.T, files ...string) string {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range files {
		w, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = io.WriteString(w, "API_KEY=synthetic-value"); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.String()
}

const githubExample = "https://github.com/example/demo"
const githubRedirect = "https://codeload.github.com/Example/Demo/legacy.zip/refs/heads/main"

func githubLocation(dest string) *http.Response {
	r := response(http.StatusFound, "")
	r.Header = http.Header{"Location": {dest}}
	return r
}

func TestGitHubArchive(t *testing.T) {
	a := testApp(t)
	a.ctx = context.Background()
	var prev Project
	for _, wrapper := range []string{"example-demo-1234567", "example-demo-2345678"} {
		calls := 0
		p, e := a.importGitHub(githubExample+".git/", "es", transport(func(req *http.Request) (*http.Response, error) {
			calls++
			if req.Method != "GET" || req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" {
				t.Fatal("unexpected credentials or method")
			}
			switch req.URL.String() {
			case "https://api.github.com/repos/example/demo/zipball":
				return githubLocation(githubRedirect), nil
			case githubRedirect:
				return response(200, githubFixture(t, wrapper+"/config/file.txt")), nil
			default:
				t.Fatal("unexpected destination")
				return nil, nil
			}
		}))
		if e != nil || p.Key == 0 || calls != 2 || !p.Review.Archive || p.Review.Name != "example/demo" || len(p.Review.Findings) != 1 || p.Review.Findings[0].File != "config/file.txt" {
			t.Fatal(p, e)
		}
		if prev.Key != 0 {
			d, e := a.Compare(prev.Key, p.Key)
			if e != nil || d.Persistent != 1 {
				t.Fatal(d, e)
			}
		}
		prev = p
	}
}

func TestGitHubRejectUnsafeRequests(t *testing.T) {
	a := testApp(t)
	a.ctx = context.Background()
	for _, url := range []string{"https://notgithub.com/example/demo", "http://github.com/example/demo", "https://secret@github.com/example/demo", "https://github.com:443/example/demo", "https://github.com/foo/..", githubExample + "?secret", githubExample + "#secret", githubExample + "/tree/main", githubExample + "%2fsecret"} {
		if _, e := a.importGitHub(url, "en", transport(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected request"); return nil, nil })); e == nil || strings.Contains(e.Error(), "secret") {
			t.Fatal("invalid URL accepted or echoed")
		}
	}
	for _, dest := range []string{"https://localhost/secret", "https://codeload.github.com.evil.invalid/example/demo/zip/main", "http://codeload.github.com/example/demo/zip/main", "https://codeload.github.com/example/other/zip/main", "https://codeload.github.com:8080/example/demo/zip/main", githubRedirect + "?secret", githubRedirect + "/../secret", githubRedirect} {
		calls := 0
		_, e := a.importGitHub(githubExample, "en", transport(func(*http.Request) (*http.Response, error) { calls++; return githubLocation(dest), nil }))
		if e == nil || strings.Contains(e.Error(), "secret") || calls > 2 || dest != githubRedirect && calls != 1 {
			t.Fatal("unexpected redirect", calls, dest)
		}
	}
}
func TestGitHubArchiveFailure(t *testing.T) {
	a := testApp(t)
	a.ctx = context.Background()
	large := response(200, "")
	large.ContentLength = 64<<20 + 1
	for _, resp := range []*http.Response{large, response(200, "invalid"), response(404, "private"), response(429, "rate"), response(200, githubFixture(t, "x/a", "y/b")), response(200, githubFixture(t, "a"))} {
		calls := 0
		_, e := a.importGitHub(githubExample, "en", transport(func(*http.Request) (*http.Response, error) { calls++; return resp, nil }))
		if e == nil || calls != 1 || a.next != 0 {
			t.Fatal("unexpected retry or retained project")
		}
	}
}
