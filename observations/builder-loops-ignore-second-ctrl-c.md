---
slug: builder-loops-ignore-second-ctrl-c
type: code_spec_misalignment
severity: medium
status: resolved
created: 2026-12-12T12:00:00Z
announced: 2026-12-12T20:02:40Z
affected:
  - internal/agent/builder.go
  - internal/agent/loop.go
  - specs/builder-cli-flags/builder-cli-flags.md
  - specs/builder-cli-flags/assertions/exit-when-done-flag.md
  - docs/cli-reference.md
---

# Continuous builders ignore a second Ctrl+C and still say one Ctrl+C exits

## Issue Description

Since #391, the overview of `builder-cli-flags` says that an operator can stop `spekk builder` or `spekk loop builder` from its terminal while work remains. A second Ctrl+C that arrives before the interrupted agent exits stops the loop after that build. The same spec says that the start-up hint of each continuous builder command and `docs/cli-reference.md` describe this, and do not say that one Ctrl+C exits the loop.

Neither command does this. A second Ctrl+C during a build interrupts the agent again, and the loop then keeps running. Both commands still print `Press Ctrl+C to exit gracefully.` at start-up. No assertion states the new behavior, so `spekk next` never queues it for the builder.

## Evidence

- `specs/builder-cli-flags/builder-cli-flags.md`, the second and third bullets under "Ctrl+C does not have the same effect in each loop", added by #391.
- `internal/agent/loop.go`, `agentStop.handle`: with `interrupt` true and an agent running, `stopping` is not set. Each SIGINT during a build only interrupts that build, however many arrive.
- `internal/agent/builder.go`, the signal goroutine of `RunBuilder`: SIGINT with a running agent prints `Interrupting current build...` and does nothing else. The loop then starts the next build. The continuous mode banner prints `Press Ctrl+C to exit gracefully.`
- `internal/agent/loop.go`, `RunBuilderLoop`: SIGINT with a running agent prints `Interrupting current build...` and `continue`s. The banner prints `Press Ctrl+C to exit gracefully.`
- `docs/cli-reference.md`, the `spekk builder` flag table ("Build assertions in a loop until you press Ctrl+C") and the `spekk loop` paragraph ("Press Ctrl+C to stop either loop") do not describe the second Ctrl+C.
- `specs/builder-cli-flags/assertions/exit-when-done-flag.md` (`done`) is the assertion that governs Ctrl+C during a build in both continuous commands, and the overview cites it for this behavior. Its criteria do not include the second Ctrl+C.

## Impact

While the queue has work, an operator at the terminal still has no clean way to stop a continuous builder. This is the gap #391 found. The hint tells them that Ctrl+C exits, but it does not. The spec on main now describes behavior that the code does not have, and nothing queues the work.

## Recommendation

Reopen `exit-when-done-flag` (flip it to `failed`) so that the builder implements the second-Ctrl+C rule in `RunBuilder` and `RunBuilderLoop`, changes both start-up hints, and updates `docs/cli-reference.md`. The remedy commit on this branch makes that flip. A coach or a human may first want to add the overview's second-Ctrl+C and hint rules as success criteria of `exit-when-done-flag`, or of a new assertion, so that the builder has a testable target.