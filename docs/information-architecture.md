# Information architecture

One linear path: **project → code → session**.

| Term | Meaning | Where |
|---|---|---|
| Project | Saved workspace for one job. Remembers its code and holds sessions and saved reviews. | Home step 1, Projects |
| Code | A folder, repository or file loaded in memory. Its screens appear only while it is open. | Home step 2, session header |
| Session | One investigation: goal, plan, investigate, results. | Home step 3, Projects |
| Tools | Work without a project: text redaction, inventory comparison, HAR redaction. | Sidebar |

## Usability check (Nielsen), 1.3.0

Walked with `python tools/walkthrough.py OUTPUT` (simulated engine). From first launch to a confirmed result takes 9 clicks plus typing the names and goal.

| Heuristic | How it is met | Still open |
|---|---|---|
| Visibility of status | Numbered steps with marks, import progress, task lanes. | |
| Match with the real world | Project, code, session, result. | "HAR" and "CycloneDX" remain technical. |
| User control | Cancel, stop, skip the tour, forget a location, discard a result. | No undo after removing a task. |
| Consistency | One name per screen; helpers lead back to the session. | |
| Error prevention | The agent only reads the code of the current project; nothing is sent unapproved. | |
| Recognition over recall | The project offers to reload its code. | |
| Flexibility | Investigate the whole goal or one task; three modes. | No shortcuts for sessions. |
| Minimalist design | Review screens hidden without code; one entry per AI helper. | The session is a long page. |
| Error recovery | Messages say what to do; a failed step keeps the previous one. | |
| Help | First-run tour and Help page. | |

This is a design review by the developer, not a test with users.
