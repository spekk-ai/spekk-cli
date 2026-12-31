---
slug: observer-ignores-unknown-flags
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-28T12:00:00Z
announced: 2026-12-28T20:02:48Z
affected:
  - internal/agent/observer.go
  - specs/observer-agent/assertions/mcp-config-flag.md
  - specs/builder-cli-flags/assertions/builder-argument-errors-exit.md
  - docs/cli-reference.md
---

# `spekk observer` drops flags it cannot parse and runs anyway

## Issue Description

No spec says what `spekk observer` does with an argument error: an unknown
flag, the `--flag=value` form, a string flag with no value, or a repeated
string flag. The code drops them and starts the run, with permission prompts
skipped. #417 gave the builder a rule for this (`builder-argument-errors-exit`:
print the error, start no agent, exit 1) and gave the observer a rule for a
mistyped skill name (`observer-unknown-skill-exits`), but nothing covers a
mistyped observer flag. The #417 PR body says so itself: "`spekk observer`
and `spekk coach` still ignore an unknown flag (`spekk observer --quite`). No
observer PR covers that."

Two implementations satisfy the current specs, and a person sees a different
result from each: drop the argument and run (today), or refuse and exit 1 (the
builder's rule).

## Evidence

- `internal/agent/observer.go:85` — `ParseObserverFlags` calls
  `cli.ParseFlags(args, ObserverFlags)` and never reads `parsed.Err`, which
  holds the first unknown argument or missing value (`internal/cli/flags.go:35`).
- Run with a fake `claude` on `PATH` (built from `origin/main` 15f8040):
  - `spekk observer --hedless` prints "Launching Observer Agent with Claude
    Code...", starts an **interactive** scan with
    `--dangerously-skip-permissions`, and exits 0. A schedule with this
    typo runs without the headless lock file.
  - `spekk observer --mcp-config=/tmp/m.json` starts the scan **without**
    `--mcp-config` in the `claude` arguments, and exits 0. The space form
    `--mcp-config /tmp/m.json` passes `--mcp-config=/tmp/m.json` as expected.
- `specs/observer-agent/assertions/mcp-config-flag.md` exists because the
  observer once "accepted `--mcp-config` without an error and did not give it
  to `claude`, so the run started without those tools and nothing said so".
  The `=` form reproduces that failure today; the assertion only covers the
  space form and a missing value.
- `specs/builder-cli-flags/assertions/builder-argument-errors-exit.md` states
  the rule for the builder; there is no observer counterpart.
- `docs/cli-reference.md` (the `spekk observer` section) says an unknown skill
  name is an error, and says nothing about an unknown flag.

## Impact

A scheduled skill that needs a browser or other MCP tools runs without them
when its crontab line uses `--mcp-config=<file>`, and the run reports nothing
wrong. A mistyped `--headless` in a schedule starts an interactive session
that skips permissions. In both cases the exit status is 0, so the schedule
cannot tell.

## Recommendation

Adopt the builder's rule for the observer: an argument error prints the
error, starts no agent, and exits 1, for a scan and a skill run, with or
without `--headless`. The remedy commit adds the assertion
`observer-argument-errors-exit` to `observer-agent`. Decide separately whether
`spekk coach` needs the same rule; it defines no flags today, so a dropped
flag there changes nothing it does.