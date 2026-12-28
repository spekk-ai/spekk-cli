---
id: skill-resolver-tested
parent: layered-skill-discovery
created: 2026-03-28T12:00:00Z
priority: 1
status: done
depends-on: skill-resolver-layered-resolution
---

# SkillResolver Has Comprehensive Test Coverage

## Description

The `SkillResolver` is tested using isolated temp directories for the three layers on disk and a test filesystem for the embedded layer. Tests cover resolution order, override semantics, aliases, frontmatter id matching, listing, and deduplication. Coach and builder CLI tests cover skill extraction and the skill message.

## Success Criteria

- `internal/cli/skill_test.go` has tests for:
  - Resolution from package, global, and local directories
  - Local overrides global, local overrides package
  - Legacy alias resolution (`meeting` → `meeting-notes-to-specs-skill`, and the builder and observer aliases)
  - Frontmatter `id` field resolution
  - `ListSkills()` returns skills from all layers, deduplicated, including embedded skills
  - Embedded fallback, and a skill on disk shadowing an embedded one
  - `nil` returned for unknown skills and for an empty name
- `internal/agent/builder_test.go` includes tests for `ExtractSkillArg`
- `internal/agent/launcher_test.go` includes tests for `BuildSkillMessage`
- All tests use temp directories or a test filesystem for isolation (no side effects on real file system)
