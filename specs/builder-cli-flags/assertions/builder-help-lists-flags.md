---
id: builder-help-lists-flags
parent: builder-cli-flags
created: 2026-12-23T12:00:00Z
priority: 2
status: done
---

# `spekk builder --help` lists every builder flag

`spekk builder --help` is where the unknown-skill error sends a user (`builder-unknown-skill-exits`). The help must show the flags of this spec, so that a user can find `--dry-run` and `--once` there.

## Success Criteria

- The OPTIONS section of `spekk builder --help` lists `--once`, `--exit-when-done`, `--dry-run`, `--spec <id>`, `--assertion <id>`, `--confirm`, `--interactive` and `--help`, each with its short form when it has one (`-d`, `-s`, `-c`, `-i`, `-h`) and one line that says what it does.
- The help also states that a skill run honors only `--once` and `--dry-run` (`builder-skill-run-flags`).
- The list of available builder skills and the examples stay as before, and one more example shows `--dry-run`.
- A test fails when a flag in `BuilderFlags` is missing from the help output.

**Tests:** internal/agent/builder_test.go (TestBuilderHelpListsEveryFlag for the flags; internal/agent/launcher_test.go, TestBuildHelpText_BuilderWithReviewSkill, for the skill list)
