---
slug: coach-unknown-skill-starts-default-session
type: missing_capability
severity: medium
status: resolved
created: 2026-12-26T12:00:00Z
announced: 2026-12-26T20:02:44Z
affected:
  - cmd/spekk/main.go
  - specs/layered-skill-discovery/assertions/coach-uses-skill-resolver.md
  - specs/layered-skill-discovery/assertions/builder-supports-skills.md
  - docs/cli-reference.md
---

# A mistyped coach skill name starts a default coach session

## Issue Description

`spekk coach <name>` with a name that resolves as no coach skill gives no error. The command drops the name and launches the default coach session, with `--dangerously-skip-permissions`, as if the user had typed `spekk coach`. Any further arguments are dropped as well, so `spekk coach meetng notes.txt` starts a session that never sees the transcript.

The builder has just been given this capability: `builder-unknown-skill-exits` (#408, #409) makes an unknown builder skill name an error, and `builder-supports-skills` now says so. No spec gives the coach the same behavior. `coach-uses-skill-resolver`, the only assertion that covers how the coach detects a skill, says nothing about a name that does not resolve.

## Evidence

- `cmd/spekk/main.go`, `launchCoachAgent` (around line 946): the skill message is built only `if sr.ResolveSkill("coach", args[0]) != nil`. There is no `else` branch. Control falls through to `BuildActivationMessage` and `agent.Launch(message)` with no skill message.
- `internal/agent/launcher.go`, `Launch`: every launch passes `--dangerously-skip-permissions`.
- `specs/layered-skill-discovery/assertions/coach-uses-skill-resolver.md`: the success criteria cover detection, inlining and help listing, but no criterion covers an argument that does not resolve.
- `specs/layered-skill-discovery/assertions/builder-supports-skills.md`: "If the positional arg does not resolve as a skill, the command exits with an error and starts no agent (`builder-unknown-skill-exits`)". The sibling assertion for the coach has no matching line.
- `docs/cli-reference.md`, `## spekk coach`: "The first positional argument names a skill." It does not say what happens when the name matches no skill, while the builder section now says that an unknown name is an error.

## Impact

A user who mistypes a skill name (for example `spekk coach cordinate`) gets an autonomous agent session that skips permission prompts and runs the wrong workflow. A transcript given to a misspelled `meeting` is silently dropped. Since #409 the builder handles this case, so `spekk builder` and `spekk coach` now behave differently for the same mistake.

## Recommendation

Add an assertion that makes a first argument that resolves as no coach skill an error: print the name, list the available coach skills or point to `spekk coach --help`, start no agent, and exit with status 1. `spekk coach` with no argument, `--help`, and a name that resolves behave as before. The remedy commit on this branch adds `coach-unknown-skill-exits` as `not_started`, and points `coach-uses-skill-resolver` at it.