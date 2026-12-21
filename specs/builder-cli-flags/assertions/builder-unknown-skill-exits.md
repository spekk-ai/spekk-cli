---
id: builder-unknown-skill-exits
parent: builder-cli-flags
created: 2026-12-20T12:00:00Z
priority: 1
status: not_started
---

# `spekk builder <name>` with a name that is not a builder skill exits with status 1

A skill name as the first positional argument launches one session with that skill active (`builder-supports-skills`). When the name matches no builder skill, the command must not fall back to the continuous build loop: a mistyped skill name would then build and commit every open assertion, with permission prompts skipped, while the user expects one session.

## Success Criteria

- When the first positional argument of `spekk builder` does not resolve as a builder skill in any skill layer, the command prints an error that names the argument and says that no builder skill has that name. It also lists the available builder skills or points to `spekk builder --help`.
- The command starts no agent, runs no `spekk next` loop, and exits with status 1. This also holds with `--dry-run`, `--once` and `--interactive`.
- `spekk builder` with no positional argument behaves as before.
- A name that resolves as a builder skill behaves as before (`builder-skill-run-flags`, `builder-skill-run-signals`).
- `docs/cli-reference.md` states that an unknown skill name is an error.
