# ArrozTex maintainer handoff

**Current checkpoint** · 0.5.0 complete on main. Start **06.1** in [issue #2](https://github.com/hallzyx/arroztex/issues/2). Review the [roadmap](ROADMAP.md) before choosing fixtures.

## Last completed milestones

| Commit | Change |
| --- | --- |
| `bbc8f66` | 0.4 project history and external reports |
| `deb95a1` | Versioned local aggregates and preview identity |
| `3301315` | Offline triage, remediation and verification checklists |
| `5195e9c` | Single-use approval, cancellation, failure and budget tests |
| `19293b3` | Bilingual workflow and private manual evidence |

Find the exact 0.5 release commit with `git log -1 --format=%H --grep='^chore(release): prepare ArrozTex 0.5.0' origin/main`. Check the verified milestones in [issue #1](https://github.com/hallzyx/arroztex/issues/1).

**Start 06.1 here** · Add a pure Go proposal type for a local redacted copy. Begin with synthetic text and config fixtures. Bind the proposal to the exact selected source bytes, transformation and expected result. Design stale-input and repeat-approval rejection tests before any file writes. Reuse the exclusive output and read-back patterns in `har.go`. Keep paths, source bytes and diffs out of model requests and stored metadata. Do not run suggestions. Defer the desktop diff view to 06.2.

**0.5 boundaries** · `plan.go` owns approval identity, `stages.go` creates bilingual offline guidance, `workflow.go` coordinates cancellation and limits under the app mutex, and `ui/workflow.js` owns session-only replies. `history.go` persists optional manual evidence in the existing version 1 snapshot, keeping old snapshots readable. Do not serialize reports or annotations into requests. The separate single-query assistant has no plan budget.

**0.5 verification** · Go tests including the race detector, module verification, Linux and Windows vet, two mocked desktop suites, Linux build and Windows cross-build. Package checks compare extracted files with compiled binaries. No real provider, signature or native UI installation was tested. The next release still needs clean-system checks.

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
go test -race -count=1 -tags webkit2_41 ./...
go vet -tags webkit2_41 ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -tags production ./...
node tests/ui.cjs
node tests/workflow.cjs
```

For releases update the README, notices, UI, HAR creator, NSIS, PowerShell, Windows manifest and version resources, and Linux package together. Extract packages, compare binaries, verify SHA-256 and test install, upgrade and removal on clean systems when available. Report unsigned artifacts explicitly. Never commit keys, real captures, private databases or installers.

## Open checks

Windows installation, an authenticated Vercel Token Pass request and signing with a validated certificate require separate environments. A cross-build, a mocked HTTP exchange and a signing script cannot validate these operations.
