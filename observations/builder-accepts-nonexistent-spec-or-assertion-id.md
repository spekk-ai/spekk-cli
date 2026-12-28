---
slug: builder-accepts-nonexistent-spec-or-assertion-id
type: code_spec_misalignment
severity: medium
status: resolved
created: 2026-12-27T12:00:00Z
announced: 2026-12-27T20:04:48Z
affected:
  - internal/agent/builder.go
  - specs/builder-cli-flags/assertions/spec-flag.md
  - specs/builder-cli-flags/assertions/assertion-flag.md
  - specs/builder-cli-flags/assertions/dry-run-flag.md
---

# `spekk builder --spec` and `--assertion` with an ID that does not exist give no error and wait forever

## Issue Description

`spec-flag` and `assertion-flag` are both `done`, and each one says the command "Shows error if [the] ID doesn't exist". The builder checks only that the value is made of allowed characters. It never checks that a spec or assertion with that ID exists. With an ID that does not exist, `spekk next` returns `complete`. The builder then prints `All assertions completed. Waiting for new work...` and polls forever. It shows no error, and also does not exit with `--dry-run` or after the single build that `--assertion` promises.

## Evidence

- `internal/agent/builder.go`, `ValidateSpecOrAssertionID` (around line 26): it checks the value against `specIDRe` only. In `RunBuilder` (around line 305) it is the only check on `cfg.Spec` and `cfg.Assertion`. Nothing looks up the ID in the spec tree.
- `specs/builder-cli-flags/assertions/spec-flag.md`, `status: done`: "Shows error if spec ID doesn't exist".
- `specs/builder-cli-flags/assertions/assertion-flag.md`, `status: done`: "Shows error if assertion ID doesn't exist" and "Exits after building (single assertion, no loop)".
- `specs/builder-cli-flags/assertions/dry-run-flag.md`, `status: done`: "Exits immediately after displaying" and "Works with `--spec` to preview filtered queue".
- Run on `origin/main` (e3b96f5), with `--dry-run` so that no agent starts:
  - `spekk builder --spec no-such-spec --dry-run` printed `Builder loop complete. 0 assertions completed.`, then `All assertions completed. Waiting for new work...` on every iteration. It had not exited when `timeout` stopped it (exit 124).
  - `spekk builder --assertion no-such-assertion --dry-run` did the same.
  - `spekk next --spec no-such-spec` and `spekk next --assertion no-such-assertion` print `{"type": "complete", ... "All specifications are complete"}` and exit 0. That is the answer for a finished tree, not for an unknown ID.

This is a different gap from `builder-ignores-argument-errors`. That observation covers arguments the parser rejects. Here the arguments are well formed, and the ID they name does not exist.

## Impact

A user who mistypes a spec or assertion ID is told that everything is complete, and the command never ends. Nothing says the ID was wrong. A `--dry-run` preview, which should end at once, hangs. An unattended `--assertion` run does not stop after one build as the spec says. It waits for work that cannot arrive.

## Recommendation

The remedy commit sets `spec-flag` and `assertion-flag` back to `failed`, so the builder takes them up again. The intended behavior is already in their success criteria: when the ID does not exist, print an error that names it and exit with status 1, before any `spekk next` loop or agent starts, also with `--dry-run`. Reviewers may also want to decide whether `spekk next` itself should report an unknown `--spec` or `--assertion` ID instead of `complete`. This observation does not propose that.