---
slug: builder-unknown-skill-starts-build-loop
type: missing_capability
severity: medium
status: resolved
created: 2026-12-20T12:00:00Z
announced: 2026-12-20T20:03:46Z
affected:
  - internal/agent/builder.go
  - specs/layered-skill-discovery/assertions/builder-supports-skills.md
  - specs/builder-cli-flags/builder-cli-flags.md
  - docs/cli-reference.md
---

# A mistyped builder skill name starts the continuous build loop

## Issue Description

A user who runs `spekk builder <skill>` with a name that matches no builder skill gets no error. The command drops the name and starts the default continuous build loop. That loop launches `claude --dangerously-skip-permissions` on every open assertion until it is stopped. No spec lets a user find out that the skill name was wrong before any build starts. The only spec that covers this case asks for the fallback: "If the positional arg does not resolve as a skill, normal builder behavior continues."

The last week of work made skill runs safer: `builder-skill-run-signals` (#405) and `builder-skill-run-flags` (#407). Neither covers a skill name that does not resolve. The note on #407 says "an unknown or broken skill still fails as before". That is true for a skill that resolves but cannot be read. It is not true for a name that does not resolve, which builds the whole queue.

## Evidence

- `internal/agent/builder.go:316-343`: `skillMessage` is only set when `sr.ResolveSkill("builder", skillName) != nil`. When the name does not resolve, `skillMessage` stays `""` and `RunBuilder` goes on to the mode banner and the `spekk next` loop.
- `internal/agent/builder.go:77-87`: `ParseBuilderFlags` drops `parsed.Err`, so the shared parser's unknown-argument report (`deduplicate-parse-flags`) does not reach the builder.
- Reproduced on `a2f0003`: `spekk builder nosuchskill --dry-run` prints `Dry run - showing what would be built...` and the next assertion, then exits 0. Without `--dry-run`, the same command starts the continuous loop (`Starting Builder Agent (continuous mode)...`).
- `specs/layered-skill-discovery/assertions/builder-supports-skills.md`: "If the positional arg does not resolve as a skill, normal builder behavior continues". This assertion still names the removed JavaScript CLI (`src/builder/cli.js`), which shows it was written before the continuous loop became the default.
- `specs/builder-cli-flags/builder-cli-flags.md` and `docs/cli-reference.md:514` describe only a skill name that resolves ("A skill name as the first positional argument launches one Claude Code session with that skill active, and no loop").

## Impact

A one-letter typo in a skill name (for example `spekk builder reveiw` for `review`) turns a planned single session into an unattended run. That run builds and commits every open assertion with permission prompts skipped. The user expected one session and no loop, so they are unlikely to be watching it. `spekk loop builder` has the same default loop, so a script that wraps a skill run has the same risk.

## Recommendation

State that a positional argument to `spekk builder` that does not resolve as a builder skill is an error: the command prints that no builder skill has that name, lists or points to the available skills, starts no agent, and exits with status 1. Replace the fallback criterion in `builder-supports-skills` with a pointer to the new rule. The remedy commit on this branch adds that rule as assertion `builder-unknown-skill-exits` under `builder-cli-flags`. If the fallback is wanted on purpose, close this PR and keep the branch, or add a `dont-flag` entry.