---
id: builder-skill-run-flags
parent: builder-cli-flags
created: 2026-12-19T12:00:00Z
priority: 1
status: done
---

# `spekk builder <skill> --dry-run` does not launch the builder agent

A skill run (`spekk builder <skill>`) composes with `--once` (`builder-supports-skills`). This assertion states what it does with the other builder flags, so that `--dry-run` stays a safe preview on every builder run.

## Success Criteria

- `spekk builder <skill> --dry-run` prints the name of the skill it would run and exits with status 0. It does not launch Claude Code.
- `--spec`, `--assertion`, `--confirm`, `--exit-when-done` and `--interactive` have no effect on a skill run: it launches the agent once with the skill active, as it does without them.
- A skill run without `--dry-run` behaves as before, including its signal handling (`builder-skill-run-signals`).
- `docs/cli-reference.md` states which flags a skill run honors.

**Tests:** cmd/spekk/builder_loop_exit_test.go (TestSkillRunFlags/dry_run_starts_no_agent for `--dry-run`; TestSkillRunFlags/loop_flags_have_no_effect for the other flags; the skill run cases of TestOnceBuilderReportsInterruptedBuild, TestOnceBuilderSignalsDuringBuild, TestOnceBuilderUninterruptedBuildExitCodes and TestLoopBuilderSigtermDuringBuildWaitsForAgent for a skill run without `--dry-run`)
