---
slug: once-builder-reports-interrupted-build-as-success
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-09T12:00:00Z
announced: 2026-12-09T20:06:18Z
affected:
  - internal/agent/builder.go
  - specs/builder-cli-flags/assertions/exit-when-done-flag.md
  - specs/builder-cli-flags/assertions/once-flag.md
  - cmd/spekk/builder_loop_exit_test.go
---

# No spec says what `spekk builder --once` reports when Ctrl+C interrupts its build and the agent exits 0

## Issue Description

#386 stated that in both continuous commands a build that Ctrl+C interrupted does not count, "whatever the exit status of the agent". The rule names only the continuous commands. For `spekk builder --once`, `exit-when-done-flag` says only that "An interrupted `--once` build that fails exits with status 1". It does not cover an interrupted `--once` build whose agent handles Ctrl+C and then exits 0.

Both of these implementations meet every current criterion:

1. **Report success (the current code).** `RunBuilder` skips the interrupted check when `cfg.Once` is set. It prints `Builder agent completed work` and exits 0.
2. **Report the interruption.** The command prints `Builder agent was interrupted`, as the continuous commands do, and exits 1, as an interrupted `--once` build that fails already does.

The difference is visible to the operator and to scripts. An operator presses Ctrl+C to stop a `spekk builder --once` build, and the interactive `claude` session ends normally. With (1), the command says the work is complete and a script such as `spekk builder --once && git push` carries on as if it were. With (2), the outcome matches the outcome of the same Ctrl+C in a continuous loop, and `--once` exits 1 for every interrupted build.

## Evidence

- `internal/agent/builder.go`, `RunBuilder`, around line 549: `} else if success && !cfg.Once && stop.wasInterrupted() {`. The `!cfg.Once` excludes `--once` from the interrupted check. The next branch, `} else if success {`, prints `Builder agent completed work`. Around line 562, `if cfg.Once { if success { os.Exit(0) } ... }` then exits 0.
- `specs/builder-cli-flags/assertions/exit-when-done-flag.md`: "An interrupted `--once` build that fails exits with status 1." The exit-0 rule that follows says "In both continuous commands, `spekk builder` and `spekk loop builder`".
- `specs/builder-cli-flags/assertions/once-flag.md`: "Exit code 0 on success after single build". It does not say whether an interrupted build is a success.
- `cmd/spekk/builder_loop_exit_test.go`: the `once waits for interrupted child` subtest uses a fake agent that exits 130. `TestBuildersDoNotCountInterruptedChildThatExitsZero` covers only the continuous commands. No test covers the `--once` exit-0 case.

## Impact

`--once` is the mode that scripts and one-off runs use, and its exit status is how they find out the result. It reports an operator-interrupted build as completed work with status 0. The continuous commands report the same event as an interruption. The spec gives a builder agent no target for this case, so the difference stays in place whichever way it is read.

## Recommendation

State the intended result for `--once`. The remedy commit on this branch extends the interrupted-build criterion in `exit-when-done-flag`: an interrupted `--once` build prints `Builder agent was interrupted` and exits with status 1, whatever the agent's exit status. It also sets the assertion to `failed`, so that `RunBuilder` drops the `!cfg.Once` from its check and gets a test with a fake agent that exits 0. If the intended result is to keep reporting success, the reviewer can keep the observation, drop the remedy commit, and state that result in the spec instead.

Resolved by #392: an interrupted `spekk builder --once` build now prints `Builder agent was interrupted` and exits 1, whatever the exit status of the agent.
