# Code signing policy and application guide

ArrozTek develops ArrozTex in [hallzyx/arroztex](https://github.com/hallzyx/arroztex). The current public test builds are unsigned. No production signing certificate, service approval or trusted Windows publisher is confirmed. Company metadata, Git commit verification and SHA-256 checks do not establish an Authenticode publisher.

## Before requesting a certificate

1. Decide which publisher users should see. For the ArrozTek name, ask a code-signing issuer whether your documented legal identity or registered trade name qualifies and what subject will appear on Windows. Confirm the issuer serves your country before paying. A personal certificate may display a personal legal name. Store private keys only in an issuer-supported hardware or managed signing provider.
2. To apply for free open-source signing, read the [SignPath Foundation terms](https://signpath.org/terms) and use its [application](https://signpath.org/apply). The Foundation appears as the publisher under its certificate. Eligibility and approval belong to the Foundation. A different repository's application does not establish approval for this one.
3. Gather the public MIT license, maintainer and reviewer roles, documented source and build workflow, a stable public release link for the requested installer format, the download description and the privacy policy. Temporary CI artifacts expire. Review all bundled dependencies and their redistribution terms. Confirm multi-factor authentication and the required review process before applying.
4. Describe the local file review and optional AI features accurately. The Foundation restricts security tools and distinguishes development artifact review from active testing of the execution environment. Ask it to assess this project. Do not represent eligibility as settled.

## Scope and privacy

The owner controls repository changes and release authorization. Before enabling production signing, document actual reviewers, require human approval, restrict allowed source revisions and configure the trusted build origin. The native CI runs have read-only repository permissions and no signing credentials. ArrozTex currently supports a Windows certificate store workflow. A hosted signing integration would require separate setup and validation.

The app reviews selected files locally. It does not run imported code, install packages from inventories or scan other devices. Only an explicitly approved AI request goes to the selected provider. The [README](../README.md) describes local unencrypted storage, data handling and the fields in provider requests. The per-user Windows installer adds files, a shortcut and uninstall registration. Uninstall leaves the application data directory intact.

## Verification before release

Use the [Windows signing instructions](../README.md#windows-signing) on an authorized Windows host. Require the expected signer, a trusted chain and timestamp on the app, uninstaller and final installer. Test a disposable profile using the signed test command. Check the publisher shown on a clean system, retain the SHA-256 and record the release commit. Never commit a token, private key or password. Never ask a user to install a test root or disable Windows protection.
