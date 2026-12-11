---
slug: builder-assertions-say-ctrl-c-exits
type: outdated_specs
severity: medium
status: resolved
created: 2026-12-08T12:00:00Z
announced: 2026-12-08T20:02:46Z
affected:
  - specs/builder-cli-flags/assertions/all-flag.md
  - specs/builder-cli-flags/assertions/once-flag.md
  - specs/builder-cli-flags/assertions/exit-when-done-flag.md
  - specs/builder-cli-flags/builder-cli-flags.md
  - internal/agent/builder.go
---

# Two builder assertions still say Ctrl+C exits continuous `spekk builder`

## Issue Description

The `builder-flags-spec-says-ctrl-c-exits` remedy (#388) removed "(Ctrl+C to exit)" from the overview of `builder-cli-flags.md` and stated that Ctrl+C during a build interrupts only that build. Two `done` assertions under the same spec still state the old rule:

- `all-flag` lists "Ctrl+C exits gracefully" as a success criterion of the default continuous loop.
- `once-flag` says the default behavior is to loop "until complete (Ctrl+C to exit)".

`exit-when-done-flag` (criterion 5) says the opposite for an active build: Ctrl+C reaches the child and "a continuous builder loop keeps running after the child exits". The code follows `exit-when-done-flag`. So the assertions of one spec contradict each other.

## Evidence

- `specs/builder-cli-flags/assertions/all-flag.md`, success criteria: "Ctrl+C exits gracefully".
- `specs/builder-cli-flags/assertions/once-flag.md`, description: "loop continuously through all assertions until complete (Ctrl+C to exit)".
- `specs/builder-cli-flags/assertions/exit-when-done-flag.md`, criterion 5: "During an active build, Ctrl+C reaches the child ... A continuous builder loop keeps running after the child exits."
- `specs/builder-cli-flags/builder-cli-flags.md` overview (after #388): "Ctrl+C during a build goes to the builder agent and interrupts only that build. The loop keeps running after the agent exits. Ctrl+C when no build runs exits the loop."
- `internal/agent/builder.go` signal goroutine (around lines 389-397): when an agent runs, SIGINT prints "Interrupting current build..." and the loop continues; it exits with status 0 only when no agent runs.

## Impact

A builder that re-runs `all-flag` (for example, after a status flip) reads "Ctrl+C exits gracefully" as a requirement and can change the signal handling so that one Ctrl+C ends the loop during a build. That would break `exit-when-done-flag` and the overview. A reader who checks either assertion gets the wrong answer about what Ctrl+C does.

## Recommendation

Reword both criteria to match the overview: Ctrl+C during a build interrupts that build and the loop continues; Ctrl+C when no build runs exits the loop. Point to `exit-when-done-flag` rather than restating it. The remedy commit on this branch makes that edit. The code already matches, so no assertion status changes.

Resolved: the remedy in #389 already reworded `all-flag` and `once-flag` on main; #392 sets this status, and the code matches (`exit-when-done-flag`).
