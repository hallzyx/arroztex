# ArrozTex maintainer handoff

**Current checkpoint** · 0.9.0 release candidate. Begin **10.1** in [issue #6](https://github.com/hallzyx/arroztex/issues/6). Read the [test matrix](docs/0.9.md), [native checks](docs/native-0.9.md), [signing policy](docs/code-signing.md) and [roadmap](ROADMAP.md).

## Last completed milestones

| Commit | Change |
| --- | --- |
| `70f5490` | Previous 0.8 release and baseline for upgrade tests |
| `f6572d9` | Five synthetic benchmarks and hosted measurements |
| `406e963` | Historical fixtures, interrupted writes, cold recovery and retry UI |
| `bf34b95` | Keyboard navigation, scaled layouts, provider privacy and module notices |
| `822e25e` | 0.9.0 build inputs and native upgrade tests |
| `7a127a4` | Verified Windows Server and Linux results and package hashes |

Find the documentation checkpoint with `git log -1 --format=%H --grep='^chore(release): finalize ArrozTex 0.9.0' origin/main`. Verify the five milestones against [issue #5](https://github.com/hallzyx/arroztex/issues/5). Later documentation changes do not alter the candidate binaries.

**Start 10.1 here** · Add a versioned compatibility table for accepted review files, inventory, display packs and SQLite. Pin the 0.9 candidate to its full build SHA in `tools/check-history.sh`. Extend `TestReleaseDatabases` to read 0.9-generated data and verify pack state. Add rollback tests on copies and verify unsupported future versions cannot change the original files. Keep prior 0.4–0.8 fixtures and explicitly document any irreversible migrations. Use separate temporary profiles. No real user data or provider keys are required.

**Candidate boundaries** · Project databases, snapshots and display packs still use version 1. Restore only closed, trusted copies. Keep manual evidence out of prompts and exports. The workflow installs 0.8.0 from a pinned checkout, upgrades, checks both database hashes and removes the candidate on disposable users. Preserve native data-retention checks when changing the baseline. The hosted browser exercises a mock bridge. Before claiming support, collect direct Windows 10 and 11 evidence.

**Signing** · ArrozTek is the author in metadata. No production identity has been verified. The local Windows script supports an existing code-signing key. The GitHub workflow has no signing credentials. Never request private keys or passwords in chat. SignPath Foundation eligibility is unconfirmed. See the issue for actual provider and release-owner gates.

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
