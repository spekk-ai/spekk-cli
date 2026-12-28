---
slug: builder-skill-run-exit-status-unspecified
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-22T12:00:00Z
announced: 2026-12-22T20:02:45Z
affected:
  - specs/builder-cli-flags/builder-cli-flags.md
  - specs/builder-cli-flags/assertions/builder-skill-run-signals.md
  - specs/builder-cli-flags/assertions/once-flag.md
  - internal/agent/builder.go
  - cmd/spekk/builder_loop_exit_test.go
  - docs/cli-reference.md
---

# No spec says what `spekk builder <skill>` exits with when its agent fails

## Issue Description

No spec states the exit status of a skill run (`spekk builder <skill>`) when no signal interrupts it and the builder agent exits with a non-zero status. Today the command prints `Claude Code exited with code 1` and exits with status 0. A script, a CI job or a scheduled run cannot tell a failed skill session from a successful one.

The specs allow both answers. `builder-skill-run-signals` says only that "a skill run that no signal interrupts behaves as before". `once-flag` states "Exit code 0 on success after single build", and `docs/cli-reference.md` says that in `--once` mode the exit code is 1 when the build did not succeed. A skill run "composes with `--once`" (`builder-supports-skills`), so for `spekk builder my-skill --once` with a failing agent, the documented `--once` rule asks for 1 and the code gives 0.

The last week of changes added several skill-run rules (#405, #407, #409): signal handling, `--dry-run`, and an unknown skill name, each with a stated exit status. The uninterrupted failure case is the one outcome that still has none.

## Evidence

- `internal/agent/builder.go`, `RunBuilder` skill branch (about lines 430–448): `launchClaude` returns `(false, nil)` when the agent exits non-zero (line 284–285). The skill branch then prints nothing more and `return`s, so the process exits 0. The `--once` path of the same function prints `Build did not succeed.` (line 614) and exits 1.
- `cmd/spekk/builder_loop_exit_test.go:196`: `{"skill run agent fails", "#!/bin/sh\nexit 1\n", "Claude Code exited with code 1", skill, 0}` pins exit 0 for a failed skill run; the `--once` case at line 194 pins 1.
- `docs/cli-reference.md:514`: "In `--once` mode the exit code is 0 when the build succeeded and 1 when it did not." and, in the same paragraph, "A skill run that no signal interrupts exits with status 0."
- `specs/builder-cli-flags/assertions/builder-skill-run-signals.md`: "A skill run that no signal interrupts behaves as before."

## Impact

Exit 0 on a failed agent session hides failures from anything that runs a builder skill unattended. The two documented sentences contradict each other for `spekk builder <skill> --once`, and an implementer can satisfy the specs with either status.

## Recommendation

State the intended result in a spec. The remedy commit proposes a new assertion, `builder-skill-run-exit-status`: an uninterrupted skill run exits 0 when the agent exits 0 and 1 when it does not, as `--once` does, and does not print `Builder agent completed skill work` on failure. If exit 0 is the intended behavior instead, edit the assertion to say so and fix the `--once` sentence in `docs/cli-reference.md`.