package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A wrong name, flag or ID on spekk builder, spekk observer or spekk coach
// names the wrong word, exits 1 and starts no agent. It must not start a
// wider run than the user asked for. Beside each error, the valid call must
// still start the agent. The time limit stops a run that falls back to the
// builder loop, which has no end.
func TestWrongArgumentStartsNoAgent(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	for _, tc := range []struct {
		name     string
		args     []string
		line     string
		launches bool
		exit     int
	}{
		// builder-argument-errors-exit
		{"builder unknown flag", []string{"builder", "--onse"}, `unknown argument "--onse"`, false, 1},
		{"builder flag=value", []string{"builder", "--once", "--spec=sample"}, `unknown argument "--spec=sample"`, false, 1},
		{"builder spec with no value", []string{"builder", "--once", "--spec"}, "--spec requires a value", false, 1},
		{"builder repeated spec", []string{"builder", "--once", "--spec", "sample", "-s", "sample"}, "-s must be supplied only once", false, 1},
		{"builder unknown flag dry run", []string{"builder", "--onse", "--dry-run"}, `unknown argument "--onse"`, false, 1},
		{"builder unknown flag interactive", []string{"builder", "--interactive", "--onse"}, `unknown argument "--onse"`, false, 1},
		{"builder unknown flag on a skill run", []string{"builder", "signal-check", "--onse"}, `unknown argument "--onse"`, false, 1},
		{"builder second positional argument", []string{"builder", "signal-check", "extra"}, `unknown argument "extra"`, false, 1},
		// A script with an unset variable gives an empty name.
		{"builder empty name", []string{"builder", "", "--once"}, `no builder skill has the name ""`, false, 1},
		{"builder help with an unknown flag", []string{"builder", "--onse", "--help"}, "AVAILABLE SKILLS:", false, 0},
		{"builder skill after a flag value", []string{"builder", "--spec", "signal-check", "signal-check"}, "Builder agent completed skill work", true, 0},

		// spec-flag and assertion-flag
		{"builder unknown spec", []string{"builder", "--spec", "smaple"}, `no spec has the ID "smaple"`, false, 1},
		{"builder unknown spec dry run", []string{"builder", "--spec", "smaple", "--dry-run"}, `no spec has the ID "smaple"`, false, 1},
		{"builder unknown assertion", []string{"builder", "--assertion", "wrok"}, `no assertion has the ID "wrok"`, false, 1},
		{"builder unknown assertion interactive", []string{"builder", "--assertion", "wrok", "--interactive"}, `no assertion has the ID "wrok"`, false, 1},
		{"builder unknown spec beside a known assertion", []string{"builder", "--once", "--spec", "smaple", "--assertion", "work"}, `no spec has the ID "smaple"`, false, 1},
		{"builder known spec", []string{"builder", "--once", "--spec", "sample"}, "Builder agent completed work", true, 0},
		{"builder known assertion", []string{"builder", "--once", "--assertion", "work"}, "Builder agent completed work", true, 0},

		// observer-unknown-skill-exits
		{"observer unknown skill", []string{"observer", "prnue"}, `no observer skill has the name "prnue"`, false, 1},
		{"observer unknown skill headless", []string{"observer", "--headless", "--quiet", "prnue"}, `no observer skill has the name "prnue"`, false, 1},
		{"observer skill", []string{"observer", "prune", "--quiet"}, "Launching Observer Agent with skill: prune", true, 0},
		{"observer with no name", []string{"observer", "--quiet"}, "Launching Observer Agent with Claude Code", true, 0},
		{"observer subcommand", []string{"observer", "digest", "--json"}, "[]", false, 0},

		// coach-unknown-skill-exits
		{"coach unknown skill", []string{"coach", "meetng", "notes.txt"}, `no coach skill has the name "meetng"`, false, 1},
		{"coach skill with a transcript", []string{"coach", "meeting", "notes.txt"}, "", true, 0},
		{"coach with no name", []string{"coach"}, "", true, 0},
		{"coach help", []string{"coach", "help"}, "AVAILABLE SKILLS:", false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := builderLoopFixture(t, true)
			if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("transcript-line\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			fakeDir := t.TempDir()
			marker := filepath.Join(fakeDir, "launched")
			fake := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + marker + "'\n"
			if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
				t.Fatal(err)
			}
			out, err := runBuilderLoopCommandWithPath(bin, dir, tc.args, 5*time.Second, fakeDir)
			exit := 0
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				exit = exitErr.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			message, err := os.ReadFile(marker)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if launched := err == nil; exit != tc.exit || launched != tc.launches || !strings.Contains(out, tc.line) {
				t.Fatalf("must exit %d (got %d), start the agent: %t (got %t), and print %q:\n%s", tc.exit, exit, tc.launches, launched, tc.line, out)
			}
			// The error for a wrong name lists the names that do resolve.
			for agent, skill := range map[string]string{"observer": "prune", "coach": "meeting"} {
				if tc.exit == 1 && tc.args[0] == agent && !strings.Contains(out, skill) {
					t.Fatalf("must list the available %s skills:\n%s", agent, out)
				}
			}
			if tc.args[0] == "coach" && len(tc.args) == 3 && tc.launches && !strings.Contains(string(message), "transcript-line") {
				t.Fatalf("the agent must receive the transcript:\n%s", message)
			}
		})
	}
}

// An ID that exists keeps the continuous loop: it waits for new work when the
// spec is complete, and retries when the spec tree cannot be read, because
// then no ID can be checked.
func TestBuilderKnownSpecKeepsWaiting(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	for _, tc := range []struct {
		name     string
		broken   bool
		waitText string
	}{
		{"complete spec", false, "Waiting for new work"},
		{"unreadable spec tree", true, "Parser error (transient)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := builderLoopFixture(t, false)
			if tc.broken {
				// A spec outside a folder stops the parse of the whole tree.
				if err := os.WriteFile(filepath.Join(dir, "specs", "flat.md"), []byte("---\nid: flat\n---\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			out, err := interruptWaitingBuilderLoop(bin, dir, []string{"builder", "--spec", "sample"}, tc.waitText, "")
			if err != nil || !strings.Contains(out, tc.waitText) {
				t.Fatalf("must keep the loop until Ctrl+C: %v\n%s", err, out)
			}
			if warned := strings.Contains(out, "Cannot check the --spec and --assertion IDs"); warned != tc.broken {
				t.Fatalf("must say that it cannot check the ID only when the tree is unreadable:\n%s", out)
			}
		})
	}
}
