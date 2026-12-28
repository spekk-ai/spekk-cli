---
id: coach-unknown-skill-exits
parent: layered-skill-discovery
created: 2026-12-26T12:00:00Z
priority: 1
status: done
---

# `spekk coach <name>` with a name that is not a coach skill exits with status 1

A skill name as the first argument of `spekk coach` launches the coach with that skill active (`coach-uses-skill-resolver`). When the name matches no coach skill, the command must not fall back to the default coach session: a mistyped skill name would then start an agent session that skips permission prompts and runs a workflow the user did not ask for, and drop any arguments that follow the name.

## Success Criteria

- When the first argument of `spekk coach` does not start with `-`, is not `help`, and does not resolve as a coach skill in any skill layer, the command prints an error that names the argument and says that no coach skill has that name. It also lists the available coach skills or points to `spekk coach --help`.
- The command starts no agent and exits with status 1.
- `spekk coach` with no argument, and `spekk coach --help`, `-h` or `help`, behave as before.
- A name that resolves as a coach skill behaves as before, including the transcript argument of `meeting`.
- `docs/cli-reference.md` states that an unknown coach skill name is an error.

**Tests:** cmd/spekk/agent_wrong_argument_test.go (TestWrongArgumentStartsNoAgent/coach_unknown_skill for the error, the exit status, and no agent; coach_with_no_name, coach_help and coach_skill_with_a_transcript for the calls that behave as before)
