---
slug: observer-subcommands-ignore-argument-errors
type: missing_capability
severity: medium
status: open
created: 2027-01-02T20:00:00Z
announced: 2027-01-02T20:05:50Z
affected:
  - cmd/spekk/observer.go
  - specs/observer-agent/assertions/observer-argument-errors-exit.md
  - specs/observer-announce/observer-announce.md
  - specs/observation-lifecycle/assertions/digest-rendered-view.md
---

# `spekk observer announce` and `digest` ignore argument errors, and no spec asks them to refuse

## Issue Description

#417 and #421 made argument errors stop `spekk builder`, `spekk coach` and `spekk observer`. An unknown flag, `--flag=value`, a string flag with no value and a repeated string flag now exit with status 1 and start nothing. But `observer-argument-errors-exit` limits the rule to "a scan and a skill run". The Go subcommands `spekk observer announce` and `spekk observer digest` parse their arguments with the same shared parser and never read `ParseResult.Err`. They drop every argument they do not know and run as if it was not there. `scan-check` does check `Err`, so the three subcommands do not agree.

No spec gives a person the capability that the other commands now have: an argument mistake to `announce` or `digest` stops the command instead of running it. `observer-announce` and `digest-rendered-view` say nothing about arguments.

## Evidence

- `cmd/spekk/observer.go:58-71` (`runObserverAnnounce`): `cli.ParseFlags` knows only `--help`/`-h`. `flags.Err` is never read, and `observer.Announce` runs.
- `cmd/spekk/observer.go:103-125` (`execObserverDigest`): `cli.ParseFlags` knows `--json` and `--help`. `flags.Err` is never read.
- `cmd/spekk/observer.go:244-247` (`execObserverScanCheck`): checks `flags.Err`, prints `Error: ...`, and exits 1.
- Measured with a binary built from `origin/main` at d064b61:
  - `spekk observer digest --bogus` and `spekk observer digest extra` print the digest table and exit 0.
  - `spekk observer announce --dry-runn` runs the announce (here it printed `nothing to announce`) and exits 0.
  - `spekk observer scan-check --bogus x` and `spekk observer install-cron --bogus` print `Error: unknown argument "--bogus"` and exit 1.
- `specs/observer-agent/assertions/observer-argument-errors-exit.md`: "This holds for a scan and for a skill run". The Go subcommands are not named.

## Impact

`announce` has no preview flag. A person who types `spekk observer announce --dry-run`, or `--help` with a typo, expecting a harmless run, gets the real one: a chat conversation opens, and the `announced:` flip is committed and pushed to each observer branch. It cannot be undone, and a finding that was announced is not announced again. For `digest`, a mistyped `--json` (for example `--jsno`) gives a table to a script that expects JSON and exits 0, so the script fails later with a parse error that does not name the cause.

This is the same class of fault that #417 and #421 repaired for the agent commands: a mistyped argument starts a wider run than the person asked for.

## Recommendation

Add an assertion (proposed in the remedy commit) that `spekk observer announce` and `spekk observer digest` print the error of the shared parser, do nothing else, and exit with status 1, as `scan-check` and `install-cron` already do. `announce` must not fetch, deliver or push in that case. `--help` keeps working.