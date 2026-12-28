---
id: builder-argument-errors-exit
parent: builder-cli-flags
created: 2026-12-25T12:00:00Z
priority: 1
status: done
---

# `spekk builder` with an argument error exits with status 1

The shared parser reports unknown arguments, a string flag with no value, and a repeated string flag (`deduplicate-parse-flags`). When the builder drops a flag it cannot parse, a scope flag is lost and the run widens: `spekk builder --spec=<id>` or `spekk builder --spec` with no value would build every open assertion, with permission prompts skipped. A mistake in the flags must not fall back to a wider build, as a mistyped skill name must not (`builder-unknown-skill-exits`).

## Success Criteria

- When the shared parser reports an argument error for `spekk builder`, the command prints the error, starts no agent, runs no `spekk next` loop, and exits with status 1. This holds for an unknown argument (including the unsupported `--flag=value` form), a string flag with no value, and a repeated string flag. The first positional argument is the skill name, not an argument error: a name that resolves starts a skill run, and a name that does not is the error of `builder-unknown-skill-exits`. An empty first positional argument (a script with an unset variable) is a name that does not resolve.
- This also holds with `--dry-run`, `--once`, `--interactive`, and on a skill run.
- `spekk builder --help` still prints the help.
- Arguments that the parser accepts behave as before.
- `docs/cli-reference.md` states that the builder rejects argument errors.

**Tests:** cmd/spekk/agent_wrong_argument_test.go (TestWrongArgumentStartsNoAgent/builder_unknown_flag, builder_unknown_flag_*, builder_flag=value, builder_spec_with_no_value, builder_repeated_spec, builder_second_positional_argument and builder_empty_name for the error, the exit status, and no agent; builder_help_with_an_unknown_flag for the help; builder_skill_after_a_flag_value, builder_known_spec and builder_known_assertion for accepted arguments)
