---
id: coach-uses-skill-resolver
parent: layered-skill-discovery
created: 2026-03-28T12:00:00Z
priority: 1
status: done
depends-on: skill-resolver-layered-resolution
---

# Coach CLI Uses SkillResolver for Skill Detection

## Description

The coach CLI (`launchCoachAgent` in `cmd/spekk/main.go`) delegates all skill resolution to `SkillResolver`; no agent has a hardcoded skill map. `BuildSkillMessage` (`internal/agent/launcher.go`) builds the skill part of the activation message. `ShowHelp` dynamically lists available coach skills.

## Success Criteria

- `BuildSkillMessage` resolves the skill with `SkillResolver.ResolveSkill(agent, subcommand)`
- `launchCoachAgent` uses `SkillResolver.ResolveSkill("coach", subcommand)` to detect skills
- `ShowHelp` lists available skills through `SkillResolver.ListSkills("coach")`
- Skill content is inlined within `<skill-content>` tags in the activation message
- If the first argument does not resolve as a coach skill, the command exits with an error and starts no agent (`coach-unknown-skill-exits`)
- Meeting-specific transcript handling works for `spekk coach meeting`
- Adding a new coach skill requires only creating a markdown file — no code changes needed
