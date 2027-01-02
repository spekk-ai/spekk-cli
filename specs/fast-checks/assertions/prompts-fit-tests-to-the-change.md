---
id: prompts-fit-tests-to-the-change
parent: fast-checks
created: 2027-01-02T18:11:00Z
priority: 1
status: not_started
depends-on: fast-checks-page
---

# The Shipped Prompts Ask for the Tests That Fit the Change

**Tests:** embedded_test.go (`TestShippedPromptsKeepChecksFast`)

## Success Criteria

- `builder.prompt.md` has a section, marked as important, before the steps that run tests. It states the six rules in one list and links to the page.
- No step of `builder.prompt.md` orders all tests. Each step that runs tests asks for the tests of the assertion and of the code that the change touches, and the wider group when that is not clear. The steps for `in_progress` and `failed`, the Validate step, the pull request template and the command lists agree with this.
- A test that fails among the tests that ran still blocks `done`. The selection does not weaken that gate.
- `spekk-dev-loop-skill.md` states the limit, the selection and the separate full run in its build phase, marked as important.
- `coach.prompt.md` tells the coach to write success criteria that a fast test can prove, and to give a long simulation a place outside the check that gates the change.
- `property-tests-skill.md` keeps its rule that property tests run after a merge, on a schedule, and on demand.
- A test reads the embedded files, and fails when a prompt loses the limit, the selection rule, the wider group or the separate full run, or gets back an order to run all tests.
