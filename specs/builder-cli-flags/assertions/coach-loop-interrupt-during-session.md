---
id: coach-loop-interrupt-during-session
parent: builder-cli-flags
created: 2026-12-06T12:00:00Z
priority: 1
status: done
branch: observer/coach-loop-ctrl-c-leaves-session-running
---

# Ctrl+C during a coach session waits for the session and commits its specs

`spekk loop coach` tells its operator to press Ctrl+C to exit. When Ctrl+C (SIGINT) arrives while a coach agent runs, the loop does not exit before that agent exits, and it commits the specs that the session wrote. This matches what `spekk loop builder` does on Ctrl+C during a build (`exit-when-done-flag`), except that the coach loop then stops.

## Success Criteria

- When SIGINT reaches the loop during a coach session, the loop makes sure that the coach agent gets SIGINT. This includes the case where SIGINT reaches only the loop process (for example, `kill -INT <pid>`). The loop then waits for the agent to exit.
- After the agent exits, the loop runs its spec commit step for that session (`git add specs/`, then a commit with the message `Add new specs from coach session <n>`). It starts no other coach agent and exits with status 0.
- A second SIGINT or SIGTERM while the loop waits for the agent or for the commit step exits the loop at once, with status 128 plus the signal number.
- SIGTERM during a session still skips the commit step (`coach-loop-sigterm-during-session`). A signal when no coach agent runs still behaves as `coach-loop-interrupt-waits-for-git` says.

**Tests:** cmd/spekk/builder_loop_exit_test.go (TestAgentLoopSignalsKeepOldBehavior/coach_SIGINT_during_session_commits_the_session)
