---
slug: builder-ignores-argument-errors
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-25T12:00:00Z
announced: 2026-12-25T20:04:43Z
affected:
  - internal/agent/builder.go
  - internal/cli/flags.go
  - specs/builder-cli-flags/assertions/deduplicate-parse-flags.md
  - specs/builder-cli-flags/builder-cli-flags.md
---

# `spekk builder` ignores argument errors and runs with the scope flag dropped

## Issue Description

`cli.ParseFlags` reports unknown arguments, a string flag with no value, and a repeated string flag in `ParseResult.Err`. `spekk builder` never reads that error. When it cannot parse a flag, it drops the flag and carries on. A scope flag that is dropped this way widens the run: `spekk builder --spec=<id>` (the `--flag=value` form, which the parser does not support) or `spekk builder --spec` with no value runs the continuous build loop over every open assertion in the tree, with `--dangerously-skip-permissions`. A misspelled flag, for example `--onse`, starts the continuous loop when the user asked for one build.

No spec says what the builder does with an argument error. `deduplicate-parse-flags` requires only `spekk list` and `spekk observer install-cron` to reject reported argument errors. So a builder that ignores them and a builder that exits 1 both meet the specs as written. The recent `builder-unknown-skill-exits` sets the intended direction for a mistyped skill name: a mistake in the arguments must not fall back to the build loop. Nothing states that rule for a mistake in the flags.

## Evidence

- `internal/agent/builder.go`, `ParseBuilderFlags` (around line 77): it calls `cli.ParseFlags(args, BuilderFlags)` and returns a `BuilderConfig` without checking `parsed.Err`. `RunBuilder` (around line 294) uses only that config.
- `internal/cli/flags.go`, `ParseFlags` (around lines 81–110): it records `unknown argument %q`, `%s must be supplied only once` and `%s requires a value` in `Err`. Lookup is by exact token, so `--spec=x` is an unknown argument.
- `specs/builder-cli-flags/assertions/deduplicate-parse-flags.md`: "`spekk list` and `spekk observer install-cron` reject reported argument errors, including unsupported `--flag=value` syntax." The builder is not named.
- Run on main (e3b96f5), with `--dry-run` added so that no agent starts:
  - `spekk builder --spec=no-such-spec --dry-run` printed `Assertion: protocol-records-delivery-additions` (an assertion in `sandbox-protocol-version`) and exited 0.
  - `spekk builder --dry-run --spec` printed the same assertion and exited 0.
  - `spekk builder --onse --dry-run` printed the same assertion and exited 0.
  - For comparison, `spekk builder --spec no-such-spec --dry-run` honored the scope and found no assertion.

## Impact

A user who scopes a build to one spec and writes `--spec=<id>` gets an unattended loop that builds and commits assertions from every spec, with permission prompts skipped. This is the same risk that `builder-unknown-skill-exits` closed for a mistyped skill name, now reached through a mistyped flag. The command does not report the mistake.

## Recommendation

State that `spekk builder` rejects every argument error that the shared parser reports: it prints the error, starts no agent, runs no `spekk next` loop, and exits with status 1, also with `--dry-run`. The remedy commit adds the assertion `builder-argument-errors-exit` under `builder-cli-flags` with that text. Reviewers may also want to check the other agent commands that use `ParseFlags` without reading `Err` (for example `ParseObserverFlags` in `internal/agent/observer.go`), which this observation does not cover.