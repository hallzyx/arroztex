# ArrozTex maintainer handoff

**Current checkpoint** · 0.7.0 complete on main. Begin **08.1** in [issue #4](https://github.com/hallzyx/arroztex/issues/4). Read the [roadmap](ROADMAP.md) and check the verified commits in [issue #3](https://github.com/hallzyx/arroztex/issues/3).

## Last completed milestones

| Commit | Change |
| --- | --- |
| `4b25062` | 0.6 masked local copies, verification and manual evidence |
| `c909a4f` | Limited CycloneDX JSON 1.5 and 1.6 importer |
| `1ee44f2` | Directed edges, ambiguity, isolation and cyclic groups |
| `2c0e518` | Bilingual table, focus graph, native file picker and demos |
| `8963442` | Exact identity comparison and counts-only TXT export |

Find the release SHA with `git log -1 --format=%H --grep='^chore(release): prepare ArrozTex 0.7.0' origin/main`.

**Start 08.1 here** · Write a small data-only pack contract in English under docs and a synthetic bilingual example. Use version 1, a pack ID, display metadata and maps of labels, categories and report presentation fields. Document limits and migration behavior. Start with a pure Go decoder, test invalid UTF-8, duplicate keys, unsupported versions, oversized inputs and unknown fields. Reserve the built-in namespace. No bridge, storage or rendering in the first milestone. Check the issue for 08.2 through 08.5. Pack labels must never replace permission prompts or alter review decisions.

**0.7 boundaries** · Read the [inventory contract](docs/inventory.md). The parser in `inventory.go` bounds all fields, including ignored metadata. `inventory_graph.go` resolves only unique references. `inventory_desktop.go` holds two immutable inventories under the app mutex. `inventory_compare.go` checks session keys and regenerates the preview after the native dialog. `ui/inventory.js` only renders local data. Inventories are separate from reports, AI and SQLite. Both the demo and local inputs use the same importer. Do not turn imported links, labels or model output into actions.

**Compatibility** · Existing review snapshots stay at version 1. Preserve opt-in storage and per-stage approvals. The bounded regular-file reader in `redact_desktop.go` is shared by inventory import and redaction. Re-run both suites if changing it.

**0.7 verification** · Module verification, 46 Go tests under the race detector, vet for Linux and Windows and four mocked UI suites. The release process cross-builds for Windows and extracts both packages to compare binaries and documentation. Native desktop and installation tests still need a desktop environment. Authenticated provider use and trusted Windows signing remain open checks.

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
```

For releases update the README, notices, UI, HAR creator, NSIS, PowerShell, Windows manifest and version resources, and Linux package together. Extract packages, compare binaries, verify SHA-256 and test install, upgrade and removal on clean systems when available. Report unsigned artifacts explicitly. Never commit keys, real captures, private databases or installers.

## Open checks

Windows installation, an authenticated Vercel Token Pass request and signing with a validated certificate require separate environments. A cross-build, a mocked HTTP exchange and a signing script cannot validate these operations.
