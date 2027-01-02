---
id: observer-subcommand-argument-errors-exit
parent: observer-agent
created: 2027-01-02T20:00:00Z
priority: 1
status: not_started
---

# `spekk observer announce` and `spekk observer digest` with an argument error exit with status 1

`observer-argument-errors-exit` stops a scan and a skill run when the shared parser reports an argument error. The Go subcommands `announce` and `digest` use the same parser, but they drop its error and run. `announce` has no preview flag, so `spekk observer announce --dry-run` opens a real conversation and pushes the `announced:` flip, which cannot be undone. `scan-check` and `install-cron` already refuse these errors. All observer subcommands must agree.

## Success Criteria

- When the shared parser reports an argument error for `spekk observer announce` or `spekk observer digest`, the command prints `Error: <the error>` to stderr and exits with status 1. This holds for an unknown argument (including the `--flag=value` form and a positional argument such as `spekk observer digest extra`) and for a flag given twice when the parser reports it.
- On that error, `announce` does not run `git fetch`, opens no conversation, writes no spool file, and commits or pushes nothing. `digest` prints no digest.
- `--help` and `-h` still print the help of each subcommand and exit with status 0.
- `spekk observer digest --json` and `spekk observer announce` without arguments behave as before.
- The help text of each subcommand and `docs/cli-reference.md` say that an argument error stops the command.
