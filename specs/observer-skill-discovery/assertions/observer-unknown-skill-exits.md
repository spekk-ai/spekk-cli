---
id: observer-unknown-skill-exits
parent: observer-skill-discovery
created: 2026-12-24T12:00:00Z
priority: 1
status: not_started
---

# `spekk observer <name>` with a name that is not an observer skill exits with status 1

A skill name as the first positional argument launches one session with that skill active (`run-observer-detects-skill`). When the name matches no observer skill, the command must not fall back to a scan: a mistyped skill name would then run an unattended scan that can push a branch and open a PR, while the user expects one skill session. The builder already behaves this way (`builder-unknown-skill-exits`).

## Success Criteria

- When the first positional argument of `spekk observer` does not resolve as an observer skill in any skill layer, and is not one of the observer subcommands (`digest`, `scan-check`, `announce`, `install-cron`, `uninstall-cron`), the command prints an error that names the argument and says that no observer skill has that name. It also lists the available observer skills or points to `spekk observer --help`.
- The command starts no agent and exits with status 1. This also holds with `--headless` and `--quiet`.
- `spekk observer` with no positional argument runs a scan as before.
- A name that resolves as an observer skill behaves as before.
- The observer subcommands behave as before.
- `docs/cli-reference.md` states that an unknown observer skill name is an error.
