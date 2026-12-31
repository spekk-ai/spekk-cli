---
id: run-observer-detects-skill
parent: observer-skill-discovery
created: 2026-05-22T12:00:00Z
priority: 1
status: done
depends-on: skill-resolver-includes-observer
branch: feature/extend-observer
---

# RunObserver Detects and Activates Skills

## Description

When a user runs `spekk observer <skill-name> [args...]` and `<skill-name>` resolves to an observer skill, the observer launches with the skill content inlined into the activation message. When no skill is provided, the observer runs in its default monitoring mode. A first positional argument that is not a skill is an error (`observer-unknown-skill-exits`).

## Success Criteria

- `RunObserver` in `internal/agent/observer.go` checks the first positional arg, before or after the flags, against `SkillResolver.ResolveSkill("observer", arg)`
- If a skill resolves, `BuildSkillMessage(installDir, "observer", skillName, args)` is called and the result is appended to the activation message
- The activation message contains the skill content wrapped in `<skill-content>` tags (delegated through the existing `BuildSkillMessage` helper)
- If there is no positional arg, the observer runs a scan. The flags (`--quiet`, `--headless`, `--claude-path`, `--mcp-config`) apply to a scan and to a skill run, and an argument error stops both (`observer-argument-errors-exit`)
- If the first positional arg does not resolve as a skill, the command exits with an error and starts no agent (`observer-unknown-skill-exits`)
- Skill invocation does not break existing observer flag behavior — `spekk observer --quiet` still works
- Tests verify both the skill-found and skill-not-found paths for observer

**Tests:** internal/agent/observer_test.go, cmd/spekk/agent_wrong_argument_test.go
