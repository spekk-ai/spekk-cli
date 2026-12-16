---
slug: once-builder-sigterm-during-build-unspecified
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-16T12:00:00Z
announced: 2026-12-16T20:03:43Z
affected:
  - internal/agent/builder.go
  - specs/builder-cli-flags/assertions/builder-sigterm-during-build.md
  - specs/builder-cli-flags/builder-cli-flags.md
---

# No spec says what `spekk builder --once` does on SIGTERM during a build

## Issue Description

The specs say what each continuous builder loop and the coach loop do when SIGTERM arrives while their agent runs: they forward SIGTERM to the agent, wait for it to exit, and then exit. For `spekk builder --once`, the specs only say that it "behaves as before". No spec says what "before" is, so two different results both satisfy the specs.

1. **Exit at once (the current code).** `spekk builder --once` does not handle SIGTERM, so the Go runtime ends the process at once. The `claude` builder agent, started with `--dangerously-skip-permissions`, is not signalled. When SIGTERM reaches only the builder process (for example, `kill -TERM <pid>`, or a supervisor or `timeout` that stops it), the agent keeps running as an orphan and goes on editing the repository after the command has exited. The supervisor sees the exit status of a signal kill, not the result of the build.
2. **Forward and wait (what the continuous commands do).** The command sends SIGTERM to the agent, waits for it to exit, and exits with a stated status. A second signal exits at once with status 128 plus the signal number.

`--once` is the mode that a supervisor or a scheduled job is most likely to run, so this is where an orphaned agent is most likely to happen.

## Evidence

- `internal/agent/builder.go`, `RunBuilder` (lines 364-368): `signal.Notify(sigCh, syscall.SIGINT)`, then `if !cfg.Once { signal.Notify(sigCh, syscall.SIGTERM) }`. With `--once`, SIGTERM is never caught, so the forwarding path in the handler (`stop.handle(sig, false)`, "Stopping the builder agent and waiting for it to exit...") never runs.
- `internal/agent/builder.go`, `launchClaude` (line 248): the agent is started with `exec.Command` and no parent-death signal, so it outlives the parent.
- `specs/builder-cli-flags/assertions/builder-sigterm-during-build.md`: the title and criteria cover "continuous `spekk builder` (no `--once`)", and the last criterion says "SIGTERM when no builder agent runs, and `spekk builder --once`, behave as before."
- `specs/builder-cli-flags/builder-cli-flags.md`, overview: "SIGTERM during a build or a session stops the agent, skips the commit step, and exits", citing `loop-sigterm-during-build`, `builder-sigterm-during-build`, `coach-loop-sigterm-during-session`. This sentence reads as if it covers every builder command, but none of the cited assertions covers `--once`.
- `cmd/spekk/builder_loop_exit_test.go`: no test sends SIGTERM to `spekk builder --once`.

## Impact

An operator who stops a `--once` build with SIGTERM believes the build has stopped, but an agent with all permissions keeps changing the repository. A builder or a reviewer cannot tell from the specs whether this is intended, so the code can change either way without a failing assertion.

## Recommendation

State the intended result. The remedy commit on this branch proposes one in `builder-sigterm-during-build`: with `--once`, SIGTERM during a build goes to the agent, the command waits for the agent, and exits with status 1 (the build did not succeed, as with an interrupted `--once` build); a second SIGINT or SIGTERM exits at once with status 128 plus the signal number. The assertion goes to `failed` so the builder picks it up. If the current exit-at-once behavior is what you want instead, change the criterion to say so, and say that the agent outlives the command.