# Offline backup and recovery

ArrozTex stores local projects and optional display packs separately. These files may contain private notes and are unencrypted. Do not attach them to issues or send them to a provider.

## Before an upgrade

1. Save each review you need in Projects. Check the latest saved entry and write down the project and review counts. Session-only answers, raw imports and unsaved drafts are outside the backup.
2. Close every ArrozTex window. Use the same OS account that saved the data. On Windows, open `%LOCALAPPDATA%\ArrozTex`. On Linux use `$XDG_CONFIG_HOME/ArrozTex` or `~/.config/ArrozTex`. The Windows application directory under Programs is separate.
3. Copy the closed data directory into a fresh, private backup location. Include `projects.sqlite3`, `display-packs.sqlite3` if present and any matching journal, WAL or SHM sidecars. Never mix files from separate backups. Do not copy the database while the application is running.
4. Compare sizes and SHA-256 hashes of the source and backup files. Keep the backup protected. Only restore a backup you trust.

## Restore without overwriting existing data

Close the app. Keep any existing data directory intact by moving it to a new recovery location. Copy the complete backup into the original location. Reopen Projects, verify counts, open a comparison and confirm its notes. Inspect Display packs separately. Save a synthetic review and reopen it to confirm writes work. On failure, close the app, preserve the unsuccessful restore separately and return the original directory to its original name. Never delete a journal to force a database to open.

When a save fails, keep the window open. Check free space and permissions, retry and confirm the new history entry before closing. Canceling a provider call discards late responses but cannot retract a request already received.

## Automated evidence

On Linux with full Git history and build prerequisites, run `sh tools/check-history.sh`. It extracts five pinned releases in temporary directories and uses their own writers to create synthetic databases. The current reader checks a closed copy, restores the comparison and version-specific metadata, appends a review, reopens another copy and runs SQLite integrity checks. Project schema and snapshot version remain at 1.

The default suite also tests the SQLite page limit, an interrupted transaction with a nonempty rollback journal, pack transaction failure and cancellation of an in-flight mocked provider. A page limit simulates a full database. It does not reproduce a physical drive failure, filesystem corruption or every possible interruption.
