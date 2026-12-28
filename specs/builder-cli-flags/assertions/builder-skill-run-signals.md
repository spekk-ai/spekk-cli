---
id: builder-skill-run-signals
parent: builder-cli-flags
created: 2026-12-18T12:00:00Z
priority: 1
status: done
---

# `spekk builder <skill>` does not leave a builder agent running when a signal stops it

A skill run (`spekk builder <skill>`) launches the builder agent once and then exits, like `spekk builder --once`. It handles SIGINT and SIGTERM during that run like `--once`, so that no builder agent keeps running after the command has exited because one signal stopped it.

## Success Criteria

- When SIGTERM reaches only the `spekk builder <skill>` process (for example, `kill -TERM <pid>`) while the agent runs, the command forwards SIGTERM to the agent, waits for the agent to exit, and exits with status 1.
- Ctrl+C (SIGINT) while the agent runs goes to the agent, and the command waits for the agent to exit and exits with status 1. A second SIGINT also goes to the agent. After that second SIGINT, or after a SIGTERM, a further SIGINT or SIGTERM exits the command at once with status 128 plus the signal number.
- A skill run that a signal interrupted does not print `Builder agent completed skill work`, whatever the exit status of the agent.
- A skill run that no signal interrupts exits with the status that `builder-skill-run-exit-status` states.
- `docs/cli-reference.md` states this behavior.

**Tests:** cmd/spekk/builder_loop_exit_test.go (TestLoopBuilderSigtermDuringBuildWaitsForAgent/builder_signal-check for SIGTERM, and a second SIGINT or SIGTERM; TestOnceBuilderSignalsDuringBuild/skill_run_* for SIGINT, a second SIGINT, and a further signal; TestOnceBuilderReportsInterruptedBuild/builder_signal-check_agent_exits_0 for an interrupted agent that exits 0; TestOnceBuilderUninterruptedBuildExitCodes/skill_run_* for a skill run that no signal interrupts)
