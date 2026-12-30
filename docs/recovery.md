# Offline backup and recovery

ArrozTex stores local projects and optional display packs separately. These files may contain private notes and are unencrypted. Do not attach them to issues or send them to a provider.

## Before an upgrade

1. Save each review you need in Projects. Check the latest saved entry and write down the project and review counts. Session-only answers, raw imports and unsaved drafts are outside the backup.
2. Close every ArrozTex window. Use the same OS account that saved the data. On Windows, open `%LOCALAPPDATA%\ArrozTex`. On Linux use `$XDG_CONFIG_HOME/ArrozTex` or `~/.config/ArrozTex`. The Windows application directory under Programs is separate.
3. Copy the closed data directory into a fresh, private backup location. Include `projects.sqlite3`, `display-packs.sqlite3` and `sessions.sqlite3` if present and any matching journal, WAL or SHM sidecars. Never mix files from separate backups. Do not copy the database while the application is running.
4. Compare sizes and SHA-256 hashes of the source and backup files. Keep the backup protected. Only restore a backup you trust.

## Restore without overwriting existing data

Close the app. Keep any existing data directory intact by moving it to a new recovery location. Copy the complete backup into the original location. Reopen Projects, verify counts, open a comparison and confirm its notes. Inspect Display packs separately. Save a synthetic review and reopen it to confirm writes work. On failure, close the app, preserve the unsuccessful restore separately and return the original directory to its original name. Never delete a journal to force a database to open.

When a save fails, keep the window open. Check free space and permissions, retry and confirm the new history entry before closing. Canceling a provider call discards late responses but cannot retract a request already received.

## Automated evidence

On Linux with full Git history and build prerequisites, run `sh tools/check-history.sh`. It extracts six pinned releases (0.4 through 0.9) in temporary directories and uses their own writers to create synthetic databases. The current reader checks a closed copy, restores the comparison and version-specific metadata, appends a review, reopens another copy and runs SQLite integrity checks. Project schema and snapshot version remain at 1.

The default suite also tests the SQLite page limit, an interrupted transaction with a nonempty rollback journal, pack transaction failure and cancellation of an in-flight mocked provider. A page limit simulates a full database. It does not reproduce a physical drive failure, filesystem corruption or every possible interruption.

## 1.0 compatibility

| Data | Accepted contract | Retention |
| --- | --- | --- |
| Local review | UTF-8 text or HAR, ZIP up to 64 MiB and 8,000 entries, 3 MiB per file, 32 MiB total read | Only reviewed metadata can be saved. Skips limit coverage. |
| Imported findings | SARIF 2.1.0 or simple JSON findings, 3 MiB maximum | Normalized groups with opaque identifiers |
| [Inventory](inventory.md) | CycloneDX JSON 1.5 or 1.6, up to 4 MiB | Session only, optional counts export |
| Projects | SQLite user_version 1, snapshot version 1 | Optional comparisons, annotations, stage evidence and copy notes |
| Display packs | Schema 1 JSON up to 64 KiB, independent database with SQLite user_version 0 | Current state and one previous revision |

There is no irreversible migration from 0.9. New incompatible fields require a new format version and an explicit migration test. The reader refuses future database versions and future snapshots. Keep the files intact and use a matching release if that happens.

To return to 0.9, first back up the closed 1.0 profile separately. Use a verified previous installer in a separate account and restore a copy of the pre-upgrade backup. Newer edits remain in the 1.0 backup. The history test also opens a copy written by 1.0 in the pinned 0.9 reader and checks the new comparison, original copy note and active pack. This verifies data compatibility on synthetic fixtures only. Never open the sole copy of a profile in an older app.
