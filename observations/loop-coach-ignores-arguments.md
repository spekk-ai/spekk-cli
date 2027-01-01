---
slug: loop-coach-ignores-arguments
type: underspecified_spec
severity: medium
status: open
created: 2027-01-01T12:00:00Z
announced: 2027-01-01T20:02:52Z
affected:
  - cmd/spekk/main.go
  - specs/builder-cli-flags/builder-cli-flags.md
  - docs/cli-reference.md
---

# `spekk loop coach` ignores its arguments, so `spekk loop coach --help` starts the coach loop

## Issue Description

`spekk loop coach` drops every argument after `coach` and starts the coach loop. The loop runs the coach agent with `--dangerously-skip-permissions`, commits every change under `specs/`, and starts a new session. So `spekk loop coach --help`, `spekk loop coach --exit-when-done` (a flag that `spekk loop builder` takes), or `spekk loop coach --once` all start an unbounded loop that commits specs, and the person asked for something else.

`builder-cli-flags` covers `spekk loop coach`, but no spec says what the command does with an argument. Both behaviors satisfy the specs: dropping every argument (the code now) and rejecting them with status 1. The sibling commands now reject them: `spekk loop builder` rejects every option except `--exit-when-done`, `spekk builder` rejects argument errors (`builder-argument-errors-exit`), `spekk observer` rejects them (`observer-argument-errors-exit`), and `spekk coach` rejects an unknown flag (`coach-argument-errors-exit`). The #421 PR description names `spekk loop coach` as not changed, and no observer branch covers it.

## Evidence

- `cmd/spekk/main.go` (`runLoop`, about line 1016): `case "coach": runCoachLoop(findInstallDir())`. `args[1:]` is never read. The `builder` case right above it passes `args[1:]` to `runBuilderLoop`, and that function rejects any option that is not `--exit-when-done` (about lines 1038–1047).
- `cmd/spekk/main.go` (`runCoachLoop`, about line 1051) takes only `installDir`.
- `specs/builder-cli-flags/builder-cli-flags.md` says that the spec covers `spekk loop coach` and states its signals, but says nothing about its arguments.
- `docs/cli-reference.md` (about lines 707–710) documents `spekk loop coach` with no arguments, and says nothing about an argument that is given.
- Commit 8ce09f5 (#421), "Not changed": "`spekk loop coach` and `spekk observer uninstall-cron` still ignore their arguments."

## Impact

`--help` is the first thing a person tries on an unfamiliar command. Here it starts an agent that skips permission prompts and commits to the repository in a loop. A person who expects `spekk loop coach` to take the same `--exit-when-done` as `spekk loop builder` gets a loop that does not exit. This is the same failure that #417 and #421 fixed for `spekk builder`, `spekk observer` and `spekk coach`: a command that runs in another way than the person asked.

## Recommendation

State the intended result in `builder-cli-flags`. The remedy commit adds the assertion `loop-coach-argument-errors-exit` (`not_started`): `spekk loop coach --help`, `-h` and `help` print help and start no agent, any other argument prints an error that names it and exits with status 1, and `spekk loop coach` with no argument behaves as before. Then the builder can implement it. Whether `spekk observer uninstall-cron` should also reject arguments is a separate decision.