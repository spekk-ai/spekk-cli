---
id: all-flag
parent: builder-cli-flags
created: 2026-02-21T12:00:00Z
priority: 1
status: done
---

# --all Flag Is Removed (Looping Is Default)

## Description

Continuous looping is the default builder behavior. The `--all` flag is redundant and should be removed to avoid confusion.

## Success Criteria

- `spekk builder` loops through all assertions by default (no flag needed)
- Default behavior: gets next priority assertion, builds it, repeats
- Does not stop when a build fails — an agent that starts and then exits with a non-zero status is logged, and the loop moves to the next assertion. An agent that cannot start ends the builder with status 1 (`builder-start-error-exits`)
- When all assertions complete, waits and polls for new work; `--exit-when-done` exits instead (`exit-when-done-flag`)
- One Ctrl+C during a build interrupts only that build, and the loop keeps running; a second Ctrl+C during that build stops the loop after it; Ctrl+C when no build runs exits the loop (`exit-when-done-flag`, `second-interrupt-stops-builder-loop`). SIGTERM during a build stops the loop (`builder-sigterm-during-build`)
- The `--all` flag no longer exists in the CLI
- `--spec` scopes the loop to a single spec's assertions
