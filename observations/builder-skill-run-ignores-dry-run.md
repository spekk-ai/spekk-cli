---
slug: builder-skill-run-ignores-dry-run
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-19T12:00:00Z
announced: 2026-12-19T20:02:46Z
affected:
  - internal/agent/builder.go
  - specs/layered-skill-discovery/assertions/builder-supports-skills.md
  - specs/builder-cli-flags/assertions/dry-run-flag.md
  - docs/cli-reference.md
---

# No spec says which builder flags a skill run honors, and `spekk builder <skill> --dry-run` launches the agent

## Issue Description

`builder-supports-skills` says "Skills compose with flags: `spekk builder my-skill --once` works", but names no other flag. `dry-run-flag` says `--dry-run` "Does not launch Claude Code", but speaks only of `spekk builder --dry-run`. No spec says what a skill run does with `--dry-run`, `--interactive`, `--spec`, `--assertion`, `--confirm` or `--exit-when-done`.

Two different results both satisfy the specs:

1. **Ignore the flags (the current code).** A skill run launches the agent with `--dangerously-skip-permissions` whatever flags are given. `spekk builder review --dry-run` starts a real, autonomous agent session.
2. **Honor them.** `--dry-run` previews the skill run and starts no agent, as it does for every other builder run.

A user who adds `--dry-run` to see what a command would do gets the opposite of a preview: an agent that may edit and commit to the repository.

## Evidence

- `internal/agent/builder.go`, `RunBuilder`: the skill branch builds `skillMessage` and the `if skillMessage != ""` block launches `claude --dangerously-skip-permissions` before the `if cfg.DryRun` mode banner is reached. `cfg.DryRun`, `cfg.Spec`, `cfg.Assertion` and `cfg.Confirm` are never read on that path. `cfg.Interactive` is explicitly skipped (`if cfg.Interactive && skillMessage == ""`). #405 reshaped this block and kept that behavior ("`spekk builder <skill> -i` still runs the skill, as before").
- Reproduced with a fake `claude` first on `PATH`: `spekk builder review --dry-run` printed `Starting Builder Agent with skill: review`, launched the fake agent with `--dangerously-skip-permissions`, printed `Builder agent completed skill work`, and exited 0.
- `specs/layered-skill-discovery/assertions/builder-supports-skills.md`: "Skills compose with flags" with `--once` as the only example.
- `specs/builder-cli-flags/assertions/dry-run-flag.md`: "Does not launch Claude Code".
- `docs/cli-reference.md` documents the `--dry-run` row as "Claude Code does not start" and says nothing about flags on a skill run.

## Impact

`--dry-run` is the safe way to see what the builder would do. On a skill run it starts an agent that skips permission prompts. The other flags are dropped without a word, so `spekk builder review --spec auth` reviews whatever the skill chooses, not the `auth` spec.

## Recommendation

State the intended result. The remedy commit adds an assertion: a skill run with `--dry-run` names the skill it would run and starts no agent; the other flags have no effect on a skill run, and `docs/cli-reference.md` says which flags a skill run honors. If a reviewer wants `--interactive` or `--spec` to apply to skill runs, edit the assertion before merging.