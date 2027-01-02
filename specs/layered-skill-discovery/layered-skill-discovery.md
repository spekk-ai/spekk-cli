---
id: layered-skill-discovery
created: 2026-03-28T12:00:00Z
priority: 1
---

# Layered Skill Discovery System

## Overview

Skills for the coach, builder and observer agents are discovered from layered directories. The first layer that has the skill wins; a skill has no override or extension files, which agent prompts have (`PromptResolver`). Users can add their own skills at the local (project) or global (home) level, and package-shipped skills serve as the fallback.

Skills are not hardcoded per agent: a `SkillResolver` finds them by name in layered directories, and the coach, builder and observer commands all use it.

## Architecture

### SkillResolver

`SkillResolver` is a struct in `internal/cli/skill.go`. It provides:
- `ResolveSkill(agent, subcommand)` — returns a `*Skill` (`Name`, `Content`, `Source`) or `nil`
- `ListSkills(agent)` — returns `[]SkillEntry` (`Name`, `Source`) from all layers, deduplicated
- `ListAliases(agent)` — returns the legacy alias map for the agent

Its `Cwd`, `InstallDir`, `GlobalConfigDir` and `EmbeddedFS` fields let tests point every layer at a temp directory or a test filesystem.

### Resolution Order (first match wins)

| Layer | Path | Purpose |
|-------|------|---------|
| Local | `.spekk/skills/{agent}/*.md` | Project-specific skills |
| Global | `~/.config/spekk/skills/{agent}/*.md` | User's personal skills across all projects |
| Package | `<installDir>/specs/coach-skills-system/` (coach), `specs/builder-skills/` (builder), `specs/observer-skills/` (observer) | Skill files in the install directory: the current directory when it has a `specs/` directory, or else the directory of the binary or its parent |
| Embedded | the same paths inside the binary (`//go:embed` in `embedded.go`) | Built-in skills; the fallback when no directory has the skill |

### Skill Name Derivation

- Primary: filename stem minus `.md` (e.g., `my-validator.md` → subcommand `my-validator`)
- Secondary: frontmatter `id` field as alternative lookup name

### Legacy Aliases

Short subcommand names map to skill filename stems (`legacyAliases` in `internal/cli/skill.go`):
- coach: `meeting` → `meeting-notes-to-specs-skill`, `coordinate` → `coordinator-skill`, `validate` → `business-model-validator-skill`, `property-tests` → `property-tests-skill`
- builder: `review` → `review-skill`
- observer: `coverage-gap` → `coverage-gap-skill`, `prune` → `prune-skill`

### Skill Activation

When a skill resolves, its full markdown content is inlined into the activation message within `<skill-content>` tags. The agent receives the complete workflow instructions directly — same pattern as the existing coach skill inlining.

## All Agents Support Skills

- **Coach:** `spekk coach <skill>` (the first argument is the skill name; the coach has no flag except `--help` and `-h`, and another flag is an error. The meeting skill takes one transcript argument under each of its names, and any other extra argument is an error: `coach-extra-argument-exits`)
- **Builder:** `spekk builder <skill> [flags]` (first positional arg is the skill name; a name that does not resolve is an error)
- **Observer:** `spekk observer <skill> [flags]` (added via `observer-skill-discovery` spec; package directory is `specs/observer-skills/`)

A future agent type is registered in `validAgents` (prompts, `internal/cli/prompt.go`), `packageSkillDirNames` (skills, `internal/cli/skill.go`), `ValidAgents` (`spekk install <agent> <skill>`, `spekk uninstall` and `spekk skills list`, `internal/install/args.go`) and, when it has short names, `legacyAliases`. Its built-in skill files go in the `//go:embed` list of `embedded.go`, its command goes in `cmd/spekk/main.go`, and `agentHelpExtras` can add options and examples to its help.

## Dynamic Help

`spekk coach --help`, `spekk builder --help`, and `spekk observer --help` all dynamically list available skills by calling `SkillResolver.ListSkills()` via the shared `ShowHelp` helper in `internal/agent/launcher.go`.

## Assertions

See `assertions/` for what must be true about layered skill discovery.
