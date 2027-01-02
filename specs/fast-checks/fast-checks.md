---
id: fast-checks
created: 2027-01-02T18:10:00Z
priority: 1
---

# Fast Checks: The Tests That Gate a Change Fit the Change

## Problem

A spekk loop runs its checks many times: once for each assertion, again in the review, and again in CI. The builder prompt orders all tests for each assertion, and the review skill orders the full suite before the push. That is right while the suite is small. When the suite grows, each round waits for it, and a check of an hour stops all work several times a day.

No prompt gives a limit for the time of a check, says what to do when it is passed, or says which tests fit a change.

## Change

The rule is stated in few words, marked as important, in each text that an agent reads while it plans, builds and reviews. The full text is on one page, `docs/fast-checks.md`, and the other texts point to it.

1. The check that gates a change takes about two minutes at most. It is measured. A slower check is a fault to repair before the next feature.
2. In an iteration, the tests of the changed assertions and of the changed code run. When it is not clear what a change touches, the wider group runs.
3. Full suites and long simulations run apart and block nothing: on a schedule, or in the background after a merge. A red full run is the first task when it shows, and it names the commits since the last green run.
4. Checks of security, authorization, data loss and migrations run before the release when the change touches them.
5. A slow test is made fast by its cause, never by a skipped assertion or a longer limit.
6. A new test earns its time. The reviewer asks what it adds and what it costs.

This repository follows its own rule: its full suite stays below two minutes on a developer machine, also in a clone that has many branches.

## Temptations rejected

- **No new command.** An agent finds the tests of a change with `git diff` and the `**Tests:**` lines. A command for it is a separate decision.
- **No new frontmatter field and no validator rule.** The `**Tests:**` line stays free prose.
- **No second full copy of the rule.** A prompt holds the short form, and the page holds the reasons and the examples.
- **No change to a CI workflow.** The full suite of this repository fits in the limit, so it stays the check.
