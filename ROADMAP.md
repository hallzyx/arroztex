# ArrozTex development roadmap

Start with the [maintainer handoff](HANDOFF.md). Versions after the latest completed release describe proposals. User review and the acceptance criteria below determine when to ship.

## Delivered

- **0.1.0** · `ae8ca03` · Local reviews, rule explanations, Markdown export and optional AI.
- **0.2.0** · `74c012e` · Bilingual UI and installer, coverage-aware comparisons, action plans and optional signing tools.
- **0.3.0** · `417f990` · HAR preview, selective metadata retention, exclusive output and read-back checks.

## 0.4.0 · Local project management

- [x] 04.1 Embed SQLite, version the schema, enforce foreign keys and test reopen and incompatible schema handling.
- [x] 04.2 Create, select, rename and delete named projects with explicit confirmation. Keep ordinary reviews available without persistence.
- [x] 04.3 Save and restore a review with its comparison baseline. Preserve file identities without retaining original paths. Test restart and deletion.
- [x] 04.4 Add finding priority overrides, workflow states and private notes. Persist only on explicit save. Check report and model isolation.
- [x] 04.5 Import existing SARIF and documented JSON findings offline. Reject unsupported input and bound size. Never resolve links.
- [x] 04.6 Show per-project history, progress and coverage limits. Separate human annotations from automated change counts.
- [x] 04.7 Update bilingual UX, build both platforms, verify artifacts, publish the release checkpoint and point the next contributor to issue #1.

## 0.5.0 · Supervised AI workflows

[Issue #1](https://github.com/hallzyx/arroztex/issues/1) and [implementation checklist](docs/0.5.md). Build a staged plan for existing findings with preview, explicit approval, cancellation and manual verification. Complete the offline success and failure scenarios before provider testing.

- [x] 05.1 Versioned offline review plan and input identity.
- [x] 05.2 Independent local checklists and stage prompts.
- [x] 05.3 Single-use approval, cancellation and request limits.
- [x] 05.4 Bilingual workflow and private manual evidence.
- [x] 05.5 Release checks, packages and handoff.

## 0.6.0 · Review proposed changes

[Issue #2](https://github.com/hallzyx/arroztex/issues/2) · Delivered for text and JSON. See [supported fields and limitations](README.md#redact-text-and-json).

1. Define a local change proposal with source identity, expected version, rationale and a reversible before/after view. Begin with synthetic configuration and redaction examples.
2. Show a diff, reject stale proposals, require explicit per-file approval and write only a fresh copy. Never run generated code or shell instructions.
3. Reopen the result locally and compare. Link the change to the project and record any skipped evidence.

**Exit test** · Reject path traversal, symlinks, changed inputs and overwrites. Cancel without writing. Confirm the original remains byte-identical and a failed check never appears resolved.

- [x] 06.1 Deterministic redaction and versioned source binding.
- [x] 06.2 Bilingual masked diff and rejection.
- [x] 06.3 Single-use approval and exclusive copy creation.
- [x] 06.4 Read-back verification, comparison and local evidence.
- [x] 06.5 Release checks, packaging and handoff.

## 0.7.0 · Offline dependency and architecture views

[Issue #3](https://github.com/hallzyx/arroztex/issues/3) · Delivered for a [documented subset](docs/inventory.md) of CycloneDX JSON.

- [x] 07.1 Bound and normalize a local CycloneDX JSON inventory.
- [x] 07.2 Map dependencies, ambiguity, disconnected nodes and cycles.
- [x] 07.3 Build accessible, bilingual table and graph views.
- [x] 07.4 Compare inventories and preview an aggregate-only export.
- [x] 07.5 Verify packages, document limits and prepare the next handoff.

1. Import bounded local SBOMs, starting with CycloneDX JSON. Normalize components and edges without fetching packages or remote references.
2. Add keyboard-navigable graph and table views. Show versions, provenance, disconnected nodes, duplicates and cycles.
3. Compare two inventories. Export a redacted summary with explicit omissions.

**Exit test** · Use cyclic, sparse, malformed and large fixtures. Both views must agree on counts and support Spanish and English without network access.

## 0.8.0 · Declarative extensions

[Issue #4](https://github.com/hallzyx/arroztex/issues/4) · Delivered with a [schema, example and recovery guide](docs/packs.md).

- [x] 08.1 Document the bounded pack format, versioning, sample and migration rules.
- [x] 08.2 Enforce namespace isolation and reject executable or external directives.
- [x] 08.3 Preview bilingual labels, provenance, digest and scope without activation.
- [x] 08.4 Implement explicit enablement, disable, rollback and removal with restart tests.
- [x] 08.5 Run offline checks, verify packages and prepare the 0.9 handoff.

1. Version a data-only schema for localized labels, categories and report mappings. Publish an example and migration guide.
2. Preview a pack and its provenance, require explicit enablement and support disable, rollback and deletion. Isolate pack IDs from built-in rules.
3. Bound memory, field lengths and processing time. Reject executable content, filesystem references and network directives.

**Exit test** · A malformed pack cannot change defaults or read local secrets. Removing it restores baseline behavior.

## 0.9.0 · Reliability and release candidate

[Issue #5](https://github.com/hallzyx/arroztex/issues/5) · Candidate results are in the [test matrix](docs/0.9.md) and [installer record](docs/native-0.9.md).

- [x] 09.1 Measure CPU time, memory and allocation costs for synthetic workloads.
- [x] 09.2 Test migrations, backups, cancellation, disk exhaustion and interrupted writes.
- [x] 09.3 Verify keyboard navigation, scaling, languages, privacy and dependency notices.
- [x] 09.4 Record native Linux and Windows installation, upgrade and removal evidence. Check publisher status separately.
- [x] 09.5 Publish the candidate matrix, blockers, reproducibility notes and release handoff.

1. Profile large imports and long histories on a 16 GB reference system. Publish measured latency and memory for representative fixtures.
2. Test cancellation, interrupted saves, database upgrades from 0.4, backup and restore, offline behavior and reduced disk space.
3. Review dependencies, notices, privacy boundaries, keyboard navigation, scaling and both languages. Exercise Windows 10/11 and Linux installation and removal.

**Exit test** · Document the test matrix, known issues and reproducible builds. Resolve reproducible data-loss defects before the release candidate.

## 1.0.0 · Candidate under review

[Issue #6](https://github.com/hallzyx/arroztex/issues/6) · [Candidate evidence](docs/1.0.md) · [Acceptance procedure](docs/acceptance.md)

- [x] 10.1 Verify data contracts, six sets of historical fixtures, refusal of future versions and rollback on a closed 0.9 copy.
- [x] 10.2 Publish the first review, bilingual troubleshooting, retention and support policy. Test save, reopen, compare, export and deletion.
- [ ] 10.3 Run the client matrix on Windows 10 first, then Windows 11 and an interactive Linux desktop. Check language, scaling, installation, upgrades, rollback and removal. Record exact package digests.
- [ ] 10.4 Confirm one owner-authorized Vercel Token Pass request on a synthetic review with bounded spending. The offline test covers the preview, requested token limit and no automatic retries.
- [ ] 10.5 Confirm issuer-approved identity and dependency review. Verify trusted signatures, timestamps and actual Windows prompts for an approved build.
- [ ] 10.6 Obtain owner review after 10.3–10.5. Publish signed packages and provenance, then redownload, verify and exercise the first review.

**Exit test** · Verify a full offline review on client systems using published instructions. Resolve reproducible data loss or unintended disclosure before moving to stable. Record evidence for every external check. A version number alone is insufficient.

## After 1.0 · Proposed maintenance

1. Triage client feedback by OS, language and display scale. Reproduce reported failures with invented data. Add a regression test before any 1.0.x fix.
2. Keep the pinned rollback reader and the 0.4–0.9 fixtures. Add the approved 1.0 build as a fixture before changing the data contract. Document migration and recovery first.
3. For each patch, rerun the package checks against the prior stable installer and sign the exact approved builds. Keep any Blood prototype separate from the Go release.

## 1.1.0 · Obsidian workspace and guided reviews

[Issue #7](https://github.com/hallzyx/arroztex/issues/7) tracks this development candidate. [Issue #6](https://github.com/hallzyx/arroztex/issues/6) remains open for stable release trust and client checks.

- [x] 11.1 Read a folder or public GitHub default branch without running Git or repository code. Preserve relative file identities across downloads.
- [x] 11.2 Offer a bilingual starting point, direct project sources, optional Atlas, a saved project shortcut and the graphite and cyan theme.
- [x] 11.3 Group guided stages by real status, identify the owner and require manual acknowledgment. Cover cancellation, retries, late responses and restored checks.
- [x] 11.4 Build both installers, set the 1.0 upgrade baseline and exercise bilingual layouts at four sizes.
- [x] 11.5 Verify native evidence, downloads and gallery.
- [ ] 11.6 Validate real client systems. Prioritize a Windows 10 folder selection with spaces and accented characters. Verify keyboard navigation, cancellation and project retention.
- [ ] 11.7 Observe a first-time user without prompting. Test whether the next action and the meaning of each state are clear. Record friction and regression cases.

## Proposed next iteration

- 12.1 Review #7 feedback. Improve clarity of source identity and comparison coverage before adding more provider actions.
- 12.2 Design a read-only task history that separates local checks, model suggestions, manual decisions and verification evidence. Use opaque task IDs and test private-field exclusion.
- 12.3 Prototype a single evidence checklist on synthetic Atlas data. Show why a stage is blocked and how to resume. Keep approval and verified outcomes distinct. No autonomous execution or implicit disclosure.

## 1.2.0 · Agent workspace

- [x] 12.4 Group navigation into general, active project, tools and system.
- [x] 12.5 Record executions in the engine and show them under Recent sessions. History is in memory and holds codes and counts only.
- [x] 12.6 Show real import phases and cancel a GitHub download.
- [x] 12.7 Persist sessions per project in a separate `sessions.sqlite3`, leaving the project schema at version 1 for rollback.
- [x] 12.8 Write a goal and scope, ask the model for tasks after previewing the exact message and keep only the accepted ones on a four-column board.
- [x] 12.8b Read-only agent tools over a masked in-memory copy, with each result shown before it is sent.
- [x] 12.9 Optional local voice dictation on Windows: reuse the Hex model or download it on request.
- [x] 12.9b Offer the model download from the installer and where dictation is used.
- [ ] 12.9c Support dictation on Linux.
- [x] 12.10 Manual, collaborative and autonomous modes per session over one read-only engine.
- [x] 12.11 Ship Nieves Sans and Nieves Mono with their license.
- [ ] 12.12 Walk through the three user profiles on a real installation and record friction.
- [x] 12.13 Keep sessions inside their project and hide review screens until a review is open.
- [x] 12.14 Walk one path on Home (project, code, session) and explain it in a first-run tour.

## 1.3.0 · Execution and evidence

- [x] 13.1 Keep agent results with the session.
- [x] 13.2 Run one board task with the agent and leave it for review.
- [x] 13.3 Record the files and lines behind each task and let the person confirm findings.
- [x] 13.4 Export a session report.
- [x] 13.5 Keep the open code with its project and merge the three AI screens into the session.
- [ ] 13.6 Test with the three user profiles on a real installation and record friction.

## 1.4.0 · Approved changes and one conversation

- [x] 14.1 Propose file changes, apply each only with approval, keep a backup, undo.
- [x] 14.2 Follow up in the same investigation and suggest tasks.
- [x] 14.3 Link answers to findings and check again after a change.
- [x] 14.4 Remember the key in Windows Credential Manager, only on request.
- [x] 14.5 Offer the voice model from the microphone button and from the installer.
- [ ] 14.6 Owner installs on Windows and records friction, including editing and the microphone.
- [ ] 14.7 Sign the installers.
- [x] 14.8 One assistant: the fix guide is a manual checklist and both AI entry points lead to the session.

## 1.5.0 · Attack response and more tools

- [x] 15.1 Read logs, list suspicious sources and propose a plan without running anything.
- [x] 15.2 One catalog for the tools, with examples; add integrity, indicators, mail, headers and JWT.
- [x] 15.3 Seven more review rules.
- [ ] 15.4 Watch a log file live.
- [x] 15.5 Hand findings and incidents to the person's harness (export package and local MCP), then verify again. Shipped in 1.6.0.
- [ ] 15.6 Let the session agent read the incident and use the tools.
- [ ] 15.7 Tune thresholds with real logs from the owner's test systems.
