---
id: builder-sigterm-during-build
parent: builder-cli-flags
created: 2026-11-28T22:20:00Z
priority: 1
status: done
---

# Continuous `spekk builder` does not leave a builder agent running when one SIGTERM stops it

When continuous `spekk builder` (no `--once`) receives SIGTERM while a builder agent runs, the command does not exit until that agent exits. No builder agent keeps running after the command has exited. A second SIGINT or SIGTERM while the command waits makes it exit at once, and the agent can then keep running.

## Success Criteria

- When SIGTERM reaches only the `spekk builder` process (for example, `kill -TERM <pid>`) during an active build, the command forwards SIGTERM to the builder agent and waits for the agent to exit.
- After the agent exits, the command does not start another builder agent. It prints the completion-count line and exits with status 0. The count does not include the interrupted build.
- A second SIGINT or SIGTERM while the command waits for the agent exits the command at once with status 128 plus the signal number.
- One Ctrl+C (SIGINT) during an active build behaves as before: it goes to the agent, and the command keeps running after the agent exits (`exit-when-done-flag`).
- SIGTERM when no builder agent runs behaves as before.
- `spekk builder --once` does not leave a builder agent running either. When SIGTERM reaches only the `spekk builder --once` process during an active build, the command forwards SIGTERM to the agent, waits for the agent to exit, and exits with status 1. It does not print `Builder agent completed work`. A second SIGINT or SIGTERM while it waits exits at once with status 128 plus the signal number.

**Tests:** cmd/spekk/builder_loop_exit_test.go (TestLoopBuilderSigtermDuringBuildWaitsForAgent/builder, TestLoopBuilderSigtermDuringBuildWaitsForAgent/builder_--once, TestAgentLoopSignalsKeepOldBehavior)
