# ArrozTex maintainer handoff

**Current checkpoint** · 0.8.0 on main. Start **09.1** in [issue #5](https://github.com/hallzyx/arroztex/issues/5). Read the [roadmap](ROADMAP.md), [issue #4](https://github.com/hallzyx/arroztex/issues/4) and [native job results](https://github.com/hallzyx/arroztex/actions/workflows/native.yml).

## Last completed milestones

| Commit | Change |
| --- | --- |
| `5f4df8f` | 0.7 offline inventories and aggregate exports |
| `b2a0841` | Bounded schema, bilingual example and migration guide |
| `56c9481` | Isolated mappings and display text validation |
| `7fbac69` | Inert preview, SHA-256 and declared author |
| `09da2c1` | Explicit enablement, transactions, rollback, removal and startup validation |
| `a0af364` | Native installation jobs and Windows certificate preflight |

Find the release SHA with `git log -1 --format=%H --grep='^chore(release): prepare ArrozTex 0.8.0' origin/main`. Check the exact revision tested in Actions. A green Windows Server job cannot certify Windows 10 or 11 compatibility.

**Start 09.1 here** · Add repeatable Go benchmarks for large synthetic text and archive inputs, the 2,000-component ring, display packs and long project histories. Reuse fixture builders from tests. Collect wall time and allocations with `go test -tags webkit2_41 -run '^$' -bench . -benchmem -count 3 ./...`. Record the Go version, CPU, available RAM, OS and any limits. Measure peak process memory separately. Identify a 16 GB reference run explicitly. Do not present VM numbers as measurements of a user's computer. Follow issue #5 for other milestones.

**0.8 boundaries** · Read [the pack contract](docs/packs.md). `pack.go` enforces structure. `pack_validate.go` validates display content and exact references. `pack_desktop.go` keeps immutable preview bytes behind a single-use ticket. `pack_store.go` handles a separate SQLite database with one current and one prior version. `ui/packs.js` adds marked captions beside trusted titles. Keep packs out of security controls, exports and model requests. SQLite project snapshots stay at version 1. Inventory and redaction retain the shared bounded reader.

**Release constraints** · No validated signing identity is available. ArrozTek is the author in metadata. Public publisher trust requires an owner-authorized signing identity. Follow the [Windows signing guide](README.md#windows-signing) and use a disposable profile for installation tests. Never request passwords or private key files. The CI workflow builds unsigned test packages without signing secrets. Record separate results for builds, native tests, signed verification, Windows 10/11 and authenticated provider access.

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
```

For releases update the README, notices, UI, HAR creator, NSIS, PowerShell, Windows manifest and version resources, and Linux package together. Extract packages, compare binaries, verify SHA-256 and test install, upgrade and removal on clean systems when available. Report unsigned artifacts explicitly. Never commit keys, real captures, private databases or installers.

## Open checks

Windows 10 and 11 installation, an authenticated Vercel Token Pass request and signing with a validated certificate require separate environments. A cross-build, a mocked HTTP exchange and a signing script cannot validate these operations.
