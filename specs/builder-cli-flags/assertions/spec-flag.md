---
id: spec-flag
parent: builder-cli-flags
created: 2026-02-21T12:00:00Z
priority: 1
status: done
---

# --spec Flag Filters to Specific Spec

## Description

The `--spec <id>` flag limits the builder to work only on assertions within the specified spec.

## Success Criteria

- `spekk builder --spec auth` only considers assertions under `specs/auth/`
- Respects priority ordering within that spec
- Combines with other flags:
  - `--spec auth` with no other flag builds all assertions in auth spec
  - `--spec auth --dry-run` previews next assertion in auth spec
- Shows error if spec ID doesn't exist: it prints an error that names the ID, starts no agent and no `spekk next` loop, and exits with status 1, also with `--dry-run` and `--interactive`. When the spec tree cannot be read, no ID can be checked: the command prints the cause and continues as without the check
- Ctrl+C during the ID check prints `Received SIGINT. Exiting gracefully...`, starts no agent, and exits with status 0, also with `--interactive` and for `--assertion`

**Tests:** cmd/spekk/agent_wrong_argument_test.go (TestWrongArgumentStartsNoAgent/builder_unknown_spec* for an ID that does not exist; builder_known_spec for an ID that exists; TestBuilderKnownSpecKeepsWaiting for a complete spec and for a spec tree that cannot be read), cmd/spekk/builder_loop_exit_test.go (TestBuilderInterruptDuringIDCheck for Ctrl+C)
