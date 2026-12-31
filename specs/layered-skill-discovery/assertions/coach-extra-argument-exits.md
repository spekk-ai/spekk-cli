---
id: coach-extra-argument-exits
parent: layered-skill-discovery
created: 2026-12-31T12:00:00Z
priority: 1
status: not_started
---

# `spekk coach` with an extra argument exits with status 1

`spekk builder` and `spekk observer` reject a second positional argument (`builder-argument-errors-exit`, `observer-argument-errors-exit`). `spekk coach` rejects an argument that starts with `-` (`coach-argument-errors-exit`), but it drops any other word after the skill name. `spekk coach coordinate extra` then starts a session with permission prompts skipped that ignores what the person typed. The meeting skill takes a transcript only when it is called `meeting`. Under its filename stem or its frontmatter id, the transcript is dropped with exit 0.

## Success Criteria

- The meeting skill reads one transcript argument under every name that starts it: the legacy alias `meeting`, its filename stem, and its frontmatter id. The agent gets the same message under each name, with the transcript or with the request for one.
- Any other positional argument after the skill name is an error: a second argument for a skill that takes none, or a third argument for the meeting skill. The command prints an error that names the argument, points to `spekk coach --help`, starts no agent, and exits with status 1.
- `spekk coach` with no argument, the help, and a single skill name behave as before.
- `docs/cli-reference.md` states that `spekk coach` rejects an extra argument.
