---
slug: coach-drops-extra-arguments
type: underspecified_spec
severity: medium
status: open
created: 2026-12-31T12:00:00Z
announced: 2026-12-31T20:04:49Z
affected:
  - cmd/spekk/main.go
  - internal/agent/launcher.go
  - specs/layered-skill-discovery/layered-skill-discovery.md
  - specs/layered-skill-discovery/assertions/coach-argument-errors-exit.md
---

# `spekk coach` drops a second word, and a transcript reaches the meeting skill under one of its three names only

## Issue Description

The specs do not say what `spekk coach` does with a positional argument after the skill name. `spekk builder` and `spekk observer` reject a second positional argument and exit 1 (`builder-argument-errors-exit`, `observer-argument-errors-exit`). Since #421, `spekk coach` rejects an argument that starts with `-` (`coach-argument-errors-exit`). Neither the spec nor the assertion covers any other extra word. The only extra word named anywhere is "the transcript argument of `meeting`".

The code accepts the extra word, then drops it. The transcript is read only when the first argument is the literal string `meeting`. The meeting skill also starts under two other names: its filename stem `meeting-notes-to-specs-skill` and its frontmatter id `meeting-notes-to-specs` (`skill-name-derivation`). Under those names the transcript is ignored. The agent also does not get the line that tells it to ask for a transcript. Every one of these calls exits 0 and starts an agent with permission prompts skipped.

#421 states this as left open: "`spekk coach` still drops an extra word that is not a flag (`spekk coach coordinate extra`) ... #419 leaves the first one open for a decision." Both behaviors fit the current text: dropping the word, and rejecting it as the builder and the observer do.

## Evidence

- `cmd/spekk/main.go` (`launchCoachAgent`, around lines 940-975): the loop rejects only arguments with a `-` prefix. It then resolves `args[0]` and passes the whole `args` slice to `BuildSkillMessage`. Nothing checks `len(args)`.
- `internal/agent/launcher.go` (`BuildSkillMessage`, lines 64-84): `if subcommand == "meeting" && len(args) > 1` is the only use of `args[1]`. Nothing reads `args[2]` or later. For any other skill, and for `meeting` under another name, `args[1]` is not used.
- `specs/layered-skill-discovery/layered-skill-discovery.md` line 53 defines the coach call as `spekk coach <skill>` and says nothing about a second argument.
- `specs/layered-skill-discovery/assertions/coach-argument-errors-exit.md` covers only arguments that start with `-`.
- Built CLI from `origin/main` (8ce09f5), with a stand-in `claude` that records its arguments:

  | Call | Exit | Agent started | Transcript in message |
  |------|------|---------------|-----------------------|
  | `spekk coach meeting notes.txt` | 0 | yes | yes |
  | `spekk coach meeting-notes-to-specs notes.txt` | 0 | yes | no |
  | `spekk coach meeting-notes-to-specs-skill notes.txt` | 0 | yes | no |
  | `spekk coach coordinate notes.txt extra` | 0 | yes | n/a (both words dropped) |

## Impact

- A person who starts the meeting skill by its id or filename (the coach prompt lists it as `meeting-notes-to-specs-skill`) gets a session without the transcript and without a request for one. The command exits 0, so the loss is silent.
- `spekk coach coordinate extra` starts a session that ignores what the person typed. This is the failure that #417 and #421 removed from the builder and the observer: a run that does not do what was asked, with permission prompts skipped.
- The three agents now differ on one class of input, and no spec says whether that is intended.

## Recommendation

Decide the intended result and state it in the spec. The remedy commit proposes:

- The meeting skill takes one transcript argument under every name that starts it.
- Any other positional argument after the skill name is an error: the command names it, starts no agent, and exits 1, as the builder and the observer do.

It adds this as a new assertion `coach-extra-argument-exits` (status `not_started`) and updates the coach line in `layered-skill-discovery.md`. If dropping the word is intended instead, close this PR and record that choice in the spec.