---
slug: coach-ignores-unknown-flags
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-29T12:00:00Z
announced: 2026-12-29T20:02:49Z
affected:
  - cmd/spekk/main.go
  - specs/layered-skill-discovery/assertions/coach-unknown-skill-exits.md
  - specs/builder-cli-flags/assertions/builder-argument-errors-exit.md
  - docs/cli-reference.md
---

# `spekk coach` drops a flag it does not know and starts a session anyway

## Issue Description

No spec says what `spekk coach` does with a flag. `spekk coach` takes no flags
except `--help` and `-h`, but any other argument that starts with `-` is
dropped, and the default coach session starts with permission prompts
skipped. #417 gave `spekk coach` a rule for a mistyped skill name
(`coach-unknown-skill-exits`), and that rule exempts every argument that
starts with `-`, so a mistyped flag, or a skill name typed as a flag, falls
back to exactly the default session that rule exists to prevent. The builder
refuses argument errors (`builder-argument-errors-exit`); the coach has no
such rule. The #417 PR body notes this: "`spekk observer` and `spekk coach`
still ignore an unknown flag". The observer half is already filed as
`observer-ignores-unknown-flags`; this is the coach half, which that branch's
remedy does not cover.

Two implementations satisfy the current specs, and a person sees a different
result from each: drop the argument and start the default session (today), or
refuse and exit 1 (the builder's rule).

## Evidence

- `cmd/spekk/main.go:930-975` (`launchCoachAgent`): only `args[0]` is
  examined. When it is not a coach skill and starts with `-`, the
  `!strings.HasPrefix(args[0], "-")` branch is skipped and the command goes on
  to `agent.Launch` with the default activation message. Arguments after
  `args[0]` are never checked.
- Run with a fake `claude` on `PATH` (built from `origin/main` 15f8040):
  `spekk coach --hedless`, `spekk coach --meeting`, `spekk coach -x` and
  `spekk coach --help=1` each start the agent with
  `--dangerously-skip-permissions` and the default Coach Agent message.
- `specs/layered-skill-discovery/assertions/coach-unknown-skill-exits.md`
  scopes its error to a first argument that "does not start with `-`", and no
  other coach assertion covers an argument that does.
- `docs/cli-reference.md` (section `spekk coach`) describes the skill-name
  error and says nothing about flags.

## Impact

A person who types `spekk coach --meeting notes.txt` meaning the `meeting`
skill gets an unattended-permission coach session with no transcript and no
skill active, and no message telling them the argument was ignored. The same
holds for a script that passes a flag the coach does not have. This is the
fallback-to-a-wider-run class #417 closed for the builder and for skill names.

## Recommendation

Add an assertion that `spekk coach` with an argument that starts with `-` and
is not `--help` or `-h` prints an error naming it, starts no agent, and exits
1, with the help, a bare `spekk coach`, and skill runs (including the
`meeting` transcript argument) unchanged. The remedy commit proposes that
assertion under `specs/layered-skill-discovery/`. Whether extra positional
arguments after a skill name that takes none should also be an error is left
open for the reviewer.