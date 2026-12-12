---
slug: builder-agent-launch-failure-unspecified
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-11T12:00:00Z
announced: 2026-12-11T20:02:44Z
affected:
  - internal/agent/builder.go
  - internal/agent/loop.go
  - specs/builder-cli-flags/builder-cli-flags.md
  - specs/builder-cli-flags/assertions/once-flag.md
  - cmd/spekk/builder_loop_exit_test.go
---

# No spec says what a continuous builder does when the builder agent cannot start

## Issue Description

When the builder agent cannot start, the two continuous builder commands do different things. No spec says which result is intended.

- Continuous `spekk builder` prints `Build failed: error launching Claude Code: ...`, then `Continuing to next assertion...`. It waits 1 s, asks `spekk next` again, gets the same assertion, and tries to start the agent again. It does this forever.
- `spekk loop builder` prints `Builder agent failed: ...` and exits with status 1. It does not run the commit step.

Both commands already exit 1 when `claude` is not on PATH, because `launchClaude` exits the process itself in that case. The difference is for every other start failure: a `claude` that is not executable, an exec format error, a broken wrapper script, or a lack of resources.

`spekk builder --once` exits 1 on a start failure. #392 added `TestOnceBuilderLaunchErrorExits1` to pin that branch, but no spec criterion states it.

## Evidence

- `internal/agent/builder.go`, `RunBuilder`, around lines 540-546: when `launchErr != nil` and the build is not `--once`, the loop prints `Continuing to next assertion...` and continues. Line 572 waits 1 s before the next iteration, and nothing changes the assertion, so the next `spekk next` returns it again.
- `internal/agent/builder.go`, `launchClaude`, around lines 260-265: the not-found case calls `os.Exit(1)`. Every other start error is returned as `error launching Claude Code: %w`.
- `internal/agent/loop.go`, `RunBuilderLoop`, around lines 280-285: "If the start fails, the loop exits before endLaunch". It calls `os.Exit(1)`.
- `specs/builder-cli-flags/builder-cli-flags.md` and its assertions describe how signals, `complete`, and `none_eligible` affect each continuous command. None of them says what happens when the agent cannot start. `once-flag` says only "Exit code 0 on success after single build".
- `cmd/spekk/builder_loop_exit_test.go`, `TestOnceBuilderLaunchErrorExits1`, tests the `--once` case only. No test runs a start failure in either continuous command.

## Impact

Suppose an unattended `spekk builder` runs under a supervisor and the `claude` install breaks. The command never exits. It writes two error lines every second and does no work, so the supervisor sees a process that is still alive. The same failure under `spekk loop builder` ends the process with status 1, and the supervisor can see the failure and restart it. An operator who changes from one command to the other gets the opposite behavior. A builder cannot tell which behavior is correct, so a later change could make either command match the other.

## Recommendation

State the intended result in `builder-cli-flags`. The remedy commit on this branch proposes this: when the builder agent cannot start, `spekk builder` (with or without `--once`) and `spekk loop builder` print the start error and exit with status 1. They do not try the same assertion again, and `spekk loop builder` does not run its commit step. A start failure is almost never transient, and a retry loop hides it. If retrying is the intended behavior, change the remedy to say so, and say how long the command waits between tries. A coach or a human can split this into an assertion for the builder.