---
id: legacy-skill-classes-removed
parent: layered-skill-discovery
created: 2026-03-28T12:00:00Z
priority: 2
status: done
---

# Legacy Skill OOP Classes Are Removed

## Description

Skills are plain markdown files with no code of their own. Skills are inlined by the CLI at launch — the agent prompt does not include a `Skills directory:` path.

## Success Criteria

- No skill is implemented as code: every built-in skill that `SkillResolver` finds is a markdown file under `specs/coach-skills-system/`, `specs/builder-skills/` or `specs/observer-skills/`. The `spekk-dev-loop` skill of `spekk install` is a markdown file too, under `specs/install-spekk-dev-loop-skill/`
- The activation message (`BuildActivationMessage`) does not include a `Skills directory:` line
- The `//go:embed` list in `embedded.go` includes the built-in skill files, so they ship in the binary
