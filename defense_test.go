package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A synthetic attack with documentation addresses.
func syntheticAttack() string {
	var b strings.Builder
	at := time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC)
	web := func(ip, method, path string, status int, agent string) {
		fmt.Fprintf(&b, "%s - - [%s] \"%s %s HTTP/1.1\" %d 100 \"-\" \"%s\"\n", ip, at.Format("02/Jan/2006:15:04:05 -0700"), method, path, status, agent)
		at = at.Add(time.Second)
	}
	for i := range 45 {
		web("203.0.113.9", "GET", fmt.Sprintf("/probe%d", i), 404, "x")
	}
	web("203.0.113.9", "GET", "/.env?token=Synthetic-Value-123456", 200, "x")
	web("203.0.113.9", "GET", "/items?q=1%27%20or%20%271%27%3D%271", 200, "x")
	for range 12 {
		web("198.51.100.4", "POST", "/login", 401, "x")
	}
	web("198.51.100.4", "POST", "/login", 302, "x")
	web("10.0.0.5", "GET", "/phpmyadmin", 404, "nikto")
	web("192.0.2.1", "GET", "/", 200, "browser")
	web("$(reboot)", "GET", "/.env", 200, "x")
	b.WriteString("garbage\n")
	return b.String()
}

func TestIncidentFindsAttackAndOnlyPrintsSafeCommands(t *testing.T) {
	i, e := analyzeLog(strings.NewReader(syntheticAttack()), "access.log", "es")
	if e != nil || i.Skipped != 1 || i.Others != 1 {
		t.Fatal(e, i.Skipped, i.Others)
	}
	got := map[string]string{}
	for _, s := range i.Sources {
		for _, v := range s.Signals {
			got[s.Address] += v.ID + " "
		}
	}
	for ip, ids := range map[string][]string{"203.0.113.9": {"Q02", "Q03", "Q08"}, "198.51.100.4": {"Q01", "Q04"}, "10.0.0.5": {"Q07"}} {
		for _, id := range ids {
			if !strings.Contains(got[ip], id) {
				t.Fatal(ip, got[ip], id)
			}
		}
	}
	commands := ""
	for _, s := range i.Plan {
		commands += s.Command + "\n"
	}
	report := incidentReport(i, "es")
	if !strings.Contains(commands, "deny from 203.0.113.9") || strings.Contains(commands, "reboot") || strings.Contains(commands, "10.0.0.5") {
		t.Fatal(commands)
	}
	if strings.Contains(report, "Synthetic-Value-123456") {
		t.Fatal("log secret in report")
	}
}

func TestIncidentReadsSSHAndJSON(t *testing.T) {
	var b strings.Builder
	for i := range 11 {
		fmt.Fprintf(&b, "Jan 10 09:00:%02d host sshd[1]: Failed password for invalid user admin from 203.0.113.7 port 1 ssh2\n", i)
	}
	b.WriteString("Jan 10 09:01:00 host sshd[1]: Accepted password for admin from 203.0.113.7 port 1 ssh2\n")
	b.WriteString(`{"ip":"198.51.100.8","time":"2026-01-10T09:00:00Z","method":"GET","path":"/.git/config","status":200}` + "\n")
	i, e := analyzeLog(strings.NewReader(b.String()), "auth.log", "en")
	if e != nil || len(i.Sources) != 2 || i.Sources[0].Level != "Alta" {
		t.Fatal(e, i.Sources)
	}
	if _, e = analyzeLog(strings.NewReader("hello\nworld"), "x", "en"); e != errLog {
		t.Fatal(e)
	}
}

func TestSmallTools(t *testing.T) {
	a := &App{store: storage{dir: t.TempDir()}}
	r, e := a.CheckHeaders("HTTP/1.1 200 OK\nServer: nginx/1.2\nSet-Cookie: sid=1; Path=/\nAccess-Control-Allow-Origin: *", "es")
	if e != nil || !strings.HasPrefix(r.Summary, "8 ") {
		t.Fatal(e, r.Summary, r.Checks)
	}
	r, e = a.ExtractIndicators("see http://bad.example.test/x from 203.0.113.9 mail a@bad.example.test", "en")
	if e != nil || !strings.Contains(r.Output, "hxxp://bad[.]example[.]test/x") || strings.Contains(r.Output, "203.0.113.9") {
		t.Fatal(e, r.Output)
	}
	// {"alg":"none"} . {"password":"x"}
	r, e = a.InspectToken("eyJhbGciOiJub25lIn0.eyJwYXNzd29yZCI6IngifQ.", "es")
	if e != nil || r.Checks[0].Level != "Alta" || len(r.Checks) != 3 {
		t.Fatal(e, r.Checks)
	}
	r, e = a.CheckMailHeaders("From: Bank <help@bank.example>\nReply-To: x@other.example\nAuthentication-Results: mx; spf=fail; dkim=pass", "es")
	if e != nil || r.Checks[0].Level != "Alta" {
		t.Fatal(e, r.Checks)
	}
	for _, bad := range []func() error{
		func() error { _, e := a.CheckHeaders("nothing here", "es"); return e },
		func() error { _, e := a.InspectToken("abc", "es"); return e },
		func() error { _, e := a.CheckMailHeaders("hello", "es"); return e },
	} {
		if bad() == nil {
			t.Fatal("accepted")
		}
	}
}

func TestIntegrityReportsChangesUntilAccepted(t *testing.T) {
	a := &App{store: storage{dir: t.TempDir()}}
	dir := t.TempDir()
	write := func(name, text string) { os.WriteFile(filepath.Join(dir, name), []byte(text), 0600) }
	write("a.txt", "1")
	write("b.txt", "1")
	first, e := a.snapshotDir(dir, false)
	if e != nil || !first.First || first.Total != 2 {
		t.Fatal(e, first)
	}
	write("a.txt", "2")
	write("shell.php", "x")
	os.Remove(filepath.Join(dir, "b.txt"))
	for range 2 {
		d, e := a.snapshotDir(dir, false)
		if e != nil || fmt.Sprint(d.Added, d.Changed, d.Removed) != "[shell.php] [a.txt] [b.txt]" {
			t.Fatal(e, d)
		}
	}
	a.watched = dir
	a.SaveSnapshot()
	if d, _ := a.snapshotDir(dir, false); len(d.Added)+len(d.Changed)+len(d.Removed) != 0 {
		t.Fatal(d)
	}
}

func TestNewRules(t *testing.T) {
	for id, line := range map[string]string{
		"S03": "-----BEGIN RSA PRIVATE KEY-----", "S04": "k = AKIAABCDEFGHIJKLMNOP", "T01": "requests.get(u, verify=False)",
		"C01": "    privileged: true", "W01": "DEBUG = True", "W02": "app.use(cors())", "G01": "  pull_request_target:",
	} {
		r := fresh("t")
		r.scan("f.txt", []byte(line))
		found := false
		for _, f := range r.Findings {
			found = found || f.ID == id
		}
		if !found {
			t.Error(id, "missed", line)
		}
		r.source = nil
	}
}
