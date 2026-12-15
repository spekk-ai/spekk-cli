---
slug: all-flag-assertion-predates-builder-stop-rules
type: outdated_specs
severity: medium
status: open
created: 2026-12-14T12:00:00Z
announced: 2026-12-14T20:08:15Z
affected:
  - specs/builder-cli-flags/assertions/all-flag.md
  - specs/builder-cli-flags/assertions/second-interrupt-stops-builder-loop.md
  - specs/builder-cli-flags/assertions/builder-start-error-exits.md
  - internal/agent/builder.go
---

# The all-flag assertion still lists the old stop rules of continuous spekk builder

## Issue Description

`all-flag` (status `done`) defines the default loop of `spekk builder`. Its success criteria still say that the loop "only stops when all assertions are `done` or `failed`" and that "Ctrl+C during a build interrupts only that build, and the loop keeps running". Two newer `done` assertions in the same spec say otherwise, and the code follows them: a second Ctrl+C during a build stops the loop after that build (`second-interrupt-stops-builder-loop`, #397), and an agent that cannot start ends the builder with status 1 (`builder-start-error-exits`, #395). SIGTERM during a build also stops it (`builder-sigterm-during-build`). The "only stops when all assertions are done or failed" line also conflicts with the next line of `all-flag` itself, which says that the loop waits and polls for new work when all assertions complete.

#398 fixed the same Ctrl+C wording in `once-flag`, `loop-sigterm-during-build` and the spec body, but did not touch `all-flag`.

## Evidence

- `specs/builder-cli-flags/assertions/all-flag.md` lines 19-22: "Only stops when all assertions are `done` or `failed`"; "Ctrl+C during a build interrupts only that build, and the loop keeps running".
- `specs/builder-cli-flags/assertions/second-interrupt-stops-builder-loop.md`: "A second Ctrl+C before the interrupted agent exits stops the loop after that build."
- `specs/builder-cli-flags/assertions/builder-start-error-exits.md`: "continuous `spekk builder` prints `Build failed: ` and the start error, and exits with status 1."
- `internal/agent/builder.go` `RunBuilder`: `os.Exit(1)` on `launchErr`, and `if stop.stopsAfterBuild() { ... os.Exit(0) }` after the build.

## Impact

A builder that re-queues or re-reads `all-flag` gets success criteria that the current code fails: the code stops on a second Ctrl+C and on a start error. A builder could "fix" the loop back to the old behavior, or flip `all-flag` to `failed` with no real defect. A reader also gets three conflicting statements of when the default loop ends.

## Recommendation

Edit the `all-flag` criteria so that they name the current stop conditions and point to the assertions that own them, as #398 did for `once-flag`. The remedy commit on this branch does this. No code change is needed.