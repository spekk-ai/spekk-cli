---
id: exit-when-done-flag
parent: builder-cli-flags
created: 2026-10-28T02:06:00Z
priority: 1
status: done
branch: observer/builder-counts-interrupted-build
---

# Continuous Builder Loops Exit When Requested

## Description

An operator can run `spekk builder --exit-when-done` or `spekk loop builder --exit-when-done` to finish a finite queue. Both commands continue to wait for new work by default.

## Success Criteria

- With `--exit-when-done`, either command exits with status 0 when `spekk next` reports `complete`, including when no work exists at startup or after the last successful build.
- Without the flag, either command keeps polling after `complete`; `none_eligible` still waits with or without the flag.
- Each continuous command reports one completion-count line on exit after completion, on Ctrl+C, and once if it starts with no work; the count includes successful builds in this run, not failed builds. The count is safe to read from the signal handler.
- `spekk builder --once` keeps the message `No assertions to work on.` when no work exists.
- During an active build, Ctrl+C reaches the child, and the parent waits for the child. An interrupted `--once` build exits with status 1 and prints `Builder agent was interrupted`, whatever the exit status of the agent. An agent that handles Ctrl+C and then exits 0 does not make a `--once` build succeed, and the command does not print `Builder agent completed work`. After one Ctrl+C, a continuous builder loop keeps running after the child exits. A second Ctrl+C stops it after that build (`second-interrupt-stops-builder-loop`).
- After a Ctrl+C interrupts a build in `spekk loop builder`, the loop runs its commit step for that build (`git add .`, then a commit with the message `Complete <id>`), and then asks `spekk next` for work again. The interrupted build does not count toward the completion count. SIGTERM during a build skips the commit step instead (`loop-sigterm-during-build`).
- In both continuous commands, `spekk builder` and `spekk loop builder`, a build that Ctrl+C interrupted does not count toward the completion count, whatever the exit status of the agent. An agent that handles Ctrl+C and then exits 0 does not make the build count.

**Tests:** cmd/spekk/builder_loop_exit_test.go (`TestOnceBuilderReportsInterruptedBuild` for an interrupted `--once` build whose agent exits 0 or 130; `TestOnceBuilderUninterruptedBuildExitCodes` for a `--once` build that no signal interrupts, whose agent exits 0 or 1)
