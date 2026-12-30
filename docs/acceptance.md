# 1.0 release acceptance

Record each result in [issue #6](https://github.com/hallzyx/arroztex/issues/6) with the build SHA, package digest, system and build number, locale, scaling, expected and actual results. Use a disposable ordinary user and synthetic data. Keep FAIL and UNTESTED separate. Record a failed step before continuing and link its regression test after a fix.

## 10.3 · Client systems

Run each row separately. Hosted server checks are recorded in the [candidate notes](1.0.md).

| Environment | Clean profile | Upgrade from 0.9 | Recovery | Remove |
| --- | --- | --- | --- | --- |
| Windows 10 x64 | Pending | Pending | Pending | Pending |
| Windows 11 x64 | Pending | Pending | Pending | Pending |
| Interactive Linux amd64 desktop | Pending | Pending | Pending | Pending |

1. Verify installer provenance before launch. Record the Windows publisher prompt and WebView2 runtime version. Stop if blocked by an OS protection. Use a trusted build. Test Spanish setup and English setup in distinct accounts.
2. Open the [first review](start.md) without provider access. Verify locale detection, manual selection and persistence after reopening. Check the map, keyboard focus, scrolling, dialogs and long labels at 100%, 125% and 150% scaling. Include a small laptop display.
3. Save a comparison and a private synthetic note. Activate the sample display pack. Close all windows. Back up the profile, then install the new package. Check project counts, pack, comparison and language. Save a second entry and verify both after restarting.
4. Follow the [recovery procedure](recovery.md) on a separate copy. Validate the 0.9 backup with the old app. Reopen the new copy in 1.0 and verify the second entry. Keep real profiles out of this test.
5. Export a report, then repeat with the same name. Confirm the first file is unchanged. Delete the practice project, restart and verify it stays deleted. Repeat with a retained practice project and uninstall. Verify only application files and shortcuts are removed. Record any unexpected leftovers.

## 10.4 · Live provider

This requires owner consent, a controlled account with an approved spending limit, and a compatible model. Stop if these are missing. Enter credentials directly in the app. Keep logs, screen capture and clipboard sharing off while entering secrets.

1. Use only Atlas Lab. In Guided review, check that the offline guide works first. Preview Vercel, verify the model, fixed gateway destination, 4,096 output-token request and exact message. Confirm no path, note, credentials or raw input appears. Cancel before sending and check the attempt remains available.
2. Authorize a single synthetic request within the agreed budget. Record the outcome and provider usage separately. Do not retry automatically or spend additional credit without authorization. Cancellation after transmission can still incur charges.
3. Inspect the local report for private fields or provider text. Clear the configuration and confirm offline operation. Record only redacted results in the ticket. A simulated transport covers cancellation during a request without billing.

## 10.5 · Publisher

Review the dependency inventory and [signing procedure](code-signing.md). Verify the issuer-approved publisher with the owner. Build on the trusted signing system. Check the installer, installed executable and uninstaller with the expected certificate and timestamp. Record Windows prompts on both client systems. An unsigned rejection test only checks the failure path.

## 10.6 · Release owner

After all checks pass, record approval for the exact source and final packages. Recompute hashes after signing. Publish the approved tag, source, provenance, installer hashes and known limitations. Redownload from the public release in a clean account, compare the hashes, verify signatures and repeat the first review. If verification fails, stop distribution and document recovery before retrying.
