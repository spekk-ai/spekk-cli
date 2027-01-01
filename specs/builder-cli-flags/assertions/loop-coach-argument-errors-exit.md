---
id: loop-coach-argument-errors-exit
parent: builder-cli-flags
created: 2027-01-01T12:00:00Z
priority: 1
status: not_started
---

# `spekk loop coach` with an argument prints help or exits with status 1

`spekk loop coach` takes no argument. When it drops one, the coach loop starts with permission prompts skipped and commits specs after each session: `spekk loop coach --help` starts the loop instead of printing help, and `spekk loop coach --exit-when-done`, a flag that `spekk loop builder` takes, starts a loop that does not exit. An argument must not fall back to the loop, as it does not on `spekk loop builder`, `spekk builder` (`builder-argument-errors-exit`) or `spekk coach` (`coach-argument-errors-exit`).

## Success Criteria

- `spekk loop coach --help`, `spekk loop coach -h` and `spekk loop coach help` print help for `spekk loop coach`, start no agent, and exit with status 0.
- Any other argument after `coach` makes the command print an error that names the argument and points to `spekk loop help`. It starts no agent, makes no commit, and exits with status 1. This holds for a flag, a `--flag=value` form, and a word that is not a flag.
- `spekk loop coach` with no argument behaves as before.
- `docs/cli-reference.md` states that `spekk loop coach` takes no argument and rejects one.
