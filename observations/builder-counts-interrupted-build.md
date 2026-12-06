---
slug: builder-counts-interrupted-build
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-05T12:00:00Z
announced: 2026-12-05T20:02:39Z
affected:
  - internal/agent/builder.go
  - internal/agent/loop.go
  - specs/builder-cli-flags/assertions/exit-when-done-flag.md
  - cmd/spekk/builder_loop_exit_test.go
---

# No Spec Says Whether Continuous `spekk builder` Counts a Build That Ctrl+C Interrupted

## Issue Description

The two continuous builder commands now count an interrupted build in different ways, and only one of them has a spec for it.

`exit-when-done-flag` says that after a Ctrl+C interrupts a build in `spekk loop builder`, "The interrupted build does not count toward the completion count". #385 made `RunBuilderLoop` follow this rule whatever exit status the agent returns. The criterion names only `spekk loop builder`. For continuous `spekk builder`, the spec says only that "the count includes successful builds in this run, not failed builds". It does not say whether a build that Ctrl+C interrupted and that then exits 0 is a successful build.

Both of these implementations meet every current criterion for `spekk builder`:

1. **Count it (the current code).** `RunBuilder` counts a build by the agent's exit status alone. An agent that handles Ctrl+C and then exits 0 adds one to the count.
2. **Do not count it.** The command records that SIGINT reached the running agent and leaves that build out of the count, as `spekk loop builder` does now. It also leaves out a SIGTERM-interrupted build in the same way (`builder-sigterm-during-build`).

The difference shows in the output. An operator presses Ctrl+C to stop a build in `spekk builder --exit-when-done`, and the interactive `claude` session ends normally. With (1), the final line reports one more completed assertion than was built. With (2), the count matches `spekk loop builder` on the same queue.

## Evidence

- `internal/agent/loop.go`, `RunBuilderLoop`: `if stop.wasInterrupted() { ... "Builder agent was interrupted" } else if success { ... completed.Add(1) }`. #385 added the `interrupted` flag to `agentStop` and set it in `agentStop.handle`.
- `internal/agent/builder.go`, `RunBuilder` (about line 549): `} else if success { ... if !cfg.Once { completed.Add(1) } }`. This code uses the same `agentStop` but never calls `wasInterrupted()`.
- `specs/builder-cli-flags/assertions/exit-when-done-flag.md`: the interrupted-build criterion begins "After a Ctrl+C interrupts a build in `spekk loop builder`". The count criterion covers "Each continuous command".
- `cmd/spekk/builder_loop_exit_test.go`: `TestLoopBuilderDoesNotCountInterruptedChildThatExitsZero` covers only `spekk loop builder`. The `builder SIGINT during build continues` subtest of `TestAgentLoopSignalsKeepOldBehavior` uses a fake agent that exits 130, so the exit-0 case is not tested for `spekk builder`.
- The observation `loop-builder-counts-interrupted-build` (now resolved on main) named this gap in its recommendation: "the reviewer can decide whether it should cover both commands". The spec was not extended when that observation merged.

## Impact

The same operator action gives two different completion counts, depending on which of the two commands runs the queue. `spekk builder` reports an interrupted build as completed work. That contradicts the rule that its sibling command and its own SIGTERM path follow. No spec says which behavior is correct, so a builder agent has no target to build or test against.

## Recommendation

State that the rule applies to both continuous commands: a build that Ctrl+C interrupts does not count, whatever the agent's exit status. The remedy commit on this branch extends the criterion in `exit-when-done-flag` in this way and sets the assertion to `failed`, so that `RunBuilder` gets the same `wasInterrupted()` check and a test with a fake agent that exits 0. If the intended behavior for `spekk builder` is to count the build, the reviewer can keep the observation and drop the remedy commit, then state that behavior instead.