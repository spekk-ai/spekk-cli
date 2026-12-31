---
slug: consolidate-run-locks-skill-file-stem
type: code_spec_misalignment
severity: medium
status: resolved
created: 2026-12-30T12:00:00Z
announced: 2026-12-30T20:04:52Z
affected:
  - internal/agent/observer.go
  - internal/cli/skill.go
  - internal/agent/launcher.go
  - internal/agent/observer_test.go
  - specs/observer-agent/assertions/install-cron.md
---

# `spekk observer consolidate` locks `observer-consolidate-skill.lock`, and help and the unknown-skill error list `consolidate-skill`

## Issue Description

The `install-cron` assertion (status `done`) says that each headless skill run locks
`.spekk/observer-<skill>.lock`, "so `consolidate` locks `.spekk/observer-consolidate.lock`".
The scheduled consolidation run, `spekk observer consolidate --headless`, locks
`.spekk/observer-consolidate-skill.lock` instead.

The cause is the name that the resolver gives the skill. `consolidate` has no entry in
`legacyAliases`, so it resolves through the frontmatter `id: consolidate` of
`specs/observer-skills/consolidate-skill.md`. A frontmatter-id match returns the
**filename stem** (`consolidate-skill`) as `Skill.Name`. `RunObserver` passes `skill.Name` to
`ObserverLockFile`, so the lock is named after the stem and not after the name the user typed.

The same stem appears in two places that a user reads. Commit #417 (2026-12-27) added the
second one:

- `spekk observer --help` lists `consolidate-skill` under AVAILABLE SKILLS. `coverage-gap` and
  `prune` show their invocation names, because they have aliases.
- The new `UnknownSkillError` prints `Available observer skills: consolidate-skill, coverage-gap, prune`
  when a user mistypes a name. The command it documents everywhere else is `spekk observer consolidate`
  (the install-cron line, `docs/cli-reference.md`, and the observer prompt).

## Evidence

- `specs/observer-agent/assertions/install-cron.md` lines 112–115: "a skill run locks
  `.spekk/observer-<skill>.lock` (so `consolidate` locks `.spekk/observer-consolidate.lock`)".
- `internal/cli/skill.go` `ResolveSkill` and `resolveFromEmbedded`: on a frontmatter `id` match,
  they return `&Skill{Name: stem, ...}`, where `stem` is the filename without `.md`.
- `internal/agent/observer.go` `RunObserver`: `lockFile := ObserverLockFile(wd, skill.Name)`. The
  comment on `ObserverLockFile` repeats the spec's claim that `consolidate` keeps
  `.spekk/observer-consolidate.lock`.
- `internal/agent/observer_test.go` `TestObserverLockFile_ConsolidateKeepsItsPath` calls
  `ObserverLockFile("/proj", "consolidate")` directly, so it passes. No test covers the name that
  `RunObserver` really passes.
- Reproduced with the CLI built from `origin/main` (15f8040). In a fresh git repository without
  `.spekk/`, `spekk observer consolidate --headless --claude-path <fake>` fails with
  `opening lock file .../.spekk/observer-consolidate-skill.lock: no such file or directory`.
- `spekk observer consolidat` prints
  `Available observer skills: consolidate-skill, coverage-gap, prune` (`UnknownSkillError` in
  `internal/agent/launcher.go`, which uses `SkillNames`, which only maps aliases back).

## Impact

An operator who follows the spec or the docs, and looks for or clears
`.spekk/observer-consolidate.lock` after a stuck consolidation run, finds a file that is not held,
while the real lock is held under another name. Each new user skill whose frontmatter `id`
differs from its filename locks a file that is named after neither. The help and the error from
#417 teach a name (`consolidate-skill`) that is in no doc and in no cron line. Overlap
protection still works, because every way of starting consolidate resolves to the same stem.

## Recommendation

Make a skill run carry the name the user invokes (the frontmatter `id`, or the alias) for the lock
file and for the help and error lists, or add a `consolidate` alias. Add a test that runs
`RunObserver` (or the built CLI) and checks the lock path, not only `ObserverLockFile`. The remedy
commit flips `install-cron` to `failed`, so that the builder takes this up.