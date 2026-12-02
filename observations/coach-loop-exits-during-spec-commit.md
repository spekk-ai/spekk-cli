---
slug: coach-loop-exits-during-spec-commit
type: missing_capability
severity: medium
status: resolved
created: 2026-12-02T20:01:33Z
announced: 2026-12-02T20:02:41Z
affected:
  - internal/agent/loop.go
  - specs/builder-cli-flags/assertions/coach-loop-sigterm-during-session.md
  - specs/builder-cli-flags/assertions/loop-interrupt-waits-for-git.md
---

# The coach loop exits while its spec commit step still writes to the repository

## Issue Description

`spekk loop builder` now waits for its git children before it exits on a signal (`loop-interrupt-waits-for-git`), so it never leaves a child process writing to the repository. `spekk loop coach` has the same kind of commit step (`git status`, `git add specs/`, `git commit`) after every session, but no spec gives it that guarantee. The new `coach-loop-sigterm-during-session` assertion states the opposite: SIGINT, and SIGTERM when no coach agent runs, make the loop "exit at once with status 0". The code does that. A signal during the spec commit step makes the loop exit while `git add` or `git commit` still runs as an orphan.

## Evidence

- `internal/agent/loop.go`, `RunCoachLoop`: the signal goroutine calls `os.Exit(0)` for any SIGINT, and for SIGTERM when `stop.handle` reports no running agent. Nothing holds it off while `gitStageSpecsAndCommit` runs. `RunBuilderLoop` takes the `steps` mutex around `gitStageAndCommit` and `spekk next`, and its exit path (`exitAfterSteps`) locks `steps` first.
- `specs/builder-cli-flags/assertions/loop-interrupt-waits-for-git.md`: the guarantee covers only `spekk loop builder`: "the loop does not leave a child process that writes to the repository".
- `specs/builder-cli-flags/assertions/coach-loop-sigterm-during-session.md`, last criterion: "SIGINT, and SIGTERM when no coach agent runs, behave as before: the loop exits at once with status 0."

## Impact

A supervisor that stops `spekk loop coach` with SIGTERM between sessions can stop it during the commit step. The loop reports a clean exit (status 0) while git still writes. The next process to touch the repository can then fail on `.git/index.lock`, or find staged spec changes with no commit. This is the failure `loop-interrupt-waits-for-git` fixed for the builder loop, and it remains in the coach loop.

## Recommendation

State that `spekk loop coach` waits for its spec commit step before it exits on SIGINT or SIGTERM, with the same second-signal escape as the builder loop. The remedy commit adds the assertion `coach-loop-interrupt-waits-for-git` for that criterion, and narrows "exits at once" in `coach-loop-sigterm-during-session` to the cases where no child runs. A person should confirm that this is the intended behavior before the builder implements it.