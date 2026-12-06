---
slug: coach-loop-ctrl-c-leaves-session-running
type: missing_capability
severity: medium
status: resolved
created: 2026-12-06T12:00:00Z
announced: 2026-12-06T20:03:43Z
affected:
  - internal/agent/loop.go
  - specs/builder-cli-flags/assertions/coach-loop-sigterm-during-session.md
  - specs/builder-cli-flags/assertions/coach-loop-interrupt-waits-for-git.md
  - cmd/spekk/builder_loop_exit_test.go
---

# Ctrl+C during a coach session exits `spekk loop coach` before the session ends, and skips its spec commit

## Issue Description

`spekk loop coach` runs interactive coach sessions. Its banner says "Press Ctrl+C to exit gracefully". No spec makes a Ctrl+C during a session wait for that session. `coach-loop-sigterm-during-session` says that SIGINT "behave[s] as before: the loop exits with status 0 ... at once unless the spec commit step runs". The code and a test both require this.

As a result, a Ctrl+C during a session makes the loop exit 0 at once. It does not wait for the coach agent, and it does not run the spec commit step for that session. The coach agent is an interactive `claude` process with the terminal's stdin, and it does not have to exit on the first SIGINT. It can still be running after the loop has returned the terminal to the shell. The spec edits that the session made stay uncommitted.

The other loops already have this capability. On Ctrl+C during a build, `spekk loop builder` sends the signal to the agent, waits for it, and runs its commit step (`exit-when-done-flag`). On SIGTERM during a session, `spekk loop coach` waits for the agent (`coach-loop-sigterm-during-session`). Ctrl+C is the stop key that the coach loop tells its operator to use, and it is the only signal with no such guarantee.

## Evidence

- `internal/agent/loop.go`, `RunCoachLoop` signal goroutine: only SIGTERM goes through `stop.handle`. Every other signal calls `stop.stopLaunches()` and `go exitAfterSteps()`. The `steps` mutex is held only around `gitStageSpecsAndCommit`, so during a session it is free and the process exits 0 at once. SIGINT is not sent to `stop.active`, and nothing waits for `launchClaude` to return.
- `internal/agent/builder.go`, `launchClaude`: the agent gets `cmd.Stdin = os.Stdin`, so the coach session is interactive.
- `specs/builder-cli-flags/assertions/coach-loop-sigterm-during-session.md`, last criterion: "SIGINT, and SIGTERM when no coach agent runs, behave as before: the loop exits with status 0. It exits at once unless the spec commit step runs".
- `specs/builder-cli-flags/assertions/coach-loop-interrupt-waits-for-git.md` covers only the case "no coach agent is active".
- `cmd/spekk/builder_loop_exit_test.go`, `TestAgentLoopSignalsKeepOldBehavior/coach_SIGINT_during_session_exits_at_once`: the test requires an exit at once on SIGINT while the fake agent still runs.
- Compare `RunBuilderLoop` in the same file. It calls `stop.handle(sig, true)` for SIGINT during a build, forwards the signal, and waits for the agent before the commit step.

## Impact

An operator who stops a coach session with Ctrl+C gets an exit status of 0 and a shell prompt back. Meanwhile:

- the session's spec edits are not committed by the loop, so the next `spekk loop builder` or `spekk next` sees a dirty `specs/` tree, or it does not see the new specs;
- the coach agent can still run in the same terminal, now in the background, with uncommitted edits in progress.

This is the orphaned-agent outcome that `coach-loop-sigterm-during-session` fixed for SIGTERM. Here it comes from the key that the loop's banner tells the operator to press.

## Recommendation

The remedy commit adds a new assertion, `coach-loop-interrupt-during-session` (`not_started`). It says that Ctrl+C during a coach session goes to the agent and that the loop waits for the agent. It then runs the spec commit step for that session, starts no further session, and exits 0. A second signal exits at once with status 128 plus the signal number. The commit also changes the SIGINT clause of `coach-loop-sigterm-during-session` to point at the new assertion. The builder must then replace the `coach SIGINT during session exits at once` subtest.

If the exit at once is intended, close this PR, keep the branch, and add a short sentence to `coach-loop-sigterm-during-session`. The sentence should say that a Ctrl+C during a session does not commit that session's specs.