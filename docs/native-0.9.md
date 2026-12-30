# ArrozTex 0.9.0 · Native installation evidence

The [native workflow](https://github.com/hallzyx/arroztex/actions/runs/52669906262) built [822e25e](https://github.com/hallzyx/arroztex/commit/822e25e90948fbd41c51fbd578dbd116ca9de95c) and rebuilt the previous release at [70f5490](https://github.com/hallzyx/arroztex/commit/70f54905f7bfa4ded24614ef3d48b3ba3f536699). Both jobs used disposable profiles. A project with a saved review and an enabled display pack came from the previous version's writer.

| Check | [Windows Server 2022 x64](https://github.com/hallzyx/arroztex/actions/runs/52669906262/job/162998397788) | [Ubuntu 24.04 amd64](https://github.com/hallzyx/arroztex/actions/runs/52669906262/job/162998397984) |
| --- | --- | --- |
| Install 0.8, upgrade to 0.9, then reinstall 0.9 | Passed | Passed |
| Installed binary matches build output | Passed | Passed |
| Desktop startup | Responsive window and graceful close | Native window detected under Xvfb |
| Remove application | Executable, uninstaller, registration and shortcut removed | Executable and desktop entry removed |
| Original project and pack databases | Byte-identical after upgrade and removal | Byte-identical after upgrade and removal |
| Authenticode | Installer, app and uninstaller explicitly checked as unsigned | Not applicable |

## Tested installer digests

The downloaded CI archives were checked against their GitHub artifact digests. Each contained one installer. These SHA-256 values match the individual files recorded by the jobs.

| File | SHA-256 |
| --- | --- |
| ArrozTex-0.9.0-Windows-x64-unsigned.exe | `f29199cf053a94098f0ea4942e5f36b25cbad18021767e5dfe9f8df71bd075d5` |
| ArrozTex-0.9.0-Linux-amd64.deb | `81be0ebfd128912e0aba461e0e2a3a7f21d1859688b02d72372dce6d52aff2f0` |

Actions retains these artifacts for seven days. Separately built packages can have different bytes. No trusted code-signing certificate was available. ArrozTek is the author recorded in metadata. Windows 10, Windows 11, a clean 0.9 install on those systems, SmartScreen behavior, signed-package checks and a physical power-loss test remain unverified. See [signing](code-signing.md) and [recovery](recovery.md).
