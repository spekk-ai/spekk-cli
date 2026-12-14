---
slug: loop-sigterm-assertion-says-ctrl-c-continues
type: outdated_specs
severity: low
status: open
created: 2026-12-13T12:00:00Z
affected:
  - specs/builder-cli-flags/assertions/loop-sigterm-during-build.md
  - specs/builder-cli-flags/builder-cli-flags.md
  - specs/builder-cli-flags/assertions/once-flag.md
  - specs/builder-cli-flags/assertions/second-interrupt-stops-builder-loop.md
  - specs/builder-cli-flags/assertions/builder-sigterm-during-build.md
  - internal/agent/loop.go
---

# Builder specs still say every Ctrl+C during a build lets the loop continue

## Issue Description

Since #397, a second Ctrl+C during a build stops `spekk builder` and `spekk loop builder` after that build (`second-interrupt-stops-builder-loop`). Only the first Ctrl+C lets the loop continue. #397 changed one sibling assertion to say this: in `builder-sigterm-during-build`, "Ctrl+C (SIGINT) during an active build behaves as before" became "One Ctrl+C (SIGINT) ...".

Three other texts in the same spec did not get that change. They still say that a Ctrl+C during a build lets the loop continue, and they give no count:

- `loop-sigterm-during-build` (status `done`), success criterion 4: "Ctrl+C (SIGINT) during an active build behaves as before: it goes to the agent, and the loop keeps running after the agent exits". This is the `spekk loop builder` version of the sentence that #397 changed for `spekk builder`.
- The first bullet in the overview of `builder-cli-flags.md`: "Ctrl+C during a build goes to the builder agent and interrupts only that build. The loop keeps running after the agent exits." The next bullet then says that a second Ctrl+C stops the loop.
- The description of `once-flag`: "Ctrl+C during a build interrupts only that build; Ctrl+C when no build runs exits the loop". It names neither the second Ctrl+C nor `second-interrupt-stops-builder-loop`.

The code follows `second-interrupt-stops-builder-loop`, so these texts are out of date and the code is right.

## Evidence

- `specs/builder-cli-flags/assertions/loop-sigterm-during-build.md` line 18.
- `specs/builder-cli-flags/assertions/builder-sigterm-during-build.md`, criterion 4, has the corrected wording ("One Ctrl+C (SIGINT) ..."). `git show b40e837` shows that change.
- `specs/builder-cli-flags/builder-cli-flags.md` line 17, then line 18 (the second-Ctrl+C bullet).
- `specs/builder-cli-flags/assertions/once-flag.md` line 13.
- `internal/agent/loop.go`, `agentStop.handle`: a second SIGINT to the same running agent sets `afterBuild` when `stopOnSecondInterrupt` is set. `RunBuilderLoop` sets it, and then exits through `exitAfterSteps` after the commit step.

## Impact

`loop-sigterm-during-build` is a `done` assertion, and its criteria are what a builder checks when it changes the signal code. Read on its own, criterion 4 says that a second Ctrl+C during a build lets `spekk loop builder` continue. A builder that follows it could undo #397 for `spekk loop builder`. The two SIGTERM assertions of one spec now also state the same rule in two different ways. The overview and `once-flag` say the same thing less directly.

## Recommendation

Make the wording match the wording that #397 used in `builder-sigterm-during-build`. In `loop-sigterm-during-build` criterion 4, and in the first overview bullet, say "one Ctrl+C". Point `once-flag` at `second-interrupt-stops-builder-loop`. These are wording changes only. No assertion changes status, and the code does not need to change.
