---
id: builder-start-error-exits
parent: builder-cli-flags
created: 2026-12-12T01:00:00Z
priority: 1
status: not_started
---

# A builder that cannot start its agent exits with status 1

When the builder agent cannot start, `spekk builder` (with or without `--once`) and `spekk loop builder` print the start error and exit with status 1. This applies to every start failure, not only a `claude` that is not on PATH. A retry loop would hide a failure that is almost never transient, and a supervisor could not see it.

## Success Criteria

- When the agent cannot start (for example, the `claude` file on PATH is not a valid program, or its interpreter is not executable), continuous `spekk builder` prints `Build failed: ` and the start error, and exits with status 1. It does not print `Continuing to next assertion...` and does not start the agent again.
- `spekk builder --once` does the same: it prints `Build failed: ` and the start error, and exits with status 1.
- `spekk loop builder` prints `Builder agent failed: ` and the start error, and exits with status 1. It does not run its commit step: it does not print `Committing changes...`, and the repository has no new commit.
- When `claude` is not on PATH, each command prints the not-found message and exits with status 1, as before.
- An agent that starts and then exits with a non-zero status is not a start failure. Continuous `spekk builder` prints `Build did not succeed.` and continues, and `spekk loop builder` prints `Builder agent exited with error`, runs its commit step, and continues, as before.
- Ctrl+C and SIGTERM keep their behavior and messages (`exit-when-done-flag`, `builder-sigterm-during-build`, `loop-sigterm-during-build`).

**Tests:** cmd/spekk/builder_loop_exit_test.go (TestBuildersExitWhenAgentCannotStart, TestOnceBuilderLaunchErrorExits1, TestBuilderLoopExitWhenDone)
