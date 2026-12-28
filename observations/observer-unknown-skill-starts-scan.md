---
slug: observer-unknown-skill-starts-scan
type: missing_capability
severity: medium
status: resolved
created: 2026-12-24T12:00:00Z
announced: 2026-12-24T20:02:44Z
affected:
  - internal/agent/observer.go
  - specs/observer-skill-discovery/assertions/run-observer-detects-skill.md
  - specs/observer-skill-discovery/observer-skill-discovery.md
  - docs/cli-reference.md
---

# A mistyped observer skill name starts a full scan

## Issue Description

`spekk observer <name>` with a name that matches no observer skill gives no error. It drops the name and runs a default scan instead. A scan launches the agent, which can create an `observer/<slug>` branch, push it, and open a PR. A user who mistypes a skill name, for example `spekk observer consolidat` or `spekk observer prnue`, expects one skill session and gets a scan that may publish a finding.

The builder had the same gap. It was filed as `builder-unknown-skill-starts-build-loop` (#408) and fixed in #409: `spekk builder <name>` with an unknown name now prints an error, lists the builder skills, starts no agent, and exits 1 (`builder-unknown-skill-exits`). No spec asks the observer for the same behavior. The only observer spec that covers this case, `run-observer-detects-skill`, asks for the fallback.

## Evidence

- `internal/agent/observer.go` (`RunObserver`, about lines 154–206): `ExtractSkillArgFromFlagSet(args, ObserverFlags)` takes the first positional argument. When `sr.ResolveSkill("observer", skillName)` returns nil, the code leaves the `if` block and goes on to `ParseObserverFlags`, prints `Launching Observer Agent with Claude Code...`, and launches a scan. No branch reports the unresolved name.
- `specs/observer-skill-discovery/assertions/run-observer-detects-skill.md` (status `done`), success criterion: "If no skill is provided or the first arg starts with `-` (flag) or doesn't match any skill, observer falls back to its existing flag-parsing behavior".
- `specs/observer-skill-discovery/observer-skill-discovery.md`, Invocation: "if the first positional arg resolves to an observer skill, the skill content is inlined ... Otherwise the observer runs a scan".
- `internal/agent/observer_test.go`, `TestObserverSkillResolution_NotFound`, case `"unknown skill name"` with `does-not-exist`: the test treats the fallback as intended.
- `docs/cli-reference.md` line 606: "The observer resolves skills the same way the coach and the builder do". Since #409 that is no longer true for a name that does not resolve. Line 514 states that an unknown builder skill name is an error. No such statement exists for the observer.
- For comparison: `specs/builder-cli-flags/assertions/builder-unknown-skill-exits.md` (status `done`) and the `skillName != "" && !isSkillRun` check in `internal/agent/builder.go` `RunBuilder`.

## Impact

A typo sends an unattended agent to do work that the user did not ask for. It runs a scan, and a scan can push a branch and open a PR in the user's repository. For a user this is a surprise. For a schedule it is worse: if a cron entry or a wrapper script calls `spekk observer <skill>` and that skill does not resolve (renamed, removed from a layer, or typed wrong), every run becomes a scan, and nothing reports it. The two agents now give different answers to the same mistake, while the docs say they behave the same.

## Recommendation

Add assertion `observer-unknown-skill-exits` (not_started): when the first positional argument of `spekk observer` does not resolve as an observer skill, print an error that names it, list the observer skills or point to `spekk observer --help`, start no agent, and exit 1. Change the fallback criterion of `run-observer-detects-skill` to point to it. The remedy commit on this branch does this. Subcommands that are not skills (`digest`, `scan-check`, `announce`, `install-cron`, `uninstall-cron`) and `spekk observer` with no positional argument keep their behavior.

`spekk coach <name>` also ignores a name that does not resolve and opens a plain coach session. That session is interactive, so a person sees it at once. This finding does not cover it.