---
id: second-interrupt-stops-builder-loop
parent: builder-cli-flags
created: 2026-12-12T23:40:00Z
priority: 1
status: done
---

# A second Ctrl+C stops a continuous builder loop after the current build

An operator can stop continuous `spekk builder` or `spekk loop builder` from the terminal while work remains. The first Ctrl+C during a build interrupts only that build (`exit-when-done-flag`). A second Ctrl+C before the interrupted agent exits stops the loop after that build.

## Success Criteria

- When a second SIGINT reaches the command while the interrupted builder agent still runs, the command waits for the agent to exit. `spekk loop builder` then runs its commit step for that build. The command starts no other build, prints the completion-count line, and exits with status 0. The interrupted build does not count.
- A SIGINT during the commit step of `spekk loop builder` makes the loop exit after the commit step, as `loop-interrupt-waits-for-git` says.
- After the second SIGINT, a further SIGINT or SIGTERM exits the command at once with status 128 plus the signal number.
- One SIGINT during a build still lets the loop continue to the next build. SIGTERM, `spekk builder --interactive`, and a builder agent that cannot start behave as before.
- `spekk builder --once` has a way out too. A second SIGINT during its build still reaches the builder agent, and the command waits for the agent and exits with status 1 (`exit-when-done-flag`). After that second SIGINT, a further SIGINT or SIGTERM exits the command at once with status 128 plus the signal number. Ctrl+C alone always ends `--once` by the third press.
- The start-up hint of both commands says that Ctrl+C interrupts the current build and that a second Ctrl+C stops after that build. It does not say that one Ctrl+C exits. `docs/cli-reference.md` says the same.

**Tests:** cmd/spekk/builder_loop_exit_test.go (TestBuildersStopAfterBuildOnSecondInterrupt for two SIGINTs in `spekk builder` and `spekk loop builder`; TestOnceBuilderSignalsDuringBuild for `spekk builder --once`: two SIGINTs, a third SIGINT, SIGTERM after the second SIGINT, and SIGTERM after one SIGINT; TestLoopBuilderWaitsForInterruptedChild and TestBuildersDoNotCountInterruptedChildThatExitsZero for one SIGINT)
