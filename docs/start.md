# Your first offline review

[Install the desktop application](../README.md#install) using a verified build. Compare its SHA-256 with the matching release record using `Get-FileHash` on Windows or `sha256sum` on Linux. An unsigned candidate has no verified Windows publisher. Leave system protections on. For an upgrade, make a [closed backup](recovery.md) first.

1. Launch ArrozTex. Use the header selector for **English** or **Español**. Atlas Lab contains 12 synthetic files. If the demo is closed, choose **Guide & privacy → Load demo**.
2. Open **Signals**, inspect a sample and mark it reviewed. This tracks a manual decision. It does not modify the source.
3. Choose **Remediation → Try second version**. Check for one new, three persistent and four no longer detected signals. Use **Guided review** to decide what to verify. All three stages work without a provider.
4. In **Projects**, create `Practice` and choose **Save current review**. Confirm there is a new row, exit, reopen the project and choose **Open** on that row. Return to **Remediation** to verify the comparison.
5. Choose **Export report** and a fresh Markdown filename. Read the counts before sharing. Keep the file private even when identifiers have replaced paths.
6. In **Projects** choose **Delete project** and confirm the exact project name. Verify it disappears. Close any remaining session reviews separately. Delete the exported report and backups separately if no longer needed.

## What stays on disk

Projects and optional display packs live in separate [unencrypted databases](recovery.md). Saved project names, notes and evidence can identify people. Keep secrets out of them. The app remembers the language in webview storage. Removing the app preserves the databases. Deleting a project does not sanitize a disk or remove independent copies. Protect your OS account and backups.

Raw files, inventory details, provider keys and answers are session data. Unsaved work is lost on exit. The optional assistant sends a previewed request to the configured provider after confirmation. A provider receives authentication separately and may retain requests under its own policy. Canceling cannot recall a sent message.

## When something goes wrong

| Symptom | Action |
| --- | --- |
| Empty window on Windows | Check the [WebView2 prerequisite](../README.md#install). Restart the app after installing the runtime. |
| Review incomplete | Check size and skipped-file counts. Use a smaller supported copy. Never interpret a skipped file as safe. |
| Cannot save | Keep the app open. Check free space and permissions, retry and verify the history row before closing. Use a new name for exports. |
| Profile inaccessible | Confirm the OS account. Preserve the complete profile and follow [recovery](recovery.md). Avoid repeated writes to the original. |
| AI unavailable | Continue with the offline checklist. Verify the provider and model before a new request. Never share a key with support. |

For a routine [support issue](https://github.com/hallzyx/arroztex/issues/new), include OS, app version, language and steps using the demo. For sensitive problems follow [private reporting](../SECURITY.md).
