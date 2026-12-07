---
slug: builder-flags-spec-says-ctrl-c-exits
type: outdated_specs
severity: medium
status: open
created: 2026-12-07T12:00:00Z
announced: 2026-12-07T20:04:45Z
affected:
  - specs/builder-cli-flags/builder-cli-flags.md
  - specs/builder-cli-flags/assertions/exit-when-done-flag.md
  - specs/builder-cli-flags/assertions/coach-loop-interrupt-during-session.md
  - internal/agent/builder.go
  - internal/agent/loop.go
---

# The builder-cli-flags spec says Ctrl+C exits the builder, and does not name the loop commands

## Issue Description

The overview of `specs/builder-cli-flags/builder-cli-flags.md` says that `spekk builder` "loops continuously through assertions by default (Ctrl+C to exit)". The flag table describes the default as "Loop through all assertions continuously". Neither the overview nor the table mentions `spekk loop builder` or `spekk loop coach`.

The assertions under this spec now say something else, and most of them govern the loop commands:

- `exit-when-done-flag` says that during an active build Ctrl+C reaches the child, and that "a continuous builder loop keeps running after the child exits". Ctrl+C exits only when no build runs.
- `exit-when-done-flag`, `loop-interrupt-waits-for-git`, `loop-sigterm-during-build`, `coach-loop-interrupt-during-session`, `coach-loop-interrupt-waits-for-git` and `coach-loop-sigterm-during-session` define how `spekk loop builder` and `spekk loop coach` behave on signals. The parent spec does not say that these commands are in its scope.
- `coach-loop-interrupt-during-session` says that Ctrl+C during a coach session stops `spekk loop coach` after its commit step. So Ctrl+C has different effects on the builder loop and the coach loop, and the parent spec states neither.

## Evidence

- `specs/builder-cli-flags/builder-cli-flags.md` line 11: "The `spekk builder` command loops continuously through assertions by default (Ctrl+C to exit)."
- `specs/builder-cli-flags/assertions/exit-when-done-flag.md`, criterion 5: "During an active build, Ctrl+C reaches the child ... A continuous builder loop keeps running after the child exits."
- `internal/agent/builder.go` (signal goroutine, around lines 389-396): when an agent runs, SIGINT goes to the agent and the loop continues. It exits with status 0 only when no agent runs.
- `internal/agent/loop.go` `RunBuilderLoop` (around lines 188-192): SIGINT during a build prints "Interrupting current build..." and the loop continues. `RunCoachLoop` (around lines 391-423): SIGINT during a session commits the specs, then exits.
- Both commands still print "Press Ctrl+C to exit gracefully." on start (`builder.go` line 408, `loop.go` lines 168 and 327).

## Impact

A reader of the spec expects one Ctrl+C to end `spekk builder`. If a build runs, the Ctrl+C only interrupts that build, and the loop then starts the next one. An operator, or an agent that writes a new assertion from the overview, can take the current behavior for a bug, or write an assertion that conflicts with `exit-when-done-flag`. The loop commands are specified only in assertions, so a reader of the spec overview does not find them.

## Recommendation

Update the overview of `builder-cli-flags.md`:
- Say what Ctrl+C does during a build and when no build runs.
- Name `spekk loop builder` and `spekk loop coach` as commands in the scope of the spec.
- Point to the assertions that define their signal behavior.

The remedy commit on this branch makes that edit. The code and the assertions agree with each other, so no assertion status changes.