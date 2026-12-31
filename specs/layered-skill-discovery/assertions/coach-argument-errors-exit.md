---
id: coach-argument-errors-exit
parent: layered-skill-discovery
created: 2026-12-29T12:00:00Z
priority: 1
status: not_started
---

# `spekk coach` with an unknown flag exits with status 1

`spekk coach` takes no flags except `--help` and `-h`. When it drops a flag it does not know, the default coach session starts with permission prompts skipped: `spekk coach --meeting notes.txt` starts a session with no skill active and no transcript. A mistyped flag must not fall back to the default session, as a mistyped skill name must not (`coach-unknown-skill-exits`), and as an argument error does not on the builder (`builder-argument-errors-exit`).

## Success Criteria

- When an argument of `spekk coach` starts with `-` and is not `--help` or `-h` in the first position, the command prints an error that names the argument, points to `spekk coach --help`, starts no agent, and exits with status 1. This holds for the first argument and for an argument after a skill name, and for the `--flag=value` form.
- `spekk coach` with no argument, and `spekk coach --help`, `-h` or `help`, behave as before.
- A name that resolves as a coach skill behaves as before, including the transcript argument of `meeting`.
- `docs/cli-reference.md` states that `spekk coach` rejects an unknown flag.
