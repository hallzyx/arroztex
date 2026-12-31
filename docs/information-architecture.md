# Information architecture

One linear path: **project → code → session**.

| Term | Meaning | Where |
|---|---|---|
| Project | Saved workspace for one job. Remembers its code and holds sessions and saved reviews. | Home step 1, Projects |
| Code | A folder, repository or file loaded in memory. Its screens appear only while it is open. | Home step 2, session header |
| Session | One investigation: goal, plan, investigate, review. | Home step 3, Projects |
| Attack response | Log analysis and response plan. No project needed. | Sidebar, Home |
| Tools | Every standalone tool, grouped by need. | Sidebar |

## Usability check (Nielsen), 1.5.0

Walked with real engine output on a synthetic attack: from Home, one click to Attack response, one to the simulated attack, one to the plan.

| Heuristic | How it is met | Still open |
|---|---|---|
| Visibility of status | The result scrolls into view with a count of serious sources. | |
| Match with the real world | Tools grouped by need: under attack, before publishing, before sharing. | Log and header terms remain technical. |
| User control | Nothing is run; every block step has its undo. | The incident is lost on exit unless exported. |
| Error prevention | No commands for internal addresses or non-addresses. | A proxy with a public address can still be proposed; the step says to confirm. |
| Recognition over recall | One catalog instead of a long sidebar. | |
| Help | Each tool says when to use it, where to get the input and offers an example. | No beginner glossary. |

This is a design review by the developer, not a test with users.

## Usability check (Nielsen), 1.6.0

Walk: code review or incident → "Send to my agent" → read the text → copy. Connecting is the second option on the same screen.

| Heuristic | How it is met | Still open |
|---|---|---|
| Visibility of status | The exact text is shown before copying. | ArrozTex cannot tell whether the agent connected. |
| Error prevention | Copy is disabled with nothing selected; the folder is picked, not typed. | A moved app or folder breaks the registration. |
| Recognition over recall | One command per agent, ready to copy. | A terminal is still needed for option 2. |
| Help | A sample sentence to ask the agent. | |
