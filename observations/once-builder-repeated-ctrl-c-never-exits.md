---
slug: once-builder-repeated-ctrl-c-never-exits
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-17T12:00:00Z
announced: 2026-12-17T20:02:43Z
affected:
  - internal/agent/builder.go
  - internal/agent/loop.go
  - specs/builder-cli-flags/assertions/second-interrupt-stops-builder-loop.md
  - specs/builder-cli-flags/assertions/exit-when-done-flag.md
  - cmd/spekk/builder_loop_exit_test.go
---

# No spec says whether repeated Ctrl+C can ever end `spekk builder --once` during a build

## Issue Description

During a build, `spekk builder --once` forwards every SIGINT to the builder agent and keeps waiting. It never exits on Ctrl+C alone, however many times the operator presses it. When the agent ignores or survives SIGINT, the only way out from the terminal is a SIGTERM from somewhere else, followed by one more signal.

Every other wait has a way out. Continuous `spekk builder` and `spekk loop builder` stop after the build on a second Ctrl+C, and exit at once with status 128 plus the signal number on a further SIGINT or SIGTERM (`second-interrupt-stops-builder-loop`). `spekk loop coach` exits at once on a second signal (`coach-loop-interrupt-during-session`). Since #401, `--once` itself exits at once on a signal that follows a SIGTERM (`builder-sigterm-during-build`). Only the `--once` SIGINT path has no limit.

The specs allow both behaviours. `exit-when-done-flag` says only that "Ctrl+C reaches the child, and the parent waits for the child". `second-interrupt-stops-builder-loop` says that `spekk builder --once` "behave[s] as before". One build forwards every Ctrl+C forever. Another build exits at once on a third Ctrl+C, as the continuous builders do. Both satisfy the specs, and the operator sees a different result from each.

## Evidence

- `internal/agent/builder.go`, the signal goroutine in `RunBuilder`: on SIGINT, `stop.handle(sig, true)` returns true while an agent runs. `stop.stopsAfterBuild()` is false because `stop.stopOnSecondInterrupt = !cfg.Once`. The handler therefore prints `Interrupting current build...` and `continue`s. It reaches `exitOnNextSignal` only on the SIGTERM path or when `afterBuild` is set, and `afterBuild` is never set in `--once`.
- `internal/agent/loop.go`, `agentStop.handle`: `afterBuild` is set only when `s.interrupted && s.stopOnSecondInterrupt`.
- `cmd/spekk/builder_loop_exit_test.go`, `TestBuildersStopAfterBuildOnSecondInterrupt` with `builder --once`: this test sends two SIGINTs to an agent that exits after the second, and expects exit 1. No test sends a third signal to `--once`.
- `specs/builder-cli-flags/assertions/second-interrupt-stops-builder-loop.md`: "`spekk builder --once` ... behave[s] as before."
- `specs/builder-cli-flags/assertions/exit-when-done-flag.md`, line 22: "During an active build, Ctrl+C reaches the child, and the parent waits for the child."

## Impact

When an agent hangs or traps SIGINT, an operator running `spekk builder --once` in a terminal cannot get out of it with Ctrl+C. They must find the process ID and send it a signal from another shell. That is the hung terminal the escape rule of each other command exists to prevent. #401 already brought the SIGTERM path of `--once` into line with the loops, but its SIGINT path is still unbounded.

## Recommendation

State the intended result. The proposed remedy keeps the current two-interrupt behaviour, which `TestBuildersStopAfterBuildOnSecondInterrupt` pins: a second Ctrl+C is still forwarded and `--once` waits and exits 1. After that second Ctrl+C, a further SIGINT or SIGTERM exits at once with status 128 plus the signal number, as in the continuous builders. The assertion is set to `failed` so the builder picks it up. If forwarding every Ctrl+C is the intended result, state that in the spec instead.