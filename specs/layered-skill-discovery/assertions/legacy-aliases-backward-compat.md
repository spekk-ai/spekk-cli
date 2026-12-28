---
id: legacy-aliases-backward-compat
parent: layered-skill-discovery
created: 2026-03-28T12:00:00Z
priority: 1
status: done
---

# Legacy Aliases Preserve Backward Compatibility

## Description

Existing CLI subcommands (`spekk coach meeting`, `spekk coach coordinate`) continue to work via legacy alias mappings in the `SkillResolver` (`legacyAliases` in `internal/cli/skill.go`). No other code maps subcommands to skill content.

## Success Criteria

- `spekk coach meeting` resolves to `meeting-notes-to-specs-skill` via legacy alias
- `spekk coach coordinate` resolves to `coordinator-skill` via legacy alias
- `spekk builder review` resolves to `review-skill`, and `spekk observer coverage-gap` and `spekk observer prune` resolve to `coverage-gap-skill` and `prune-skill`
- Meeting-specific transcript handling works (coach-specific behavior preserved)
- `internal/serve/serve.go` uses `SkillResolver` for coordinator skill resolution
- `spekk coach --help` lists alias names (`meeting`, `coordinate`) as the displayed subcommand names, not the underlying skill filenames
