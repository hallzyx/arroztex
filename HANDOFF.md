# ArrozTex maintainer handoff

**Current checkpoint** · 0.6.0 complete on main. Start **07.1** in [issue #3](https://github.com/hallzyx/arroztex/issues/3). Review the [roadmap](ROADMAP.md) before choosing fixtures.

## Last completed milestones

| Commit | Change |
| --- | --- |
| `c6a1c5d` | 0.5 supervised AI workflows and local evidence |
| `8d14dd2` | Deterministic, versioned field replacement for text and JSON |
| `37b1729` | Bilingual masked preview and rejection |
| `358972f` | Single-use approval, native destination picker and exclusive creation |
| `eeae9bb` | Output identity, read-back, before/after review and manual evidence |

Find the 0.6 release SHA with `git log -1 --format=%H --grep='^chore(release): prepare ArrozTex 0.6.0' origin/main`. Confirm the verified commits in [issue #2](https://github.com/hallzyx/arroztex/issues/2).

**Start 07.1 here** · Document a small supported subset of CycloneDX JSON. Create a pure Go parser and synthetic fixtures in new inventory files. Begin with a root component, two dependencies and one dangling reference. Decide and test explicit limits before parsing larger fixtures. Preserve duplicate IDs as ambiguous, report omissions and reject unsupported versions clearly. Use `imports.go` for bounded input patterns. Keep inventories separate from rule findings and keep them in memory. Start without a desktop bridge. In 07.2 handle graph traversal, then add a separate local file picker and view in 07.3. Do not resolve links, download schemas or packages, run commands or send inventory data to providers.

**0.6 boundaries** · `redact.go` owns the fixed fields, byte ranges and versioned digests. `redact_desktop.go` owns native selection and the in-memory draft. `copy_save.go` consumes approvals before the dialog and uses exclusive creation. `copy_verify.go` reopens the file and creates a randomly paired review only on success. `ui/redact.js` handles masked previews and notes. No changes to model tools or automatic file edits. Unmatched content may still be sensitive.

**Compatibility** · The SQLite schema and snapshot version stay at 1. New optional fields store a random copy pair ID, count and user-authored note. Older snapshots decode with zero values. `plan.go`, `stages.go` and `workflow.go` own guided review. Retain the separate approval, cancellation and request limits. Never serialize notes, file content or project names into a provider request.

**0.6 verification** · Go race tests, module verification, vet for Linux and Windows, three mocked desktop suites, Linux build and Windows cross-build. Extract and compare packaged files with the build outputs. Native installation, authenticated provider use and trusted Windows signing remain open checks.

## Resume without chat history

1. Fetch `origin/main`. Inspect `git status -sb` and `git log -12 --oneline origin/main`. Preserve any uncommitted work. Fast-forward a clean checkout. Never force push.
2. Read [README](README.md), the [roadmap](ROADMAP.md) and the active issue. Check for an existing branch or PR. Coordinate ownership before two contributors edit the same milestone.
3. Run the baseline commands below. Use synthetic fixtures and a mock provider. No account secrets are required. Record pre-existing failures separately.
4. Implement one numbered milestone. Update its checklist and add regression tests. Use an English Conventional Commit, push immediately and verify that the remote branch contains the commit. If main moved, reconcile changes before continuing. On protected branches, push a topic branch and open a PR.
5. Before handing over, record branch, verified SHA, completed tests, remaining risks and the first unfinished task. Mark a release ready only after checking both packages. Do not rely on a local working directory existing next time.

## Product and boundaries

ArrozTex is an independent desktop privacy review tool by ArrozTek. Prioritize Windows 10 x64, then Windows 11 and Debian-compatible Linux amd64. Keep the Go and Wails desktop workflow, embedded UI, English repository documentation and Spanish/English interface. No Docker, GPU or external database service required. Blood remains an optional separate experiment.

The user chooses local copies. The reviewer never executes input, follows embedded links or launches scans. Model calls are opt-in and based on counts and trusted labels. Treat imports, paths, notes, database rows and model output as untrusted. Escape text in the UI. Keep private fields out of reports and AI. Preserve the distinction between reviewed, absent and verified. Product authorship does not establish Windows publisher trust.

## Orientation and checks

- `main.go` embeds `ui/`. Go methods on `App` become callable through the desktop bridge. Update the relevant mock in `tests/` with every new UI call.
- `review.go` reads bounded local inputs. `compare.go` matches by rule and path identity. `har.go` reconstructs synthetic copies. `assistant.go` regenerates the preview and validates the destination. `app.go` owns the session and Markdown export.
- Use the Go version in `go.mod`. On Linux install GTK 3 and WebKitGTK 4.1 development headers. The optional DOM tests use Node 24 and jsdom 31.3.0. See README for complete build instructions.

```sh
go mod verify
go test -race -count=1 -tags webkit2_41 ./...
go vet -tags webkit2_41 ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -tags production ./...
node tests/ui.cjs
node tests/workflow.cjs
node tests/redact.cjs
```

For releases update the README, notices, UI, HAR creator, NSIS, PowerShell, Windows manifest and version resources, and Linux package together. Extract packages, compare binaries, verify SHA-256 and test install, upgrade and removal on clean systems when available. Report unsigned artifacts explicitly. Never commit keys, real captures, private databases or installers.

## Open checks

Windows installation, an authenticated Vercel Token Pass request and signing with a validated certificate require separate environments. A cross-build, a mocked HTTP exchange and a signing script cannot validate these operations.
