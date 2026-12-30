# ArrozTex maintainer handoff

**Current checkpoint** · 1.0.0 candidate on main, stable approval pending. Resume **10.3** in [issue #6](https://github.com/hallzyx/arroztex/issues/6) with [the client matrix](docs/acceptance.md). Read [the candidate results](docs/1.0.md), [roadmap](ROADMAP.md) and [publisher policy](docs/code-signing.md).

| Commit | Change |
| --- | --- |
| `822e25e` | Pinned 0.9 build used for upgrade and rollback |
| `b7f311c` | Forward-format guards and backward compatibility tests |
| `1bc71c0` | Onboarding, bilingual help, support and first-review regression test |
| `fc3d5b0` | Vercel request limit and offline provider test |
| `d0e4dd0` | 1.0.0 package inputs and native screenshot automation |

**First unfinished task** · Start with a disposable Windows 10 x64 account. Record OS build, WebView2, language and scaling. Use the approved test package and [first review](docs/start.md). Do not override a block. Record it and continue independent checks. Repeat in Windows 11 and an interactive Linux session. Keep results separate from hosted CI. If the CI artifacts have expired, rebuild from the exact build SHA in the candidate notes. Record fresh digests and repeat native tests before using new packages.

**External dependencies** · Keep 10.4 open until an owner-authorized synthetic request with a provider budget. Keep 10.5 open until the issuer approves the publisher and all three Windows signatures verify. Never request secrets in chat or commit credentials. ArrozTek is the product author. For 10.6 wait for owner approval of the precise release before tagging or distributing stable packages.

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
node tests/inventory.cjs
node tests/packs.cjs
sh tools/notices.sh
sh tools/check-history.sh
python3 tools/measure.py
# Requires Chrome and Playwright 1.56.0
python3 tools/check-layout.py
```

For releases update the README, notices, UI, HAR creator, NSIS, PowerShell, Windows manifest and version resources, and Linux package together. Extract packages, compare binaries, verify SHA-256 and test install, upgrade and removal on clean systems when available. Report unsigned artifacts explicitly. Never commit keys, real captures, private databases or installers.

## Open checks

Windows 10 and 11 installation, an authenticated Vercel Token Pass request and signing with a validated certificate require separate environments. A cross-build, a mocked HTTP exchange and a signing script cannot validate these operations.
