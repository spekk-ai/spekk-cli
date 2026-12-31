---
id: assertion-flag
parent: builder-cli-flags
created: 2026-02-21T12:00:00Z
priority: 1
status: done
---

# --assertion Flag Targets Specific Assertion

## Description

The `--assertion <id>` flag tells the builder to work on exactly that assertion, bypassing the priority queue.

## Success Criteria

- `spekk builder --assertion login-button` builds only that assertion
- Ignores priority ordering - builds it regardless of priority
- Works even if assertion status is `done` (allows re-running)
- Shows error if assertion ID doesn't exist: it prints an error that names the ID, starts no agent and no `spekk next` loop, and exits with status 1, also with `--dry-run` and `--interactive`. When the spec tree cannot be read, no ID can be checked: the command prints the cause and continues as without the check
- Exits after building (single assertion, no loop), with the exit status that `--once` gives, also without `--once` and with `--exit-when-done`

**Tests:** cmd/spekk/agent_wrong_argument_test.go (TestWrongArgumentStartsNoAgent/builder_unknown_assertion* for an ID that does not exist; builder_known_assertion for an ID that exists). cmd/spekk/builder_loop_exit_test.go (TestBuilderAssertionBuildsOnce for one build and its exit status; TestBuilderInterruptDuringIDCheck for Ctrl+C during the ID check)
