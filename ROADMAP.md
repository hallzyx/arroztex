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

## 1.0.0 · Stable release

[Issue #6](https://github.com/hallzyx/arroztex/issues/6) · Start **10.1** with compatibility contracts and synthetic rollback tests.

- [ ] 10.1 Freeze data contracts and test upgrades and rollback from 0.9.0.
- [ ] 10.2 Publish onboarding, troubleshooting, privacy, retention and support documentation.
- [ ] 10.3 Test clean installation and upgrade directly on Windows 10, Windows 11 and a Linux desktop.
- [ ] 10.4 Verify a consented, cost-bounded provider request with synthetic data.
- [ ] 10.5 Verify issuer identity, trusted signatures, timestamps and real Windows publisher behavior.
- [ ] 10.6 Obtain release-owner review, publish verified artifacts and recheck downloads.

1. Freeze data contracts and migration policy. Publish user documentation, troubleshooting, security reporting and maintenance policy.
2. Verify upgrade and rollback from the release candidate. Test a real, authorized provider with synthetic data and a bounded budget.
3. Verify publisher identity with the owner's signing provider, timestamps, checksums and release provenance. Publish artifacts and release notes after owner review.

**Exit test** · A new user can install, review, save, reopen, verify, export and delete a project using only published instructions. Document remaining limitations and support channels.
