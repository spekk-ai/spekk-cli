---
id: builder-skill-run-flags
parent: builder-cli-flags
created: 2026-12-19T12:00:00Z
priority: 1
status: not_started
---

# `spekk builder <skill> --dry-run` does not launch the builder agent

A skill run (`spekk builder <skill>`) composes with `--once` (`builder-supports-skills`). This assertion states what it does with the other builder flags, so that `--dry-run` stays a safe preview on every builder run.

## Success Criteria

- `spekk builder <skill> --dry-run` prints the name of the skill it would run and exits with status 0. It does not launch Claude Code.
- `--spec`, `--assertion`, `--confirm`, `--exit-when-done` and `--interactive` have no effect on a skill run: it launches the agent once with the skill active, as it does without them.
- A skill run without `--dry-run` behaves as before, including its signal handling (`builder-skill-run-signals`).
- `docs/cli-reference.md` states which flags a skill run honors.
