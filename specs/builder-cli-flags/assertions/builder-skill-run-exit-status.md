---
id: builder-skill-run-exit-status
parent: builder-cli-flags
created: 2026-12-22T12:00:00Z
priority: 1
status: done
---

# `spekk builder <skill>` exits with status 1 when its agent fails

A skill run (`spekk builder <skill>`) launches the builder agent once and exits, like `spekk builder --once` (`builder-supports-skills`). Its exit status must tell a script whether the session succeeded, as the exit status of `--once` does.

## Success Criteria

- When no signal interrupts a skill run and the agent exits with status 0, the command prints `Builder agent completed skill work` and exits with status 0.
- When no signal interrupts a skill run and the agent exits with a non-zero status, the command prints that the skill run did not succeed, does not print `Builder agent completed skill work`, and exits with status 1. This also holds with `--once`.
- A skill run that a signal interrupts keeps its behavior (`builder-skill-run-signals`). A skill run with `--dry-run` keeps its behavior (`builder-skill-run-flags`).
- `docs/cli-reference.md` states the exit status of a skill run whose agent fails.

**Tests:** cmd/spekk/builder_loop_exit_test.go (TestOnceBuilderUninterruptedBuildExitCodes/skill_run_*)
