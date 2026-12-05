---
slug: loop-builder-counts-interrupted-build
type: code_spec_misalignment
severity: medium
status: resolved
created: 2026-12-04T12:00:00Z
announced: 2026-12-04T20:03:42Z
affected:
  - internal/agent/loop.go
  - specs/builder-cli-flags/assertions/exit-when-done-flag.md
  - cmd/spekk/builder_loop_exit_test.go
---

# `spekk loop builder` Counts a Ctrl+C-Interrupted Build When the Agent Exits 0

## Issue Description

The criterion that #384 added to `exit-when-done-flag` says: "After a Ctrl+C interrupts a build in `spekk loop builder` ... The interrupted build does not count toward the completion count." The loop does not track whether a build was interrupted. It counts a build only by the agent's exit status, so an agent that handles Ctrl+C and then exits 0 is counted as a completed build. The assertion is `done` only because the test's fake agent exits 130 after the interrupt.

## Evidence

- `internal/agent/loop.go`, `RunBuilderLoop` signal goroutine: on SIGINT with an agent running, `stop.handle(sig, true)` forwards the signal, logs "Interrupting current build...", and `continue`s. Nothing records that this build was interrupted (`agentStop.handle` sets `stopping` only when `!interrupt || !running`).
- `internal/agent/loop.go` (about line 285): `if success { ... completed.Add(1) }`, where `success` comes from `launchClaude`, which returns true when the child exits with status 0 (`internal/agent/builder.go`, `launchClaude`).
- `cmd/spekk/builder_loop_exit_test.go`, `TestLoopBuilderWaitsForInterruptedChild`: the fake agent's trap is `trap '...; exit 130' INT`, so the interrupted build fails and is not counted. No test covers an agent that exits 0 after the interrupt.
- `specs/builder-cli-flags/assertions/exit-when-done-flag.md` is `status: done`.

The case is a likely one. The builder agent runs as an interactive `claude` session (prompt passed as a positional argument). In that kind of session Ctrl+C usually stops the current turn rather than ending the process, and the operator then exits the session normally, with status 0.

## Impact

The completion-count line ("Builder loop complete. N assertions completed.") overstates the work after any interrupted build whose agent exits cleanly, which contradicts the criterion added to the spec today. An operator who reads the count after a `--exit-when-done` run to judge how far the queue got is misled.

## Recommendation

Re-queue `exit-when-done-flag` (status `done` → `failed`, the remedy commit on this branch). The builder should record when SIGINT reaches a running agent, leave that build out of the count whatever the agent's exit status is, and add a test whose fake agent exits 0 after the interrupt. Continuous `spekk builder` (`internal/agent/builder.go`) counts builds the same way. The new criterion names only `spekk loop builder`, so the reviewer can decide whether it should cover both commands.