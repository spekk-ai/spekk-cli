---
slug: skill-discovery-spec-names-js-files
type: outdated_specs
severity: medium
status: resolved
created: 2026-12-21T12:00:00Z
announced: 2026-12-21T20:03:46Z
affected:
  - specs/layered-skill-discovery/layered-skill-discovery.md
  - specs/layered-skill-discovery/assertions/builder-supports-skills.md
  - specs/layered-skill-discovery/assertions/skill-resolver-layered-resolution.md
  - specs/layered-skill-discovery/assertions/skill-resolver-tested.md
  - specs/layered-skill-discovery/assertions/coach-uses-skill-resolver.md
  - specs/layered-skill-discovery/assertions/legacy-aliases-backward-compat.md
  - specs/layered-skill-discovery/assertions/legacy-skill-classes-removed.md
  - internal/cli/skill.go
  - internal/agent/builder.go
  - embedded.go
---

# The layered skill discovery spec still describes the JavaScript implementation

## Issue Description

The `layered-skill-discovery` spec and all six of its assertions are `done`, but their success criteria name JavaScript files, classes and functions that no longer exist: `src/cli/skill-resolver.js`, `src/builder/cli.js`, `src/coach/cli.js`, `src/serve/index.js`, `src/**/__tests__/*.test.js`, `package.json`, `resolveSkill()`, `listSkills()`, `extractSkillArg()`, `showHelp()`, and a `{ homeDir, cwd }` constructor. The repository has no `src/` directory and no `package.json`. Skill resolution is Go: `internal/cli/skill.go`, `internal/agent/builder.go`, `internal/agent/launcher.go`, `cmd/spekk/main.go`, `internal/serve/serve.go`.

The spec also leaves out a layer that the code has. `ResolveSkill` falls back to skills built into the binary (`resolveFromEmbedded`, `Source: "(embedded)"`), and `embedded.go` embeds the built-in coach, builder and observer skills. The spec's resolution table stops at the package directory.

The drift is not only historical. #408 (2026-12-20) added a criterion to `builder-supports-skills` (an unknown name exits with an error, `builder-unknown-skill-exits`) and left the criterion above it, `src/builder/cli.js imports and uses SkillResolver from src/cli/skill-resolver.js`, unchanged. Current behavior is being added to a spec whose other criteria nobody can check.

## Evidence

- `specs/layered-skill-discovery/layered-skill-discovery.md:19`: "A new `SkillResolver` class in `src/cli/skill-resolver.js` provides: `resolveSkill(agentName, subcommand)` … `listSkills(agentName)` … Constructor accepts `{ homeDir, cwd }`."
- `specs/layered-skill-discovery/assertions/builder-supports-skills.md:14,18`: names `src/builder/cli.js` and `src/cli/skill-resolver.js`. Line 23 names `extractSkillArg()`. The Go code is `ExtractSkillArg` / `ExtractSkillArgFromFlagSet` in `internal/agent/builder.go:92-123`.
- `skill-resolver-layered-resolution.md`: "`SkillResolver` is a class in `src/cli/skill-resolver.js`", constructor defaults `os.homedir()` and `process.cwd()`. In Go it is a struct, `internal/cli/skill.go:43-51`, with `GlobalConfigDir`, `Cwd`, `InstallDir` and `EmbeddedFS` fields.
- `skill-resolver-tested.md`: requires `src/cli/__tests__/skill-resolver.test.js` and `src/builder/__tests__/cli.test.js`. The tests are `internal/cli/skill_test.go` and `internal/agent/builder_test.go` (`TestExtractSkillArg_*`).
- `coach-uses-skill-resolver.md`, `legacy-aliases-backward-compat.md`: name `src/coach/cli.js`, `src/serve/index.js`, `launchCoachAgent()`, `showHelp()`. In Go these are `cmd/spekk/main.go` (`launchCoachAgent`), `internal/serve/serve.go:504` and `agent.ShowHelp`.
- `legacy-skill-classes-removed.md`: "`package.json` `files` array includes `specs/builder-skills/`". There is no `package.json`. Built-in skills ship through `//go:embed` in `embedded.go:11`.
- `internal/cli/skill.go:180` (`resolveFromEmbedded`) is a fourth layer. No criterion in the spec mentions it.
- `internal/cli/skill.go:14-29`: aliases now include `validate`, `property-tests`, `review`, `coverage-gap` and `prune`. The spec lists only `meeting` and `coordinate`.

## Impact

The `done` status of these six assertions certifies nothing. A builder or reviewer who checks a criterion as written finds that every file it names is missing. An observer that compares criteria with code can read that as a `code_spec_misalignment` and flip an assertion to `failed`, which would send a builder off to recreate JavaScript files. The embedded layer is the one most users depend on, since `spekk` installed as one binary has no `InstallDir` skills. It has no spec, so a change that drops or reorders it breaks no stated criterion. New criteria such as the one #408 added sit next to ones nobody can check, and nothing marks which of them are current.

## Recommendation

Restate the spec and its assertions for the Go implementation, keeping the behavior the same: name the Go files, types and tests, add the embedded layer as the last fallback, and list the current aliases. The remedy commit on this branch does that. It changes no status. A reviewer should confirm that each restated criterion holds today (the evidence above suggests it does) before merging. Other specs in the tree still name `src/*.js` paths. This observation covers only `layered-skill-discovery`, which the last week of commits touched.