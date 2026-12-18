---
slug: builder-skill-run-signals-unspecified
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-18T12:00:00Z
announced: 2026-12-18T20:02:45Z
affected:
  - internal/agent/builder.go
  - specs/layered-skill-discovery/assertions/builder-supports-skills.md
  - specs/builder-cli-flags/builder-cli-flags.md
  - specs/builder-cli-flags/assertions/builder-sigterm-during-build.md
---

# No spec says what `spekk builder <skill>` does on SIGINT or SIGTERM while its agent runs

## Issue Description

Recent work (#397, #401, #403) pinned the signal behavior of every other non-interactive builder command. Continuous `spekk builder`, `spekk loop builder` and `spekk builder --once` all forward SIGTERM to the builder agent, wait for it, and exit with a stated status. A second Ctrl+C has a stated effect, and a further signal exits at once with status 128 plus the signal number. The skill run `spekk builder <skill>` also launches one `claude --dangerously-skip-permissions` builder agent, but no spec says what it does on a signal. Two different results both satisfy the specs:

1. **Exit at once (the current code).** The skill run returns from `RunBuilder` before any signal handler is installed, so SIGINT and SIGTERM end the `spekk` process at once by the default Go runtime action. When SIGTERM reaches only the `spekk` process (a supervisor, `timeout`, `kill -TERM <pid>`), the agent is not signalled. It keeps running as an orphan and keeps editing the repository after the command has exited. On Ctrl+C from a terminal, `spekk` dies at once while an agent that survives SIGINT keeps running.
2. **Forward and wait (what `--once` now does).** The command forwards the signal to the agent, waits for it to exit, and exits with status 1. A further signal exits at once with status 128 plus the signal number.

This is the same orphaned-agent hazard that #400 found for `--once`. A skill run, like `--once`, launches the agent exactly once and then exits, so a scheduled job or a supervisor is just as likely to run it.

## Evidence

- `internal/agent/builder.go`, `RunBuilder`, skill branch (lines 314-348): `launchClaude([]string{"--dangerously-skip-permissions", message}, nil)` and then `return`. The process holder is `nil`, so no handler can reach the agent.
- `internal/agent/builder.go` line 358: `// Non-interactive modes: manage SIGINT, and SIGTERM during a build.` The `signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)` setup comes after the skill branch has already returned, so it never applies to a skill run.
- `internal/agent/builder.go`, skill branch: it prints `Builder agent completed skill work` whenever the agent exits 0. Nothing tracks whether a signal interrupted the run. `--once` refuses to report an interrupted build as a success (`exit-when-done-flag`).
- `specs/layered-skill-discovery/assertions/builder-supports-skills.md`: says only "Claude is launched once with the skill-enriched activation message, then exits". It says nothing about signals.
- `specs/builder-cli-flags/builder-cli-flags.md`, overview: "SIGTERM during a build or a session stops the agent, skips the commit step, and exits". The assertions it cites cover the loops and `--once` only.
- `specs/builder-cli-flags/assertions/builder-sigterm-during-build.md`: covers continuous `spekk builder` and `spekk builder --once`, not a skill run.

## Impact

An operator or a supervisor that stops `spekk builder <skill>` with SIGTERM gets a builder agent that runs on unattended with full permissions, while the command looks stopped. The specs give the builder no basis to fix this, and no test pins either behavior.

## Recommendation

State the intended result. The remedy commit adds an assertion, `builder-skill-run-signals`, saying that a skill run handles signals like `spekk builder --once`: it forwards SIGTERM and SIGINT to the agent, waits, and exits 1 without printing a success message. A further signal after the second SIGINT, or after SIGTERM, exits at once with status 128 plus the signal number. If the current behavior of exiting at once is the intent, edit the assertion to say so and to state that the agent may be left running.