---
slug: builder-help-omits-builder-flags
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-23T12:00:00Z
announced: 2026-12-23T20:02:46Z
affected:
  - internal/agent/launcher.go
  - internal/agent/builder.go
  - specs/builder-cli-flags/builder-cli-flags.md
  - specs/builder-cli-flags/assertions/builder-unknown-skill-exits.md
  - docs/cli-reference.md
---

# `spekk builder --help` lists one of the seven builder flags

## Issue Description

The `builder-cli-flags` spec declares seven flags for `spekk builder`: `--once`, `--exit-when-done`, `--dry-run`, `--spec`, `--assertion`, `--confirm` and `--interactive` / `-i`. No spec says what `spekk builder --help` shows. The help text lists only `--exit-when-done` and `--help`. Two implementations meet the spec as written: help that lists only `--exit-when-done`, and help that lists every flag. A user sees the difference. With the first, `--help` does not show `--dry-run` (the safe preview) or `--once`.

This matters more since #409. When the first positional argument is not a builder skill, the command now prints `Run \`spekk builder --help\` for usage.` (`builder-unknown-skill-exits` allows this as the pointer). A user who typed a wrong word goes to a help screen that does not show the flags they might have meant.

## Evidence

- `internal/agent/launcher.go`, `agentHelpExtras["builder"].Options`: one line, `--exit-when-done      Exit after the last assertion in continuous mode`. `buildHelpText` adds only `--help, -h`.
- Output of `go run ./cmd/spekk builder --help` on `origin/main` (e3b96f5):

  ```
  OPTIONS:
    --exit-when-done      Exit after the last assertion in continuous mode
    --help, -h             Show this help message
  ```

- `internal/agent/builder.go`, `RunBuilder`: the unknown-skill branch prints `Run \`spekk builder --help\` for usage.`
- `internal/agent/builder.go`, `BuilderFlags`: defines `--once`, `--exit-when-done`, `--dry-run`/`-d`, `--confirm`/`-c`, `--interactive`/`-i`, `--spec`/`-s`, `--assertion`, `--help`/`-h`.
- `specs/builder-cli-flags/builder-cli-flags.md`, `## Flags` table: the seven flags. The spec says nothing about the help output.
- `docs/cli-reference.md`, `## spekk builder`: documents all the flags, so the docs and `--help` disagree.

## Impact

A user who reads `--help` cannot find `--dry-run`, `--once`, `--spec`, `--assertion`, `--confirm` or `--interactive`. `--dry-run` is the flag that avoids launching `claude --dangerously-skip-permissions`. A user who does not see it is more likely to start a real build when they wanted a preview. No assertion covers the help text, so a builder has no reason to change it, and a later change could remove the one flag it lists.

## Recommendation

State the intended help output in the spec. The remedy commit adds assertion `builder-help-lists-flags` (status `not_started`): `spekk builder --help` lists every flag in `BuilderFlags`, with its short form and one line that says what it does. The builder then implements it. If a short help is intended, edit the assertion to say which flags it shows.