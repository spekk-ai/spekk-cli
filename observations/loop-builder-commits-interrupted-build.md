---
slug: loop-builder-commits-interrupted-build
type: underspecified_spec
severity: medium
status: resolved
created: 2026-12-03T12:00:00Z
announced: 2026-12-03T20:11:03Z
affected:
  - internal/agent/loop.go
  - specs/builder-cli-flags/assertions/exit-when-done-flag.md
  - specs/builder-cli-flags/assertions/loop-sigterm-during-build.md
  - cmd/spekk/builder_loop_exit_test.go
---

# No Spec Says Whether `spekk loop builder` Commits a Build That Ctrl+C Interrupted

## Issue Description

The `builder-cli-flags` assertions now cover both signals during an active build, but only one of them says what happens to the interrupted agent's work:

- SIGTERM during a build: the loop "does not run the commit step" (`loop-sigterm-during-build`). The CLI reference says the same: it "does not commit its work".
- SIGINT (Ctrl+C) during a build: "A continuous builder loop keeps running after the child exits" (`exit-when-done-flag`). No criterion says whether the commit step runs for the interrupted build first.

Both of these implementations meet every current criterion:

1. **Commit the interrupted work (the current code).** After the interrupted agent exits, the loop runs `git add .` and commits whatever the agent left half-done, with the message `Complete <id>`, and then starts the next iteration.
2. **Discard nothing, commit nothing.** The loop skips the commit step for the interrupted build, as it does for SIGTERM, and goes back to `spekk next`. The partial changes remain uncommitted in the working tree.

Someone reading the history sees a real difference. With (1), a person who pressed Ctrl+C to stop a build they did not want finds a commit called `Complete <id>` on their branch, holding partial work for an assertion that is not complete. With (2), nothing lands, and the next build starts from a dirty tree. The decision exists today only in a test assertion. No spec states it.

## Evidence

- `internal/agent/loop.go:183-186`: on SIGINT while an agent runs, the handler forwards the signal and `continue`s. It does not stop the loop.
- `internal/agent/loop.go:280-284`: only a stop (SIGTERM) skips the rest of the iteration. A SIGINT-interrupted build falls through.
- `internal/agent/loop.go:294-297`: the commit step runs `gitStageAndCommit("Complete <id>\n\n<title>")` whether the build succeeded, failed, or was interrupted.
- `cmd/spekk/builder_loop_exit_test.go:214-217` (`TestLoopBuilderWaitsForInterruptedChild`): the test fails with "commit step did not run after the child exited" unless the interrupted child's `result.txt` is committed. This test is the only place that states the behavior.
- `specs/builder-cli-flags/assertions/exit-when-done-flag.md`, last criterion: it says nothing about committing after the interrupt.
- `specs/builder-cli-flags/assertions/loop-sigterm-during-build.md`, second criterion: the SIGTERM case explicitly skips the commit step, so the two signals now differ in a way that no spec explains.

## Impact

A builder or refactor can switch from (1) to (2), or back, and still meet every spec. The only guard is a test that a person might rewrite as "incidental". Operators cannot tell from the specs or the CLI reference whether Ctrl+C during a build puts partial work into history under a misleading `Complete` message.

## Recommendation

State the intended result in `exit-when-done-flag`. The remedy commit records the current tested behavior: after a Ctrl+C-interrupted build, the loop runs its commit step before the next iteration, and the interrupted build is not counted as completed. If a person prefers option (2), or a commit message that says the build was interrupted, they should edit the criterion before they merge and flip the assertion to `failed` so the builder implements it.