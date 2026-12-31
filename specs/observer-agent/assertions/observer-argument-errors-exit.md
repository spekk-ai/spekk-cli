---
id: observer-argument-errors-exit
parent: observer-agent
created: 2026-12-28T12:00:00Z
priority: 1
status: done
---

# `spekk observer` with an argument error exits with status 1

The shared parser reports unknown arguments, a string flag with no value, and a repeated string flag (`deduplicate-parse-flags`). When the observer drops an argument it cannot parse, the run starts without what the person asked for, with permission prompts skipped: `spekk observer --mcp-config=<file>` runs without the MCP servers (the failure `mcp-config-flag` exists to prevent), and `spekk observer --hedless` starts an interactive session. The builder refuses these errors (`builder-argument-errors-exit`), and the observer must too.

## Success Criteria

- When the shared parser reports an argument error for `spekk observer`, the command prints the error, starts no agent, and exits with status 1. This holds for an unknown argument (including the unsupported `--flag=value` form, such as `--mcp-config=<file>`), a string flag with no value, and a repeated string flag. The first positional argument is the skill name or subcommand, not an argument error: a name that does not resolve is the error of `observer-unknown-skill-exits`.
- This holds for a scan and for a skill run, with and without `--headless`.
- The removed `--interval` flag still prints its own message (`RemovedObserverFlag`).
- `spekk observer --help` still prints the help.
- Arguments that the parser accepts behave as before.
- `docs/cli-reference.md` states that the observer rejects argument errors.

**Tests:** cmd/spekk/agent_wrong_argument_test.go (TestWrongArgumentStartsNoAgent/observer_unknown_flag*, observer_flag=value, observer_flag_with_no_value, observer_repeated_flag and observer_second_positional_argument for the error, the exit status, and no agent; observer_help_with_an_unknown_flag for the help; observer_every_flag_on_a_skill_run, observer_skill and observer_with_no_name for accepted arguments), internal/agent/observer_test.go (TestRunObserver_RefusesRemovedIntervalFlag), internal/agent/observer_mcp_test.go (TestRunObserver_RefusesBadMCPConfig for `--mcp-config` with no value)
