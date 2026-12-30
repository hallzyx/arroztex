# Information architecture

One linear path: **project → code → session**.

| Term | Meaning | Where |
|---|---|---|
| Project | Saved workspace for one job. Remembers its code and holds sessions and saved reviews. | Home step 1, Projects |
| Code | A folder, repository or file loaded in memory. Its screens appear only while it is open. | Home step 2, session header |
| Session | One investigation: goal, plan, investigate, review. | Home step 3, Projects |
| Tools | Work without a project: text redaction, inventory comparison, HAR redaction. | Sidebar |

## Usability check (Nielsen), 1.4.0

Walked with `python tools/walkthrough.py OUTPUT` (simulated engine). The path covers creating the project, investigating, approving a change, checking it, a follow-up and confirming the answer: 16 clicks plus typing.

| Heuristic | How it is met | Still open |
|---|---|---|
| Visibility of status | Numbered steps, change states, signals before and after, download progress. | |
| Match with the real world | Before and after lines; "Apply", "Reject", "Undo". | "HAR" and "CycloneDX" remain technical. |
| User control | Every write approved and reversible; cancel, stop, skip. | No undo after removing a task. |
| Consistency | One review step holds changes and answers. | |
| Error prevention | Editing off by default, disabled for read-only sources, stale changes refused, risky files flagged. | |
| Recognition over recall | A button takes you to pending changes; the key form appears where it blocks. | |
| Flexibility | Follow-up chips, three modes, voice. | No keyboard shortcuts for sessions. |
| Minimalist design | One AI entry point; voice offer only when asked. | The session is a long page. |
| Error recovery | Undo and backups; messages say what to do. | |
| Help | First-run tour and Help page. | |

This is a design review by the developer, not a test with users.
