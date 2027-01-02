---
id: fast-checks-page
parent: fast-checks
created: 2027-01-02T18:10:00Z
priority: 1
status: not_started
---

# One Docs Page Holds the Full Text of the Fast Checks Rule

## Success Criteria

- `docs/fast-checks.md` states the six rules of the parent spec, each with its reason or the action that it asks for.
- The page marks the rule as very important in its first paragraph.
- The page shows, with commands, how to find the tests of a change from `git diff` and the `**Tests:**` lines, and what to do for an assertion that has no `**Tests:**` line.
- The page shows how a full run that fails can print the commits since the last green run, and that the first full run, which has no green run before it, still reports.
- The page says that a suite that fits in the limit needs no selection before the push.
- `zensical.toml` lists the page, and `README.md`, `docs/concepts.md`, `docs/cli-reference.md` and `docs/ci.md` link to it.
- No text in `docs/`, `README.md`, `AGENTS.md` or `CONTRIBUTING.md` orders a full test run for each assertion.
