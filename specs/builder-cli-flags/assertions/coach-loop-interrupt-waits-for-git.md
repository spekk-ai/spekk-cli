---
id: coach-loop-interrupt-waits-for-git
parent: builder-cli-flags
created: 2026-12-02T20:01:57Z
priority: 1
status: done
---

# The coach loop exits only after its spec commit step

When Ctrl+C or SIGTERM makes `spekk loop coach` exit and no coach agent is active, the loop does not leave a child process that writes to the repository. This is the guarantee that `loop-interrupt-waits-for-git` gives `spekk loop builder`.

This guarantee applies when the signal reaches only the loop process (for example, `kill -INT <pid>` or `kill -TERM <pid>`). A Ctrl+C in a terminal also signals the git child in the same process group, and that child can stop before it finishes.

## Success Criteria

- If the signal arrives while the spec commit step runs (`git status`, `git add specs/`, `git commit`), the loop waits for the step to finish, then exits with status 0. The commit that the step makes is in the repository.
- No coach agent starts after the signal.
- A second SIGINT or SIGTERM that arrives while the loop waits for the step exits the loop at once, with status 128 plus the signal number (130 for SIGINT, 143 for SIGTERM).
- A signal that arrives while no child runs (for example, during the pause between sessions) exits at once with status 0, as before.
- SIGTERM during a coach session behaves as `coach-loop-sigterm-during-session` says.

**Tests:** cmd/spekk/builder_loop_exit_test.go (TestLoopCoachSignalDuringCommitWaitsForGit, TestAgentLoopSignalsKeepOldBehavior/coach_SIGTERM_without_agent_exits_at_once)
