---
id: coach-loop-sigterm-during-session
parent: builder-cli-flags
created: 2026-11-28T22:20:00Z
priority: 1
status: done
---

# The coach loop does not leave a coach agent running when one SIGTERM stops it

When `spekk loop coach` receives SIGTERM while a coach agent runs, the loop does not exit until that agent exits. No coach agent keeps running after the loop has exited. A second SIGINT or SIGTERM while the loop waits makes it exit at once, and the agent can then keep running.

## Success Criteria

- When SIGTERM reaches only the loop process (for example, `kill -TERM <pid>`) during a coach session, the loop forwards SIGTERM to the coach agent and waits for the agent to exit.
- After the agent exits, the loop does not run the spec commit step and does not start another coach agent. It exits with status 0.
- A second SIGINT or SIGTERM while the loop waits for the agent exits the loop at once with status 128 plus the signal number.
- SIGINT or SIGTERM when no coach agent runs behaves as before: the loop exits with status 0. It exits at once unless the spec commit step runs; then it waits for the step first (`coach-loop-interrupt-waits-for-git`). SIGINT during a coach session behaves as `coach-loop-interrupt-during-session` says.

**Tests:** cmd/spekk/builder_loop_exit_test.go (TestLoopBuilderSigtermDuringBuildWaitsForAgent/loop_coach, TestAgentLoopSignalsKeepOldBehavior)
