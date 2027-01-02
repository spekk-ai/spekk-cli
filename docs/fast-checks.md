---
icon: lucide/timer
---

# Fast checks

**This rule is very important to work with spekk.** A spekk loop runs its checks again and again: for each assertion, in the review, and in CI. A slow check is paid each time, and all work waits for it. So the check that gates a change must be fast, and the tests in it must fit the change.

The [builder prompt](cli-reference.md#spekk-builder), the [review skill](coach-skills.md#review) and the `spekk-dev-loop` skill give this rule in a short form. This page is the full text.

## The rule

1. **The check that gates a change takes about two minutes at most.** Measure it, and write the time down. A slower check is a fault. Repair it before the next feature.
2. **In an iteration, run the tests that fit the change:** the tests of the assertions that you changed, and the tests of the code that the change touches. When it is not clear what a change touches, run the wider group.
3. **Full suites and long simulations run apart and block nothing.** Run them on a schedule, or in the background after a merge. The next work starts at once. A red full run is the first task when it shows, and it names the commits since the last green run.
4. **Checks of a concrete risk stay before the release.** When a change touches security, authorization, data loss or a migration, the checks of that risk run before the release, also when they are slow.
5. **Make a slow test fast by its cause:** shared set-up, parallel runs, fewer cases that prove the same. Never skip an assertion, and never raise a time limit, to get a green check.
6. **A new test must earn its time.** The reviewer asks what it adds and what it costs.

A suite that fits in two minutes needs no selection before the push: run all of it. Selection is for a suite that has grown past the limit, and for the short runs inside an iteration.

## Find the tests of a change

List the files that the change touches, and the assertions that name one of them:

```bash
BASE=$(git merge-base main HEAD)
git diff --name-only "$BASE"                        # the changed files, committed or not
git diff --name-only "$BASE" -- 'specs/*/assertions/*.md'    # the changed assertions
grep -rlF 'internal/list/limit_test.go' specs       # the assertions that name a test file
```

`git diff` does not list a new file before `git add`.

Then run three groups:

- **The tests of the changed assertions.** Read the `**Tests:**` line of each one. It names the test files, and often the test functions.
- **The tests of the changed code.** In most projects these are the tests beside the code: the same package, module or app.
- **The wider group, when the change reaches further.** A shared helper, a schema, a public interface, a build file or a dependency is used in many places. Run the tests of each part that uses it. When you cannot tell which parts use it, run one level wider than you think you need.

An assertion can have no `**Tests:**` line, because a person or a live check proves it, or because nobody wrote the line. Run the tests of the code that it describes. When a test proves the assertion, add the line.

The selected tests are a gate like the full suite was: a test that fails blocks `done`.

## Run the full suite apart

Selection can miss a fault. The full run finds it later, at a time when no work waits. Put the full suite in its own CI job, on a schedule or on a push to the default branch, and do not make it a required check of a pull request.

When the full run is red, the repair is the first task. Make the run print the commits since the last green one, because the fault is in one of them:

```yaml
name: Full suite

on:
  schedule:
    - cron: '0 3 * * *'
  workflow_dispatch:

permissions:
  actions: read
  contents: read

jobs:
  full:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
        with:
          fetch-depth: 0

      - name: Run all tests
        run: make test-all        # the command of your project

      - name: Name the commits since the last green run
        if: failure()
        env:
          GH_TOKEN: ${{ github.token }}
        run: |
          green=$(gh run list --workflow "$GITHUB_WORKFLOW" --branch "$GITHUB_REF_NAME" --status success --limit 1 --json headSha --jq '.[0].headSha // empty')
          if [ -n "$green" ]; then
            git log --oneline "$green..HEAD"
          else
            echo "No green run yet. The last 20 commits:"
            git log --oneline -20
          fi
```

An agent does not wait for this run at the end of its work. The next session looks at the last result before it starts a feature.

## Make a slow test fast

Measure first. Most of the time is usually in a few tests, and most of their time is usually in one cause.

| Cause | Repair |
|---|---|
| Each test builds the same binary, database or fixture | Build it one time and share it |
| Tests wait for each other, but do not share state | Run them in parallel |
| Many cases prove the same behavior | Keep the cases that can fail for a different reason |
| A test waits for a fixed time | Wait for the event, not for the clock |
| A test reads the machine that it runs on (a clone, a home directory, a network) | Give it a small fixture of its own |
| The code under test is slow | Repair the code. The users wait for it too |

A longer time limit, a skipped assertion or a test that is switched off makes the check green and hides the fault. None of them is a repair.

## Does a new test earn its time?

The reviewer asks two questions about each new test:

- **What does it add?** Name a fault that this test finds and that no other test finds. If there is none, delete the test.
- **What does it cost?** Look at its time, and multiply it by the number of runs in a day. A test of ten seconds that guards against data loss can be worth it. A test of ten seconds that repeats a unit test is not.
