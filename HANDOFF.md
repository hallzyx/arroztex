# ArrozTex maintainer handoff

**Current checkpoint** · 1.6.0, see [notes](docs/1.6.md) and [information architecture](docs/information-architecture.md). Direction from the owner: ArrozTex is a defensive workbench (find, respond, fix, verify), not a coding harness; it should pair with the person's own agent. The owner asks that every change is walked as a first-time user and checked against Nielsen's heuristics. Older context: Read [issue #7](https://github.com/hallzyx/arroztex/issues/7), [candidate notes](docs/1.1.md) and the [first review](docs/start.md). The owner successfully installed 1.0 and reported difficulty starting a real review because Atlas opened automatically. Keep Atlas optional. Prioritize Windows 10 and a first-time user with a software background.

| Commit | Change |
| --- | --- |
| d0e4dd0 | Pinned 1.0 upgrade baseline |
| 41535cb | Bounded local folder reader and credential-free public GitHub import |
| e234ead | Source launcher, optional practice and Obsidian |
| 4e583d7 | Four-column board driven by the three existing supervised stages |
| 7e9ae27 | 1.1.0 native build, layout tests and public-source check |

**Next work** · 13.6 and 12.9b. Older items: 11.6 and 11.7 in [the roadmap](ROADMAP.md). Reproduce with synthetic sources in an ordinary account. Confirm both desktop pickers and language switching. Preserve the local-first boundary. Folder access comes from the native dialog only. GitHub requests accept only public repository URLs and one validated codeload redirect. No shell commands. The board derives status from the workflow and manual evidence. Changing stages while waiting cancels the wait. Verify late responses stay discarded.

**Release trust** · [Issue #6](https://github.com/hallzyx/arroztex/issues/6) remains open. [Client procedures](docs/acceptance.md) and [signing](docs/code-signing.md) still apply to the latest candidate with updated version numbers. No verified publisher, signed release or paid model test. Never request secrets in chat. Keep experimental work separate from stable release approval.

## Resume without chat history

1. Fetch `origin/main`. Inspect `git status -sb` and `git log -12 --oneline origin/main`. Preserve any uncommitted work. Fast-forward a clean checkout. Never force push.
2. Read [README](README.md), the [roadmap](ROADMAP.md) and the active issue. Check for an existing branch or PR. Coordinate ownership before two contributors edit the same milestone.
3. Run the baseline commands below. Use synthetic fixtures and a mock provider. No account secrets are required. Record pre-existing failures separately.
4. Implement one numbered milestone. Update its checklist and add regression tests. Use an English Conventional Commit, push immediately and verify that the remote branch contains the commit. If main moved, reconcile changes before continuing. On protected branches, push a topic branch and open a PR.
5. Before handing over, record branch, verified SHA, completed tests, remaining risks and the first unfinished task. Mark a release ready only after checking both packages. Do not rely on a local working directory existing next time.

## Product and boundaries

ArrozTex is an independent desktop privacy review tool by ArrozTek. Prioritize Windows 10 x64, then Windows 11 and Debian-compatible Linux amd64. Keep the Go and Wails desktop workflow, embedded UI, English repository documentation and Spanish/English interface. No Docker, GPU or external database service required. Blood remains an optional separate experiment.

The user chooses local copies. The reviewer never executes input, follows embedded links or launches scans. Files stay untouched unless the person approves one specific change (see 1.4). Model calls are opt-in and based on counts and trusted labels. Treat imports, paths, notes, database rows and model output as untrusted. Escape text in the UI. Keep private fields out of reports and AI. Preserve the distinction between reviewed, absent and verified. Product authorship does not establish Windows publisher trust.

**1.6 additions** · `bridge.go` is the only surface another agent reaches: keep its MCP tools read-only, without path arguments, and never put log lines or file contents in the package or tool results.

**1.5 additions** · `incident.go` and `tools.go` work offline on pasted text, a chosen log or folder. They never run commands, block addresses or open connections; containment is text for the person. Only parsed IP addresses may enter a command string. Keep offensive features (active scanning, exploitation) out.

**1.4 additions** · The owner asked for the agent to edit files. `edits.go` holds proposals; only `ApplyEdit`, called from the Apply button, writes. Never add automatic apply, command execution or a write path outside the loaded folder. A remembered provider key lives only in Windows Credential Manager.

**1.3 additions** · Projects store the location their code came from in `sessions.sqlite3`; it is never sent or written to reports. Session results keep model text as unverified until the person decides.

**1.2 additions** · The session agent may read a masked copy of the open review, and each result is shown before it is sent. Plan requests add only the typed goal and scope. Dictation starts one fixed, bundled program with a temporary WAV file and no shell. The voice model is downloaded only on request and verified by SHA-256.

## Orientation and checks

- `main.go` embeds `ui/`. Go methods on `App` become callable through the desktop bridge. Update the relevant mock in `tests/` with every new UI call.
- `review.go` reads bounded local inputs. `compare.go` matches by rule and path identity. `har.go` reconstructs synthetic copies. `assistant.go` regenerates the preview and validates the destination. `app.go` owns the session and Markdown export.
- Use the Go version in `go.mod`. On Linux install GTK 3 and WebKitGTK 4.1 development headers. The optional DOM tests use Node 24 and jsdom 31.3.0. See README for complete build instructions.

```sh
go mod verify
go test -race -count=1 -tags webkit2_41 ./...
go vet -tags webkit2_41 ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -tags production ./...
node tests/start.cjs
node tests/ui.cjs
node tests/workflow.cjs
node tests/redact.cjs
node tests/inventory.cjs
node tests/packs.cjs
node tests/sessions.cjs
node tests/defense.cjs
sh tools/notices.sh
sh tools/check-history.sh
python3 tools/measure.py
# Requires Chrome and Playwright 1.56.0
python3 tools/check-layout.py
```

For releases update the README, notices, UI, HAR creator, NSIS, PowerShell, Windows manifest and version resources, and Linux package together. Extract packages, compare binaries, verify SHA-256 and test install, upgrade and removal on clean systems when available. Report unsigned artifacts explicitly. Never commit keys, real captures, private databases or installers.

## Open checks

Windows 10 and 11 installation, an authenticated Vercel Token Pass request and signing with a validated certificate require separate environments. A cross-build, a mocked HTTP exchange and a signing script cannot validate these operations.
