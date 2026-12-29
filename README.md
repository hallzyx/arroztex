![ArrozTex — Review locally. Verify your fixes.](docs/banner.svg)

# ArrozTex

**0.3.0** · Windows 10/11 x64 and Linux amd64 · English and Spanish · [MIT](LICENSE) · By **ArrozTek**

ArrozTex helps you review a project or browser capture before sharing it. Open a local copy, follow a signal to its source, and compare your revised copy with the original. An optional AI assistant can turn the results into a prioritized checklist.

Built in Go with Wails. The desktop app runs without Docker, a database, a dedicated GPU or an AI account.

[Try the demo](#try-the-demo) · [Redact HAR](#redact-a-har-capture) · [Data flow](#data-flow) · [AI providers](#ai-providers) · [Build](#build) · [Signing](#windows-signing) · [Roadmap](#roadmap)

## Try the demo

1. Launch **Atlas Lab**. The included 12 synthetic files trigger seven signals. Open **Privacy** on the map and mark a signal reviewed.
2. Select **Remediation → Try second version**. Expect one new signal, three persistent signals and four that disappeared. Filter by status and open a row to inspect its original or current location.
3. Choose **Ask AI for a plan** to preview the request locally. You can stop here without providing a key.
4. Use **Export report** to save a Markdown summary under a new filename. Review the metadata before sharing.

For your own material, choose **Open file**. Review a ZIP, UTF-8 text file or HAR capture. Apply changes in a trusted editor to a separate copy. Choose **Remediation → Open revised copy** and keep the same internal paths or standalone filename. Use separate folders for standalone copies.

| Result | How to interpret it |
| --- | --- |
| New | Check the newly observed rule and path. A rename can look like a new signal. |
| Persistent | The same rule still matches at that path. Line shifts are ignored. |
| No longer detected | The path was read again without that match. Confirm the change manually. |
| Unverified | The comparison lacks evidence, for example when a file is missing, duplicated or skipped. |

A review mark records your progress. Only reopening a copy runs the checks again. Comparison follows rule, path and signal type, so two different values at one location can produce the same result.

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

**Builds labeled `unsigned` have no verified Windows publisher.** Check provenance and hashes before installation. Keep platform protections enabled. On Debian-compatible systems, install a trusted build from its download folder with `sudo apt install ./ArrozTex-0.3.0-Linux-amd64.deb`.

## Data flow

```mermaid
flowchart TD
  A[User-selected file] --> B[Bounded reader]
  B --> C[Local rules and HAR checks]
  C --> D[In-memory reviews]
  C --> M[Standalone HAR metadata]
  M --> N[Local copy preview]
  N -->|Save as new file| O[Read back and check]
  D --> E[Compare two versions]
  D --> F[Review map and priorities]
  E --> G[Markdown report]
  F --> G
  E --> H[Aggregate preview]
  F --> H
  H --> I{User confirms?}
  I -->|Yes| J[Selected provider]
  I -->|No| K[Stay local]
  J --> L[Plain text advice]
```

| Component | Responsibility |
| --- | --- |
| [review.go](review.go) | Nine rules for secrets, session data, permissions, suspicious instructions, invisible characters and installation behavior. Structured HAR header and cookie checks. |
| [har.go](har.go) and [har_desktop.go](har_desktop.go) | Rebuild a capture using only approved metadata and verify the output locally. |
| [compare.go](compare.go) | Matches signals across revisions using in-memory path fingerprints. |
| [app.go](app.go) | Native dialogs, up to 12 in-memory reviews and exclusive creation of redacted reports. |
| [assistant.go](assistant.go) | Builds the request again before sending, checks the preview, rejects redirects and limits responses. |
| [ui](ui) | Embedded HTML, CSS and JavaScript. No external UI assets or Node build step. |

### Privacy and limits

- Inputs stay on the machine. The app reads archives in memory without extracting files or executing scripts. Filenames are visible on screen. Reports replace paths with file IDs and omit original values and model responses.
- ZIP limits are 64 MiB on disk, 8,000 entries, 32 MiB declared uncompressed read budget and 3 MiB per file. The reader skips binary data, nested archives, archived links and unreadable entries. HAR files must include a readable `log.entries` array.
- Up to 500 groups are retained per review. Text rules report the first matching line per file. Structured session checks report the first matching HAR entry and a count. Pattern matches can miss problems or flag harmless examples.
- Reviews and provider keys last for the session. Only the language preference is intentionally persisted by the app. OS and webview storage policies still apply. There is no telemetry or automatic updater.

## AI providers

In **AI provider**, select the service, check its destination, enter the model ID and apply the settings. Open **AI assistant**, review the exact message and press **Confirm and send** only if you agree to the provider's processing and possible charges.

| Preset | Base URL | Model |
| --- | --- | --- |
| [Vercel Token Pass](https://vercel.com/docs/ai-gateway/token-pass) | `https://ai-gateway.vercel.sh/v1` | `deepseek/deepseek-v4.1-flash` or an ID available on your plan |
| OpenAI | `https://api.openai.com/v1` | A Chat Completions model available to your account |
| Local | `http://127.0.0.1:11434/v1` | Model loaded in your own server |
| Compatible | Your trusted HTTPS endpoint | Non-streaming Chat Completions model |

ArrozTex adds `/chat/completions`. The request includes the model, a fixed task, rule labels, counts and any comparison totals. An API key, if present, is sent as a bearer credential. HTTP is restricted to loopback destinations. The assistant receives no file contents, paths or shell access. Its response is displayed as plain text. Review advice independently before taking action.

## Build

Use Go 1.27.5 and the dependencies pinned in [go.mod](go.mod). Windows requires NSIS 3 with Unicode support. Linux needs a C compiler, GTK 3 and WebKitGTK 4.1 development packages, pkg-config and dpkg-deb.

For the optional UI smoke test, use Node.js 24 with jsdom 31.3.0 installed in your test environment. Run `node tests/ui.cjs` to exercise both languages, comparison and consent with a mock desktop bridge.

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

## Roadmap

- **0.2.0** — Bilingual desktop and setup, prioritized actions, revision comparison, optional AI verification plans and signing support.
- **0.3.0** — Preview, save and verify a redacted HAR without changing the source.
- **0.4 proposal** — Optional local review history with explicit save and deletion controls.
- **Later** — Import existing defensive reports, group duplicate findings and track manual verification evidence. An experimental Blood implementation can be evaluated separately against synthetic fixtures.

## Contributing

Use English Conventional Commits, for example `feat(har): preview redacted requests`. Keep each milestone independently testable.

Use synthetic examples. Keep real captures, credentials and private reports out of issues and commits. Include tests for coverage gaps and data leakage when changing a rule or export. See [LICENSE](LICENSE) and [third-party notices](AVISOS.txt).
