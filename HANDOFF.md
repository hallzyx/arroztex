# ArrozTex maintainer handoff

**Current checkpoint** · 0.4.0 complete on main. Start [issue #1](https://github.com/hallzyx/arroztex/issues/1) with **05.1** in [docs/0.5.md](docs/0.5.md). Read [ROADMAP.md](ROADMAP.md) for the longer plan.

## Last completed milestones

| Commit | Change |
| --- | --- |
| `408ddaf` | SQLite and migration tests |
| `7d8f825` | Project management |
| `f197f65` | Explicit saves and restored comparison baselines |
| `000330c` | Notes, states and local priority overrides |
| `4eb1227` | Offline report import and synthetic examples |
| `6af330f` | Interactive progress and coverage chart |
| `5eb9078` | Single active deletion confirmation |

Locate the release checkpoint with `git log -1 --format=%H --grep='^chore(release): prepare ArrozTex 0.4.0' origin/main`. The working tree is disposable. Commit each tested step and confirm its remote SHA.

**Start 05.1 here** · Add a pure Go plan type and tests using `sample()` and `sampleVersion(true)`. Reuse counts from `compare.go` and the trusted catalog in `imports.go`. Do not serialize the full Report, ReviewMeta or Restored types into model requests. Preserve the existing single-request assistant until the new workflow has its own tests. Keep the SQLite schema at version 1 unless a tested migration is needed.

**0.4 checks** · Go tests, module verification, Linux and Windows vet, mock DOM flows, Linux build and Windows cross-build. Package checks compare extracted files with compiled binaries. The project storage tests use temporary directories. The demo has seven original signals and the comparison has one new, three persistent and four absent. Browser tests use a mocked Wails bridge. Native desktop, signing and live billing checks remain open.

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

- `main.go` embeds `ui/`. Go methods on `App` become callable through the desktop bridge. Update the mock in `tests/ui.cjs` with every new UI call.
- `review.go` reads bounded local inputs. `compare.go` matches by rule and path identity. `har.go` reconstructs synthetic copies. `assistant.go` regenerates the preview and validates the destination. `app.go` owns the session and Markdown export.
- Use the Go version in `go.mod`. On Linux install GTK 3 and WebKitGTK 4.1 development headers. The optional DOM tests use Node 24 and jsdom 31.3.0. See README for complete build instructions.

```sh
go mod verify
go test -count=1 -tags webkit2_41 ./...
go vet -tags webkit2_41 ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -tags production ./...
node tests/ui.cjs
```

For releases update the README, notices, UI, HAR creator, NSIS, PowerShell, Windows manifest and version resources, and Linux package together. Extract packages, compare binaries, verify SHA-256 and test install, upgrade and removal on clean systems when available. Report unsigned artifacts explicitly. Never commit keys, real captures, private databases or installers.

## Open checks

Windows installation, an authenticated Vercel Token Pass request and signing with a validated certificate require separate environments. A cross-build, a mocked HTTP exchange and a signing script cannot validate these operations.
