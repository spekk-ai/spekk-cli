---
id: own-suite-stays-fast
parent: fast-checks
created: 2027-01-02T18:13:00Z
priority: 2
status: not_started
---

# The Test Suite of This Repository Stays Below Two Minutes

## Description

The tests of `internal/index` build an index, and an index build reads the observations of each visible `observer/*` branch of the repository that holds the working directory. The tests ran in the source tree, so they read the branches of the developer's clone: two git processes for each observation on each branch. A clone with about 120 refs needed minutes, and a CI clone with one branch did not show it. The tests of `cmd/spekk` built the same binary again in each test.

## Success Criteria

- The tests of `internal/index` run outside a git repository, unless a test makes a repository of its own. The number of branches in the developer's clone does not change their time.
- The tests of `cmd/spekk` that run the built command share one build for each test run.
- `go test ./... -count=1` takes less than two minutes on a machine with two cores, with the build cache filled.
- No test is skipped, no assertion is removed, and no time limit is raised for this.
- `AGENTS.md` and `CONTRIBUTING.md` give the command for one package, say when the full suite runs, and name the limit.

**Tests:** internal/index/main_test.go (`TestMain` stops the run when the working directory is in a git repository)
