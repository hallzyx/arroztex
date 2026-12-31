![ArrozTex — Review locally. Verify your fixes.](docs/banner.svg)

# ArrozTex

**1.6.0** · Windows 10/11 x64 and Linux amd64 · English and Spanish · [MIT](LICENSE) · By **ArrozTek**

ArrozTex helps you review a project or browser capture before sharing it. Open a local copy, follow a signal to its source, and compare your revised copy with the original. An optional agent can investigate the files and propose changes that you approve.

Built in Go with Wails. The desktop app runs with embedded SQLite and without Docker, a database server, a dedicated GPU or an AI account.

[Display packs](#display-packs) · [Inventories](#explore-an-inventory) · [Sessions](#sessions-and-plan) · [Attack response](#attack-response-and-tools) · [Fix guide](#fix-guide) · [Projects](#projects-and-history) · [Import findings](#import-existing-findings) · [Try the demo](#try-the-demo) · [Redact text](#redact-text-and-json) · [Redact HAR](#redact-a-har-capture) · [Data flow](#data-flow) · [AI providers](#ai-providers) · [Build](#build) · [Signing](#windows-signing) · [Roadmap](#roadmap)

[1.6.0 release notes](docs/1.6.md) · [First offline review](docs/start.md) · [Support and security](SECURITY.md)

![ArrozTex start screen in Spanish: project, code and session](docs/v13/inicio.png)

[Session](docs/v13/sesion.png) · [Confirmed result](docs/v13/resultado.png) · Browser capture of the app interface with a simulated engine and synthetic data

## Start here

**Home** walks one path: create or choose a project, load the code, create a session. A session then has four steps: goal and scope, task plan, investigation and review. A short tour explains it on first launch. Reopen it from **Help & learning**.

## Installers

Unsigned development installers for Windows and Linux are attached to each successful run of the [native workflow](https://github.com/hallzyx/arroztex/actions/workflows/native.yml). Sign in to GitHub and extract the downloaded archive. Actions downloads expire. See the [1.6.0 notes](docs/1.6.md).

- [Performance measurements](docs/performance.md) for five synthetic workloads
- [Backup and recovery](docs/recovery.md) with compatibility checks from 0.4 through 0.9
- [Code signing policy and application guide](docs/code-signing.md)
- [Native installer checks](#native-installation-checks) and [layout runs](https://github.com/hallzyx/arroztex/actions/workflows/layout.yml)

## Start a project review

Choose **Home** at any time. Each import adds a session review. Select its name in the sidebar to switch. Use **Projects → Create → Save current review** for history. Unsaved sessions expire on exit. Atlas is optional.

- **Open folder** reads a selected local directory, including uncommitted edits and files ignored by Git. For private repositories use a local clone. Links, nested archives and common metadata or dependency directories such as .git and node_modules are skipped. Each omitted directory counts once. The reader stops above 8,000 entries and skips subtrees beyond 32 levels. Text limits are 3 MiB per file and 32 MiB total.
- **Import from GitHub** accepts a public URL like https://github.com/hallzyx/arroztex with optional .git suffix. Confirm to fetch the default branch via GitHub's API and codeload, without credentials. Download limit 64 MiB and 60 seconds. No clone, execution, history or synchronization. Network errors or API limits can be avoided by choosing a local folder.
- **Open file** keeps ZIP, text and HAR support. For another revision of the same folder or GitHub source, select **Compare with** before importing the same name and source type. Check you selected the same project. Names alone do not guarantee identity.

**Open plan** shows three tasks on a four-column Kanban. Open a card to see local guidance. The selected work or an active request appears in progress. AI replies await review. Failed and canceled requests are labeled. Only your manual check marks a stage reviewed. This tracks a review, not a code fix. Responses are temporary. No autonomous commands or patching.

## Display packs

1. Open **Display packs → Try example** (Spanish **Paquetes → Probar ejemplo**). Inspect both translations, the declared author and SHA-256. A matching digest identifies file bytes. It cannot authenticate an author.
2. Choose **Save and enable** to display extra labels beside the original signal titles. In the Atlas demo, open **Signals** to see the privacy captions for S01 and S02. A preview alone changes nothing.
3. To customize, edit a local copy of [study-pack.json](examples/study-pack.json), increment its revision and use **Choose JSON**. One pack is active at a time. Disabling hides its captions. A replacement retains one previous version. Rollback consumes the backup. Removal requires confirmation and deletes both versions.

These optional labels stay out of model prompts, exported reports, priorities, rule decisions and permission controls. Store only non-sensitive text in packs. The app keeps enabled and disabled packs in an unencrypted `display-packs.sqlite3` file alongside the projects database. See the [format, limits and recovery guide](docs/packs.md).

## Explore an inventory

Use **Inventories** (**Inventarios** in Spanish) to inspect an existing CycloneDX JSON 1.5 or 1.6 file. The two slots are local to this session. Opening a file here never installs packages, contacts a provider, executes input or saves a project snapshot.

1. Select **Demo A**. Expect five components, four resolved edges, one isolated node, one cyclic group and one unresolved edge. Filter the table for components in cycles and open Canvas.
2. In **Graph**, follow Canvas → Slate → Canvas. Arrows point to dependencies. Use the focus selector to reach disconnected components. Tab and Enter follow links. Each side shows up to four neighbors at a time. **More** cycles through them.
3. Load **Demo B** and select **Compare A → B**. Expect one addition, one removal, two different versions and two matching versions. Select any local ID to open its graph. The comparison groups by exact type, group and name. Repeated identities or missing versions in matched pairs require manual review.
4. Choose **Preview counts** to inspect the complete summary. Save to a new TXT file only after reviewing the counts and omissions. The app reopens the file to verify it. Names, paths, package URLs, raw references and version strings stay out of the summary.
5. For a real comparison, open two local files. Demo and real data cannot be compared together. Replacing or closing a slot discards its inventory. Other open reviews stay available.

Inputs are limited to 4 MiB, 2,000 components and 10,000 relationship entries. The graph reflects the supplied declarations. Gaps can hide dependencies. See the [inventory contract](docs/inventory.md) for the accepted subset, omissions and identity rules.

## Try the demo

1. Choose **Try Atlas** on the start screen. The included 12 synthetic files trigger seven signals. Open **Privacy** on the map and mark a signal reviewed.
2. Select **Remediation → Try second version**. Expect one new signal, three persistent signals and four that disappeared. Filter by status and open a row to inspect its original or current location.
3. Choose **Ask AI for a plan** to preview the request locally. You can stop here without providing a key.
4. Use **Export report** to save a Markdown summary under a new filename. Review the metadata before sharing.

For your own material, choose **Home → Open file**. Review a ZIP, UTF-8 text file or HAR capture. Apply changes in a trusted editor to a separate copy. Choose **Remediation → Open revised copy** and keep the same internal paths or standalone filename. Use separate folders for standalone copies.

| Result | How to interpret it |
| --- | --- |
| New | Check the newly observed rule and path. A rename can look like a new signal. |
| Persistent | The same rule still matches at that path. Line shifts are ignored. |
| No longer detected | The path was read again without that match. Confirm the change manually. |
| Unverified | The comparison lacks evidence, for example when a file is missing, duplicated or skipped. |

A review mark records your progress. Only reopening a copy runs the checks again. Comparison follows rule, path and signal type, so two different values at one location can produce the same result.

## Attack response and tools

**Attack response** reads a server log after or during an attack: Nginx or Apache access logs, JSON lines and SSH logins, up to 20 MiB. It lists suspicious sources, a timeline and a plan in four phases: contain, rotate secrets, repair, verify. **Try a simulated attack** practices with documentation addresses.

| Signal | Threshold |
| --- | --- |
| Success after failures | 5 or more failed logins first |
| Password guessing | 10 failures within 5 minutes |
| Path scanning | 40 distinct paths and 25 errors within a minute |
| Sensitive files, injection shapes, scanner names | Any match |
| Automated agent rhythm | Three bursts split by 15 to 45 second pauses, only beside another signal |

ArrozTex runs nothing and contacts no one. Block commands are text to copy, built only from addresses that parse as IP addresses; internal addresses get no command. Log values are untrusted and an attacker can write them. A signal is a hint, and no signal is not proof of safety. It is not a firewall or an antivirus and does not watch traffic live.

**Tools** collects every standalone tool, each with an example: file integrity (snapshot a folder and see what was added, changed or removed), indicator extraction, suspicious email headers, your site's response headers, JWT decoding (the signature is not verified), component inventory, text redaction and HAR redaction. `node_modules`, Git objects and links are not part of a snapshot, and an attacker with access to your account could alter the stored snapshot.

## Continue in your own agent

ArrozTex finds and checks; Claude Code, Codex, Cursor or another agent does the fixing. **Continue in my agent** offers two ways:

- **Copy a package**: pending signals with rule, file name and line, plus the analyzed incident. No file contents. Log lines are left out because an attacker can write them.
- **Connect over MCP**: `ArrozTex --mcp <folder> [es|en]` is a local stdio server with two read-only tools, `review` and `verify`. The folder is fixed when you register it; the agent cannot choose paths. ArrozTex shows the command and runs nothing.

Whatever your agent reads goes to its AI provider. A rule that stops matching is not proof of a fix.

## Fix guide

Open **Fix guide** (Spanish **Guía de corrección**) from the overview or from step 3 of a session, on Atlas, an imported report or a reopened project. All three checklists work offline. Switch between stages without calling a model.

| Stage | What the checklist asks |
| --- | --- |
| Triage | Group signals by original priority and trusted rule ID. |
| Remediation | Read local recommendations for each group. |
| Verification | Check observable evidence and missing coverage. |

The guide calls no model. **Ask the agent in a session** takes you to the one assistant in ArrozTex.

**Manual evidence** · Select a stage, record up to 1,000 characters of non-sensitive evidence and mark your own review progress. Use **Go to Projects → Save current review** to persist it in the unencrypted local database. A review mark does not confirm that an issue was fixed.

## Projects and history

1. Open **Signals** and select a finding. Set its local priority, choose Pending, In progress or Reviewed, and optionally add a private note of up to 1,000 characters. Keep secrets out of notes and project names.
2. Open **Projects**, create or select a project and check the current review name. Select **Save current review**. Each save creates a separate snapshot. This is the only way to persist your review. The project name is saved when you create or rename it.
3. Select a progress bar to see review counts and any comparison saved with that snapshot. Filters separate local files, imported reports and demos. The graph shows up to eight recent snapshots for that source. Each bar represents one saved review. The history below includes older snapshots.
4. Choose **Open** on a snapshot to restore the results and, if present, its comparison baseline. The active review's annotations are restored. To compare two independent snapshots, open the older one first and choose it in **Remediation** on the newer one.
5. Delete a snapshot or its entire project with confirmation. Open in-memory copies remain available until closed or evicted.

**Privacy** · SQLite storage is local and unencrypted. The app opens its database on the start screen, which lists your projects. On Windows the default location is `%LOCALAPPDATA%\ArrozTex\projects.sqlite3`. On Linux it is `$XDG_CONFIG_HOME/ArrozTex/projects.sqlite3` or `~/.config/ArrozTex/projects.sqlite3`. Uninstalling leaves user data in place. Delete saved projects in the app before uninstalling if needed. Backups may retain earlier copies.

Snapshots store review counts, file fingerprints, rule categories, line numbers, the save time, selected baseline results, annotations and project name. A fingerprint can link the same path across reviews. Original filenames, file contents, external messages, HAR data, provider keys and model responses are excluded. Reopen the original if you need to see names, inspect source text or redact a capture. Markdown exports show review marks and original priorities. Notes and priority overrides stay local.

## Import existing findings

Choose **Projects → Import SARIF / JSON**. Regular **Open file** performs a local text review instead. Try [example SARIF](examples/review.sarif.json) or [example JSON](examples/review.json). The importer reads one UTF-8 file up to 3 MiB and keeps up to 500 results. It never visits referenced URLs. Only the first 140 display characters of each message are shown.

| Format | Accepted fields |
| --- | --- |
| SARIF 2.1.0 subset | `runs[].results[]` with `ruleId`, optional `level`, `message.text` and the first physical location. Missing levels default to warning. Missing rule IDs and unsupported result levels count as skipped. |
| JSON | A `findings` array with required `ruleId` and `severity` strings. Optional `file`, `message` and nonnegative integer `line`. Malformed rows reject the document. |

Priority mapping is high for critical/high/error, medium for medium/warning and low for low/info/note/none. A third-party result remains unverified. Comparison uses the source tool, rule, path and line. Missing entries are unverified because the source tool may have changed coverage. Displayed paths and messages expire with the session. The assistant sees only generic priority labels and counts.

## Redact text and JSON

1. Open **Redact text → Try synthetic data** (Spanish **Limpiar texto → Probar con datos ficticios**). Expect three masked fields. The preview shows each line, normalized field, reason and replacement. Discard the proposal or approve one new copy.
2. Choose a fresh filename in a trusted local folder. The original stays untouched. Saving JSON creates a `.json` file. All other copies use `.txt`. If you cancel, encounter a collision or change the input, preview again.
3. ArrozTex reopens the output, checks file identity and every byte, and repeats the field check. If writing or verification fails, an incomplete or unverified file may remain. Inspect it locally and do not share it.
4. Open **View comparison** to inspect remaining signals. The demo replaces three values across two rules. Multiple fields can trigger one rule and some fields trigger none. Each pair uses two of the 12 session slots and a random ID to prevent accidental comparison with unrelated reviews.
5. Optionally record manual evidence on the result or copy overview. Use **Projects → Save current review** to retain the active comparison and note. Notes stay out of Markdown and AI prompts. Never paste secrets into a note or project name.

**Scope** · One UTF-8 file up to 3 MiB and 500 replacements. In `.txt`, `.env`, `.ini`, `.cfg`, `.conf`, `.log` and `.properties`, use one field per line beginning with a key and `=` or `:`, optionally prefixed by `export`. The replacement covers the value through the end of the line, including comments. In JSON, a matched value becomes the string `[REDACTED]`, including when that value is an entire object or array. This can change types. Use these copies for inspection.

Fields are case-insensitive and hyphens normalize to underscores. The supported names are `api_key`, `apikey`, `x_api_key`, `password`, `passwd`, `secret`, `secret_key`, `client_secret`, `token`, `access_token`, `refresh_token`, `private_key`, `authorization`, `proxy_authorization`, `cookie`, `set_cookie` and `x_csrf_token`.

**Review before sharing.** Unmatched bytes remain in the output. Free text, unusual field names, URLs and multiline secrets may expose private data. Use the separate HAR tool for captures. Redaction runs locally without model calls or execution of file contents.

## Redact a HAR capture

Use **Redact HAR → Try synthetic data** to practice with three requests. The same tool is available as **Limpiar HAR** in Spanish. No API key, model or network request is involved in redaction.

1. Open a standalone `.har` up to 3 MiB with at most 5,000 entries. Each entry needs request and response objects. Captures inside ZIP files are review-only.
2. Check the counts for headers, cookies, structured query parameters and body fields. These counters describe fields in the input. They do not count all possible secrets.
3. Preview the first generated entry and the total output size. Optionally retain standard HTTP methods or status codes from 100 through 599. Both choices start off.
4. Select **Save and verify copy** and choose a fresh filename. ArrozTex refuses overwrites, checks that the output still matches the preview, reads back the saved bytes and reruns local rules. If verification fails, discard the unverified file.

The output is a **synthetic HAR 1.2** for discussing request structure. It preserves entry count and order. URLs are replaced with numbered paths on `redacted.invalid`. Hidden or unsupported methods become `GET` and hidden or unsupported codes become `0`. Timing, dates and protocol fields use placeholders. No original headers, cookies, request or response bodies, IPs, redirects, page metadata or custom fields are copied.

Even a sequence of methods and status codes can reveal activity. Check what you retain before sharing. Zero pattern matches cannot certify anonymity. The copy cannot reproduce the original browsing session.

## Install

| Platform | Package | Requirements |
| --- | --- | --- |
| Windows 10 or 11 x64 | NSIS installer, per user | [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) |
| Linux amd64 | Debian package | glibc 2.34+, GTK 3, WebKitGTK 4.1 and libsoup 3 |

Close ArrozTex before upgrading. Windows setup offers English and Spanish. The application uses the Windows UI language or Linux message locale. Other languages fall back to English. The header selector remembers your preference separately from the installer.

**Builds labeled `unsigned` have no verified Windows publisher.** Check provenance and hashes before installation. Keep platform protections enabled. On Debian-compatible systems, install a trusted build from its download folder with `sudo apt install ./ArrozTex-1.1.0-Linux-amd64.deb`.

## Data flow

```mermaid
flowchart TD
  A[User-selected file] --> B[Bounded reader]
  B --> C[Local rules and HAR checks]
  B --> PC[Validate display pack]
  PC --> PV[Preview local labels]
  PV -->|Explicit activation| PS[(Pack storage)]
  PS -->|Display only| F
  B --> IA[Inventory A or B]
  IA --> IG[Table and dependency graph]
  IA --> IC[Compare local identities]
  IC --> IP[Preview aggregate counts]
  IP -->|Explicit save| IT[Verify new TXT file]
  C --> D[In-memory reviews]
  B --> P[Existing SARIF or JSON report]
  P --> D
  D -->|Explicit save| Q[(Local SQLite)]
  Q --> R[Project history and progress]
  R -->|Restore| D
  B --> T[Text or JSON fields]
  T --> U[Masked preview]
  U -->|Approve one copy| V[Reopen and verify]
  V -->|Matched| D
  C --> M[Standalone HAR metadata]
  M --> N[Local copy preview]
  N -->|Save as new file| O[Read back and check]
  D --> E[Compare two versions]
  D --> F[Review map and priorities]
  E --> G[Markdown report]
  F --> G
  E --> H[Aggregate preview]
  F --> S[Three offline checklists]
  S -->|Optional stage preview| H
  S -->|Save manual evidence| Q
  H --> I{User confirms?}
  I -->|Yes| J[Selected provider]
  I -->|No| K[Stay local]
  J --> L[Plain text advice]
```

| Component | Responsibility |
| --- | --- |
| [inventory.go](inventory.go), [inventory_graph.go](inventory_graph.go), [inventory_desktop.go](inventory_desktop.go) and [inventory_compare.go](inventory_compare.go) | Parse bounded CycloneDX documents, explore dependencies, compare identities and export counts. |
| [pack.go](pack.go), [pack_validate.go](pack_validate.go), [pack_desktop.go](pack_desktop.go) and [pack_store.go](pack_store.go) | Validate data-only packs and manage activation and rollback separately from projects. |
| [review.go](review.go) | Nine rules for secrets, session data, permissions, suspicious instructions, invisible characters and installation behavior. Structured HAR header and cookie checks. |
| [har.go](har.go) and [har_desktop.go](har_desktop.go) | Rebuild a capture using only approved metadata and verify the output locally. |
| [redact.go](redact.go), [redact_desktop.go](redact_desktop.go), [copy_save.go](copy_save.go) and [copy_verify.go](copy_verify.go) | Generate masked proposals, consume approval, create and verify a separate copy. |
| [compare.go](compare.go) | Matches signals across revisions using in-memory path fingerprints. |
| [store.go](store.go), [projects.go](projects.go) and [history.go](history.go) | Local schema, project operations, snapshots and history. |
| [imports.go](imports.go) | Bounded offline report imports. |
| [app.go](app.go) | Native dialogs, up to 12 in-memory reviews and exclusive creation of redacted reports. |
| [plan.go](plan.go), [stages.go](stages.go) and [workflow.go](workflow.go) | Build independent checklists and control per-stage approvals and request budgets. |
| [assistant.go](assistant.go) | Builds the request again before sending, checks the preview, rejects redirects and limits responses. |
| [ui](ui) | Embedded HTML, CSS and JavaScript. No external UI assets or Node build step. |

### Privacy and limits

- Inputs stay on the machine. The app reads archives in memory without extracting files or executing scripts. Filenames are visible on screen. Reports replace paths with file IDs and omit original values and model responses.
- ZIP limits are 64 MiB on disk, 8,000 entries, 32 MiB declared uncompressed read budget and 3 MiB per file. The reader skips binary data, nested archives, archived links and unreadable entries. HAR files must include a readable `log.entries` array.
- Up to 500 groups are retained per review. Text rules report the first matching line per file. Structured session checks report the first matching HAR entry and a count. Pattern matches can miss problems or flag harmless examples.
- Unsaved reviews last for the session. A provider key is forgotten on exit unless you ask ArrozTex to remember it in Windows Credential Manager. Language preference, project names and explicitly saved snapshots persist. OS and webview storage policies still apply. There is no telemetry or automatic updater.

## Sessions and plan

A session belongs to a project. Create one from step 3 on **Home** or from **Projects**.

1. **Goal and scope** in your own words, typed or dictated.
2. **Task plan** on a four-column board. Ask the model to propose tasks after previewing the exact request (your goal, your scope and the signal types and counts of the open code). Only the ones you accept are saved.
3. **Investigate** the whole goal, or one task from its card. A task being investigated moves to *In progress* and then to *To review*, never straight to *Done*. Ask follow-up questions in the same investigation. The agent can suggest tasks; you decide whether they enter the plan.
4. **Review and decide** holds proposed file changes and the 5 most recent answers, with their files, lines and related findings. Each answer starts *Unverified* until you confirm or discard it. **Export session report** writes Markdown. File names are replaced by identifiers unless you include them; the model text may still mention them.

**The code of a project** · Loading code while a project is selected links them. The project remembers the folder, file or public URL, on this device only, so **Load again** is one click. **Forget** removes it. Contents are not stored there. Sessions and these locations are unencrypted in `sessions.sqlite3`, separate from projects, so earlier releases still open your projects.

### Investigation

With a review open, a session can start an investigation. The agent may list, search and read a masked copy of the text and the local signals, and suggest tasks. It cannot run commands or browse. In Collaborative mode you see the first message and every tool result before it is sent. Each question allows 8 model requests, 24 per investigation.

The app keeps a masked copy of up to 8 MiB of text in memory for this. Lines that look like secrets are hidden and `.env` values are removed when the file is read. HAR captures are excluded. Masking follows patterns and can miss a secret, so read each result before sending it. Project text is untrusted and can try to steer the model: treat the answer as unverified. Reviews reopened from a saved project and imported SARIF reports have no text to read.

### File changes

Changes are off until you tick **Let it propose file changes** for a session. It works for a local folder or a single local file, never for GitHub, ZIP or the demo.

- The model only proposes a replacement of some lines. **Nothing is written until you press Apply** on that change, in every mode, including Autonomous.
- You see the lines before and after, read from your disk. The old lines are not sent to the model.
- Writes stay inside the folder you loaded. The change is refused if the lines moved or changed, if it contains invisible characters, or if it targets `.git`.
- Files that can run on install, build or deploy are flagged.
- The original file is saved first under ArrozTex's data folder (`backups`, last 40, unencrypted: they can contain the secret you removed). **Undo** restores it if the file was not edited afterwards.
- **Load again and check** reads the code again and compares the local signals. A missing signal is not proof of a fix: rotate exposed keys and test your project.

## Local dictation

The Windows installer built in GitHub includes the [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp) engine. A **Speak** button with a microphone appears under the session goal, scope and follow-up. Audio is recorded in the app, written to a temporary file, transcribed on your device and deleted. Recordings stop at two minutes and silence is not transcribed. The text is added to the field for you to edit and nothing is sent by dictating.

The model is Cohere Transcribe 2 Nano (Apache 2.0, about 528 MB). If Hex already downloaded it, ArrozTex verifies and reuses that file. Otherwise pressing the button offers the download, with progress and cancel. The installer can ask the app to make that offer on first launch; it downloads nothing itself. Dictation is not available on Linux yet. A local build needs `packaging/windows.ps1 -Voice`, CMake and the Visual Studio C++ tools.

## Working modes

Each session has a mode. **Manual** contacts no model. **Collaborative**, the default, shows every message before it is sent. **Autonomous** asks once before an investigation and then sends the tool results without review, within the same request limit, until there is an answer or you stop it or leave the screen. File changes and task suggestions are always chosen by you. Use autonomous mode only with material you may share with your provider.

The interface uses Nieves Sans and Nieves Mono, renamed subsets of [Atkinson Hyperlegible](https://github.com/googlefonts/atkinson-hyperlegible-next) with fixed-width figures (`tools/fonts.py`, SIL OFL 1.1).

## AI providers

The Vercel preset requests up to 4,096 output tokens for each confirmed message. Reasoning models spend part of that budget before answering. This is a request parameter. Input and other charges depend on your account and model. Set a provider-side budget before testing. If the model rejects this parameter, the app does not retry without it. Other presets keep their existing request format.

In **AI provider**, select the service, check its destination, enter the model ID and apply the settings. The session agent uses this provider. It sends only what the session shows you, or what Autonomous mode tells you it will send, and the provider may charge for it.

| Preset | Base URL | Model |
| --- | --- | --- |
| [Vercel Token Pass](https://vercel.com/docs/ai-gateway/token-pass) | `https://ai-gateway.vercel.sh/v1` | `deepseek/deepseek-v4.1-flash` or an ID available on your plan |
| OpenAI | `https://api.openai.com/v1` | A Chat Completions model available to your account |
| Local | `http://127.0.0.1:11434/v1` | Model loaded in your own server |
| Compatible | Your trusted HTTPS endpoint | Non-streaming Chat Completions model |

ArrozTex adds `/chat/completions`. An API key, if present, is sent as a bearer credential. HTTP is restricted to loopback destinations. Task proposals send only your goal, scope and signal counts; an investigation also sends the masked text described above. The model has no shell. Its response is displayed as plain text. Review advice independently before taking action.

## Build

Use Go 1.27.5 and the dependencies pinned in [go.mod](go.mod). Windows requires NSIS 3 with Unicode support. Linux needs a C compiler, GTK 3 and WebKitGTK 4.1 development packages, pkg-config and dpkg-deb.

For the optional UI smoke test, use Node.js 24 with jsdom 31.3.0 installed in your test environment. Run `node tests/ui.cjs`, `node tests/workflow.cjs`, `node tests/redact.cjs`, `node tests/inventory.cjs`, `node tests/packs.cjs` and `node tests/defense.cjs` to exercise both languages, comparison and consent with a mock desktop bridge.

For release checks use `sh tools/notices.sh` and `sh tools/check-history.sh` on Linux with full Git history. For viewport tests run `python3 tools/check-layout.py` with Playwright and Chrome installed. The browser uses a synthetic desktop bridge and blocks HTTP requests.

### Windows PowerShell

With Go and NSIS on PATH, run the following from the repository root for an unsigned development installer.

```powershell
.\packaging\windows.ps1
```

### Linux and cross-compilation

```sh
mkdir -p dist
go mod download
go mod verify
go test -tags webkit2_41 ./...
go vet -tags webkit2_41 ./...
go build -buildvcs=false -trimpath -tags production,webkit2_41 -ldflags="-s -w" -o dist/arroztex .
sh packaging/linux.sh

go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --in packaging/winres.json --out app
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -tags production -ldflags="-s -w -H windowsgui" -o dist/ArrozTex.exe .
makensis -INPUTCHARSET UTF8 packaging/installer.nsi
```

### Windows signing

[windows.ps1](packaging/windows.ps1) supports Authenticode signing with an existing trusted code-signing identity in `Cert:\CurrentUser\My`. Use a Windows x64 build host with the Windows SDK SignTool on PATH. Keep the private key in its protected provider. Never upload certificates containing private keys, passwords or API keys to the repository.

```powershell
Get-ChildItem Cert:\CurrentUser\My -CodeSigningCert | Select-Object Subject, Thumbprint, NotAfter
.\packaging\windows.ps1 -Thumbprint 'REPLACE_WITH_YOUR_CERTIFICATE_THUMBPRINT'
```

The thumbprint selects the certificate. SignTool uses SHA-256 for file signatures and RFC 3161 timestamps. The build signs the app before packaging, signs the uninstaller through NSIS, then signs the installer. A failed signing step stops the build. The app and installer must pass verification with the selected identity and a timestamp. Distribute only the final verified output. Test installation and removal on a clean Windows system.

**ArrozTek** is the product author. Windows displays the identity validated by the certificate issuer. [Microsoft SmartScreen](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation) can still warn about a newly signed build.

### Native installation checks

The [native workflow](.github/workflows/native.yml) builds unsigned development packages for Windows Server 2022 and Ubuntu 24.04 on packaging changes. Inspect [job results](https://github.com/hallzyx/arroztex/actions/workflows/native.yml) for the exact commit. It checks installation, a second installation, native window startup and removal. CI builds the previous 1.0.0 release from a pinned commit and upgrades it in place. It checks that project and display pack databases remain byte-identical across the upgrade and removal. Windows 10 and 11 still need their own test matrix.

For a signed build, run the following on a **disposable Windows profile** containing the build outputs. The test installs the app twice, checks publisher identity and timestamps on the installer, installed app and uninstaller, checks registration, opens and closes the app, then uninstalls it. The script refuses to touch an existing installation.

```powershell
.\packaging\test-windows.ps1 -Installer .\dist\ArrozTex-1.6.0-Windows-x64.exe -Thumbprint 'REPLACE_WITH_YOUR_CERTIFICATE_THUMBPRINT'
```

Windows displays the identity established by the certificate issuer. Changing company metadata cannot establish publisher trust. A trusted signature alone does not guarantee the absence of [SmartScreen warnings](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). Keep system protections enabled.

## Roadmap

**1.6.0** is an unsigned development build. The remaining 1.0 checks include Windows 10 and 11, production signing and an authorized provider test.

Read the [maintainer handoff](HANDOFF.md), [roadmap](ROADMAP.md) and [acceptance checks](https://github.com/hallzyx/arroztex/issues/7) before starting a new milestone.

## Contributing

Use English Conventional Commits, for example `feat(har): preview redacted requests`. Keep each milestone independently testable.

Use synthetic examples. Keep real captures, credentials and private reports out of issues and commits. Include tests for coverage gaps and data leakage when changing a rule or export. See [LICENSE](LICENSE) and [third-party notices](AVISOS.txt).
