---
slug: no-way-to-stop-builder-loop-mid-queue
type: missing_capability
severity: medium
status: open
created: 2026-12-10T12:00:00Z
announced: 2026-12-10T20:04:37Z
affected:
  - specs/builder-cli-flags/builder-cli-flags.md
  - specs/builder-cli-flags/assertions/exit-when-done-flag.md
  - internal/agent/loop.go
  - internal/agent/builder.go
  - docs/cli-reference.md
---

# No spec lets an operator stop a continuous builder from its terminal while work remains

## Issue Description

`spekk builder` and `spekk loop builder` both start with the line "Press Ctrl+C to exit gracefully." The specs say that Ctrl+C during a build only interrupts that build, and that the loop then keeps running. Ctrl+C exits the loop only when no build runs. When the queue has work, a build runs almost all of the time. The gap between two builds is the commit step, a pause of 0.5 s or 1 s, and one `spekk next` call.

A second Ctrl+C does not help. Each SIGINT that arrives while an agent runs interrupts that agent again, and the loop keeps going. No spec gives a terminal operator a way to say "stop after this build". The only clean exit while work remains is SIGTERM from another shell, which skips the commit step. Ctrl+C at the exact moment between two builds also works.

## Evidence

- `specs/builder-cli-flags/builder-cli-flags.md`, overview: "Ctrl+C during a build goes to the builder agent and interrupts only that build. The loop keeps running after the agent exits. Ctrl+C when no build runs exits the loop."
- `specs/builder-cli-flags/assertions/exit-when-done-flag.md`, criterion 5: "A continuous builder loop keeps running after the child exits." No criterion says what a second Ctrl+C during the same build does.
- `internal/agent/loop.go`, `RunBuilderLoop` signal goroutine (around lines 186-203): on SIGINT with an agent running, it prints "Interrupting current build..." and does `continue`. It never reaches `exitOnNextSignal`, so every later SIGINT during a build only interrupts again. Line 168 prints "Press Ctrl+C to exit gracefully."
- `internal/agent/builder.go`, signal goroutine (around lines 389-397): the same behavior for continuous `spekk builder`. Line 408 prints "Press Ctrl+C to exit gracefully."
- `docs/cli-reference.md` line 498: "Build assertions in a loop until you press Ctrl+C". Line 703: "Press Ctrl+C to stop either loop."

## Impact

An operator with a full queue follows the hint on the screen, presses Ctrl+C, and sees the next build start. Pressing it again interrupts that build too. Each press can leave a half-done build that the loop then commits. The operator then has to find the PID and send SIGTERM, which skips the commit, or kill the terminal. This is the most common way to stop the command, and the spec gives no stop that keeps the work.

## Recommendation

State the capability in `builder-cli-flags`: a second Ctrl+C before the interrupted agent exits, or during the commit step of `spekk loop builder`, stops the loop after that build. The loop waits for the agent, runs the commit step (in `spekk loop builder`), starts no other build, prints the completion count, and exits with status 0. Also state that the start-up hint and the docs describe what Ctrl+C actually does. The remedy commit on this branch makes that spec edit. A coach or a human can split it into an assertion for the builder.