---
id: skill-resolver-layered-resolution
parent: layered-skill-discovery
created: 2026-03-28T12:00:00Z
priority: 1
status: done
---

# SkillResolver Resolves Skills in Layered Order

## Description

The `SkillResolver` struct discovers skills using a layered resolution order: local (`.spekk/skills/{agent}/`) > global (`~/.config/spekk/skills/{agent}/`) > package (`specs/coach-skills-system/`, `specs/builder-skills/` or `specs/observer-skills/` under the install directory) > embedded (the same paths inside the binary). First match wins.

## Success Criteria

- `SkillResolver` is a struct in `internal/cli/skill.go`
- Its `Cwd`, `InstallDir`, `GlobalConfigDir` and `EmbeddedFS` fields can be set for tests; an empty `GlobalConfigDir` uses `config.GlobalConfigDir()`, and a nil `EmbeddedFS` uses `DefaultEmbeddedSkillFS`
- `ResolveSkill(agent, subcommand)` returns a `*Skill` with `Name`, `Content` and `Source`, or `nil`
- Resolution checks the local dir first, then global, then package, then the embedded skills
- A local skill with the same filename as a global skill takes precedence
- A local or global skill with the same filename as a package skill takes precedence
- A skill file on disk in any layer takes precedence over an embedded skill with the same name; an embedded skill has `Source` `(embedded)`
- Returns `nil` when no skill matches in any layer
- Returns `nil` for a name that is not a local path, such as `../../../notes`, so no name loads a file outside the skill directories; `spekk builder`, `spekk observer` and `spekk coach` then exit with status 1 and start no agent. A name in a subdirectory of a skill directory, such as `team/check`, still resolves
- Package skill directories are: `specs/coach-skills-system/` for coach, `specs/builder-skills/` for builder, `specs/observer-skills/` for observer

**Tests:** internal/cli/skill_test.go, cmd/spekk/agent_wrong_argument_test.go (TestWrongArgumentStartsNoAgent/*_name_outside_the_skill_directories and builder_name_in_a_subdirectory)
