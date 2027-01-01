---
id: builder-cli-flags
created: 2026-02-21T12:00:00Z
priority: 1
---

# Builder CLI Flags

## Overview

The `spekk builder` command loops continuously through assertions by default. Flags control scope and interaction mode.

This spec also covers `spekk loop builder`, which builds in the same loop and commits each build, and `spekk loop coach`, which runs coach sessions in a loop and commits their specs.

Ctrl+C does not have the same effect in each loop:

- In `spekk builder` and `spekk loop builder`, Ctrl+C during a build goes to the builder agent and interrupts only that build. After one Ctrl+C, the loop keeps running after the agent exits. Ctrl+C when no build runs exits the loop (`exit-when-done-flag`, `loop-interrupt-waits-for-git`).
- An operator can stop `spekk builder` or `spekk loop builder` from its terminal while work remains. A second Ctrl+C that arrives before the interrupted agent exits, or during the commit step of `spekk loop builder` for that build, stops the loop after that build. The loop waits for the agent, runs the commit step (in `spekk loop builder`), starts no other build, prints the completion count, and exits with status 0. A further SIGINT or SIGTERM during this wait exits at once with status 128 plus the signal number (`second-interrupt-stops-builder-loop`).
- The start-up hint of each continuous builder command, and `docs/cli-reference.md`, describe this behavior. They do not say that one Ctrl+C exits the loop.
- In `spekk loop coach`, Ctrl+C during a session waits for the coach agent, commits the specs of the session, and exits (`coach-loop-interrupt-during-session`).
- SIGTERM during a build or a session stops the agent, skips the commit step, and exits (`loop-sigterm-during-build`, `builder-sigterm-during-build`, `coach-loop-sigterm-during-session`).

A first positional argument that does not resolve as a builder skill is an error: the command starts no agent and exits with status 1 (`builder-unknown-skill-exits`). It does not fall back to the build loop.

An argument that the shared parser rejects (an unknown flag, `--flag=value`, a string flag with no value or given twice) is an error with status 1 too (`builder-argument-errors-exit`). So is a `--spec` or `--assertion` ID that does not exist, except on a skill run, which ignores both flags (`spec-flag`, `assertion-flag`).

`spekk loop coach` takes no argument. `--help`, `-h` or `help` prints its help, and any other argument is an error with status 1 that starts no agent (`loop-coach-argument-errors-exit`).

A skill run exits with status 0 when its agent exits with status 0, and with status 1 when its agent fails, as `--once` does (`builder-skill-run-exit-status`).

When the builder agent cannot start, `spekk builder` (with or without `--once`) and `spekk loop builder` print the start error and exit with status 1. This covers every start failure, not only a `claude` that is not on PATH. The command does not try the same assertion again, and `spekk loop builder` does not run its commit step.

## Flags

| Flag | Behavior |
|------|----------|
| (none) | Loop through all assertions continuously (default) |
| `--once` | Build one assertion then exit |
| `--exit-when-done` | Exit when no open assertion remains in a continuous builder loop |
| `--dry-run` | Preview what would be built, don't launch Claude |
| `--spec <id>` | Work only on assertions in this spec |
| `--assertion <id>` | Build this specific assertion one time, then exit |
| `--confirm` | Ask y/n before each build |
| `--interactive` / `-i` | Run Claude in interactive (non-headless) mode |

## Flag Combinations

- `--spec <id>` - Loop through all assertions in a spec
- `--spec <id> --once` - Build next assertion in a spec then exit
- `--spec <id> --exit-when-done` - Stop the continuous loop when the spec is complete
- `--confirm` - Loop through everything with confirmation prompts
- `--spec <id> --dry-run` - Preview assertions in a specific spec

## Examples

```bash
# Default: loop through all assertions
spekk builder

# Build just one and stop
spekk builder --once

# See what's next without building
spekk builder --dry-run

# Build just the login-button assertion
spekk builder --assertion login-button

# Loop through all assertions in the auth spec
spekk builder --spec auth

# Supervised autonomous mode
spekk builder --confirm
```

## Assertions

See `assertions/` for what must be true about each flag's behavior.
