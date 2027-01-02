---
id: review-asks-what-a-test-costs
parent: fast-checks
created: 2027-01-02T18:12:00Z
priority: 1
status: not_started
depends-on: fast-checks-page
---

# The Review Skill Asks What a Test Adds and What It Costs

**Tests:** embedded_test.go (`TestShippedPromptsKeepChecksFast`)

## Success Criteria

- Lens 2 of `review-skill.md` asks, for each new test, what it adds and how long it takes. A slow test is made fast by its cause, and a test that does not earn its time is deleted.
- The skill keeps exactly six lenses in the order that `review-skill-markdown-exists` states.
- `## Validation` asks for the tests that fit the change, and the wider group when that is not clear. It does not ask for the full suite.
- `## Validation` asks for the checks of security, authorization, data loss and migrations when the diff touches them.
- The report names the check that ran and its time, and says so when it took more than two minutes.
- The entry in `docs/coach-skills.md` says the same as the skill.
