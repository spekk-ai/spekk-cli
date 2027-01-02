package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestBuilderLoopExitWhenDone(t *testing.T) {
	bin := buildBuilderLoopCLI(t)

	for _, command := range [][]string{{"builder"}, {"loop", "builder"}} {
		name := strings.Join(command, " ")
		t.Run(name, func(t *testing.T) {
			empty := builderLoopFixture(t, false)
			args := append(append([]string{}, command...), "--exit-when-done")
			out, err := runBuilderLoopCommand(bin, empty, args, 3*time.Second)
			if err != nil || !strings.Contains(out, "Builder loop complete. 0 assertions completed.") {
				t.Fatalf("empty queue: %v\n%s", err, out)
			}

			ready := builderLoopFixture(t, true)
			fakeBin := filepath.Join(t.TempDir(), "claude")
			// POSIX sh and a sed that BSD and GNU read the same way: no -i,
			// whose argument differs between them. set -e makes a failing
			// step fail the script, and its stderr reaches the test output.
			fake := "#!/bin/sh\nset -e\nf=specs/sample/assertions/work.md\nsed 's/status: not_started/status: done/' \"$f\" > \"$f.tmp\"\nmv \"$f.tmp\" \"$f\"\n"
			if err := os.WriteFile(fakeBin, []byte(fake), 0o755); err != nil {
				t.Fatal(err)
			}
			out, err = runBuilderLoopCommandWithPath(bin, ready, args, 4*time.Second, filepath.Dir(fakeBin))
			if err != nil || !strings.Contains(out, "Builder loop complete. 1 assertion completed.") {
				t.Fatalf("last assertion: %v\n%s", err, out)
			}

			out, err = interruptWaitingBuilderLoop(bin, empty, command, "Waiting for new work", "")
			if err != nil || !strings.Contains(out, "Waiting for new work") || strings.Count(out, "Builder loop complete. 0 assertions completed.") != 2 {
				t.Fatalf("default loop must wait for work and report count on Ctrl+C: %v\n%s", err, out)
			}

			blocked := builderLoopFixture(t, true)
			assertionFile := filepath.Join(blocked, "specs", "sample", "assertions", "work.md")
			data, err := os.ReadFile(assertionFile)
			if err != nil {
				t.Fatal(err)
			}
			data = []byte(strings.Replace(string(data), "status: not_started", "status: not_started\nbranch: other", 1))
			if err := os.WriteFile(assertionFile, data, 0o644); err != nil {
				t.Fatal(err)
			}
			out, err = interruptWaitingBuilderLoop(bin, blocked, args, "Waiting...", "")
			if err != nil || !strings.Contains(out, "Waiting...") || !strings.Contains(out, "Builder loop complete. 0 assertions completed.") {
				t.Fatalf("ineligible assertion must keep the loop waiting: %v\n%s", err, out)
			}

			failed := builderLoopFixture(t, true)
			failedBin := filepath.Join(t.TempDir(), "claude")
			if err := os.WriteFile(failedBin, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			failureLine := "Build did not succeed."
			if command[0] == "loop" {
				failureLine = "Builder agent exited with error"
			}
			out, err = interruptWaitingBuilderLoop(bin, failed, command, failureLine, filepath.Dir(failedBin))
			if err != nil || !strings.Contains(out, "Builder loop complete. 0 assertions completed.") {
				t.Fatalf("failed build must not increase count: %v\n%s", err, out)
			}
		})
	}
	out, err := runBuilderLoopCommand(bin, builderLoopFixture(t, false), []string{"builder", "--once"}, 3*time.Second)
	if err != nil || !strings.Contains(out, "No assertions to work on.") || strings.Contains(out, "Builder loop complete.") {
		t.Fatalf("--once message changed: %v\n%s", err, out)
	}

	t.Run("once waits for interrupted child", func(t *testing.T) {
		dir := builderLoopFixture(t, true)
		fakeDir := t.TempDir()
		fake := "#!/bin/sh\ntrap 'sleep 0.6; printf done > \"$DONE_FILE\"; exit 130' INT\nprintf started > \"$STARTED_FILE\"\nwhile :; do sleep 0.1; done\n"
		if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
			t.Fatal(err)
		}
		startedFile := filepath.Join(fakeDir, "started")
		doneFile := filepath.Join(fakeDir, "done")
		outputFile, err := os.Create(filepath.Join(fakeDir, "output"))
		if err != nil {
			t.Fatal(err)
		}
		defer outputFile.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, "builder", "--once")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"), "STARTED_FILE="+startedFile, "DONE_FILE="+doneFile)
		cmd.Stdout = outputFile
		cmd.Stderr = outputFile
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		finished := make(chan error, 1)
		go func() { finished <- cmd.Wait() }()
		tick := time.NewTicker(10 * time.Millisecond)
		defer tick.Stop()
		for {
			if _, err := os.Stat(startedFile); err == nil {
				break
			}
			select {
			case err := <-finished:
				t.Fatalf("parent exited before child started: %v", err)
			case <-ctx.Done():
				t.Fatal("child did not start")
			case <-tick.C:
			}
		}
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-finished:
			if _, statErr := os.Stat(doneFile); statErr != nil {
				t.Fatalf("parent exited before child finished: %v", statErr)
			}
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
				t.Fatalf("interrupted build must exit 1: %v", err)
			}
		case <-ctx.Done():
			t.Fatal("parent did not exit after child")
		}
	})
}

// An interrupted spekk builder --once build exits 1 and reports the
// interruption, whatever the exit status of the agent. An agent that handles
// Ctrl+C and exits 0 (an interactive claude session does this) must not make
// the build succeed. A skill run (spekk builder signal-check) does the same.
func TestOnceBuilderReportsInterruptedBuild(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	for _, c := range []struct {
		args       []string
		trapStatus int
	}{
		{[]string{"builder", "--once"}, 0},
		{[]string{"builder", "--once"}, 130},
		// TestOnceBuilderSignalsDuringBuild covers a skill run agent that
		// exits 130.
		{[]string{"builder", "signal-check"}, 0},
	} {
		trapStatus := c.trapStatus
		t.Run(strings.Join(c.args, " ")+" agent exits "+strconv.Itoa(trapStatus), func(t *testing.T) {
			dir := builderLoopFixture(t, true)
			fakeDir := t.TempDir()
			fake := "#!/bin/sh\ntrap 'exit " + strconv.Itoa(trapStatus) + "' INT\nprintf 'CHILD_READY\\n'\ni=0\nwhile [ \"$i\" -lt 30 ]; do sleep 0.1; i=$((i + 1)); done\nexit 1\n"
			if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
				t.Fatal(err)
			}
			out, err := interruptWaitingBuilderLoop(bin, dir, c.args, "CHILD_READY", fakeDir)
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
				t.Fatalf("interrupted %s run must exit 1: %v\n%s", strings.Join(c.args, " "), err, out)
			}
			// "Builder agent completed" also matches the skill run line
			// "Builder agent completed skill work".
			if !strings.Contains(out, "Builder agent was interrupted") || strings.Contains(out, "Builder agent completed") {
				t.Fatalf("interrupted %s run must report the interruption:\n%s", strings.Join(c.args, " "), out)
			}
		})
	}
}

// A --once build that no signal interrupts keeps its exit status: 0 and
// the success line when the agent exits 0, 1 and the failure line when the
// agent exits 1. Neither build reports an interruption. A skill run that no
// signal interrupts has the same exit status, with or without --once
// (builder-skill-run-exit-status).
func TestOnceBuilderUninterruptedBuildExitCodes(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	once := []string{"builder", "--once"}
	skill := []string{"builder", "signal-check"}
	interactive := []string{"builder", "--interactive"}
	for _, tc := range []struct {
		name, fake, line string
		args             []string
		exit             int
	}{
		{"agent completes work", "#!/bin/sh\nset -e\nf=specs/sample/assertions/work.md\nsed 's/status: not_started/status: done/' \"$f\" > \"$f.tmp\"\nmv \"$f.tmp\" \"$f\"\n", "Builder agent completed work", once, 0},
		{"agent fails", "#!/bin/sh\nexit 1\n", "Build did not succeed.", once, 1},
		{"skill run agent completes work", "#!/bin/sh\nexit 0\n", "Builder agent completed skill work", skill, 0},
		{"skill run agent fails", "#!/bin/sh\nexit 1\n", "Skill run did not succeed.", skill, 1},
		{"skill run once agent fails", "#!/bin/sh\nexit 1\n", "Skill run did not succeed.", append(skill, "--once"), 1},
		// interactive-flag
		{"interactive session ends", "#!/bin/sh\nexit 0\n", "Builder agent session ended", interactive, 0},
		{"interactive agent fails", "#!/bin/sh\nexit 1\n", "Builder agent session did not succeed.", interactive, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeDir := t.TempDir()
			if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(tc.fake), 0o755); err != nil {
				t.Fatal(err)
			}
			out, err := runBuilderLoopCommandWithPath(bin, builderLoopFixture(t, true), tc.args, 3*time.Second, fakeDir)
			exit := 0
			if exitErr, ok := err.(*exec.ExitError); ok {
				exit = exitErr.ExitCode()
			} else if err != nil {
				t.Fatalf("run %s: %v\n%s", strings.Join(tc.args, " "), err, out)
			}
			failed := !strings.Contains(tc.line, "completed")
			if exit != tc.exit || !strings.Contains(out, tc.line) || strings.Contains(out, "interrupted") || failed && strings.Contains(out, "Builder agent completed") {
				t.Fatalf("uninterrupted %s run must exit %d and print %q, not an interruption: exit %d\n%s", strings.Join(tc.args, " "), tc.exit, tc.line, exit, out)
			}
		})
	}
}

// spekk builder --assertion <id> builds the assertion one time and exits with
// the status that --once gives, also when the assertion is done and stays done
// (assertion-flag). --spec keeps the loop: the time limit stops it.
func TestBuilderAssertionBuildsOnce(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	for _, tc := range []struct {
		name   string
		args   []string
		ready  bool
		status int // exit status of the fake agent
		exit   int
		loops  bool
	}{
		{"done assertion", []string{"--assertion", "work"}, false, 0, 0, false},
		{"open assertion", []string{"--assertion", "work"}, true, 0, 0, false},
		{"agent fails", []string{"--assertion", "work"}, true, 1, 1, false},
		{"exit when done", []string{"--assertion", "work", "--exit-when-done"}, false, 0, 0, false},
		{"spec keeps the loop", []string{"--spec", "sample"}, true, 0, -1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeDir := t.TempDir()
			marker := filepath.Join(fakeDir, "launched")
			fake := "#!/bin/sh\necho launch >> '" + marker + "'\nexit " + strconv.Itoa(tc.status) + "\n"
			if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
				t.Fatal(err)
			}
			out, err := runBuilderLoopCommandWithPath(bin, builderLoopFixture(t, tc.ready), append([]string{"builder"}, tc.args...), 4*time.Second, fakeDir)
			exit := 0
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				exit = exitErr.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(marker)
			if err != nil {
				t.Fatalf("the agent did not start: %v\n%s", err, out)
			}
			launches := strings.Count(string(data), "launch\n")
			if exit != tc.exit || !tc.loops && launches != 1 || tc.loops && launches < 2 {
				t.Fatalf("must exit %d (got %d) and start the agent one time, or again and again: %t (got %d):\n%s", tc.exit, exit, tc.loops, launches, out)
			}
		})
	}
}

// Ctrl+C while the command looks up the --spec or --assertion ID, before any
// loop or session, ends the command with a message and starts no agent. The
// fake git holds the lookup until the command reports the signal.
func TestBuilderInterruptDuringIDCheck(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"--exit-when-done", "--interactive"} {
		t.Run(flag, func(t *testing.T) {
			fakeDir := t.TempDir()
			slow := filepath.Join(fakeDir, "slow")
			agent := filepath.Join(fakeDir, "agent")
			for name, script := range map[string]string{
				"claude": "#!/bin/sh\n: > '" + agent + "'\n",
				"git":    "#!/bin/sh\nif mkdir '" + slow + "' 2>/dev/null; then sleep 1; fi\nexec '" + realGit + "' \"$@\"\n",
			} {
				if err := os.WriteFile(filepath.Join(fakeDir, name), []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, "builder", "--spec", "sample", flag)
			cmd.Dir = builderLoopFixture(t, true)
			cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			var output strings.Builder
			cmd.Stdout = &output
			cmd.Stderr = &output
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			for {
				if _, err := os.Stat(slow); err == nil {
					break
				}
				if ctx.Err() != nil {
					t.Fatal("the ID check did not start git")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := cmd.Process.Signal(os.Interrupt); err != nil {
				t.Fatal(err)
			}
			err := cmd.Wait()
			if _, statErr := os.Stat(agent); statErr == nil || err != nil || !strings.Contains(output.String(), "Received SIGINT. Exiting gracefully...") {
				t.Fatalf("must report Ctrl+C, exit 0 and start no agent: %v\n%s", err, output.String())
			}
		})
	}
}

// A skill run honors --dry-run: it names the skill, exits 0, and does not
// start the agent. A dry run with no skill is unchanged. The other loop flags have no effect on a skill run: it
// starts the agent once with the skill active (builder-skill-run-flags).
func TestSkillRunFlags(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	// A mistyped skill name must not fall back to the build loop
	// (builder-unknown-skill-exits).
	const unknown = `no builder skill has the name "reveiw"`
	for _, tc := range []struct {
		name     string
		args     []string
		line     string
		launches int
		exit     int
	}{
		{"dry run starts no agent", []string{"builder", "signal-check", "--dry-run"}, "Dry run - would run builder skill: signal-check", 0, 0},
		// A dry run with no skill previews the next assertion, as before.
		{"dry run with no skill", []string{"builder", "--dry-run"}, "Dry run - showing what would be built", 0, 0},
		{"loop flags have no effect", []string{"builder", "signal-check", "--spec", "sample", "--assertion", "work", "--confirm", "--exit-when-done", "--interactive"}, "Builder agent completed skill work", 1, 0},
		// A skill run ignores --spec, so it does not check its value.
		{"skill run ignores invalid spec", []string{"builder", "signal-check", "--spec", "bad id", "--dry-run"}, "Dry run - would run builder skill: signal-check", 0, 0},
		// A run that is not a skill run still checks the --spec value.
		{"invalid spec without skill", []string{"builder", "--spec", "bad id", "--dry-run"}, `invalid --spec value "bad id"`, 0, 1},
		{"unknown skill", []string{"builder", "reveiw"}, unknown, 0, 1},
		{"unknown skill dry run", []string{"builder", "reveiw", "--dry-run"}, unknown, 0, 1},
		{"unknown skill once", []string{"builder", "--once", "reveiw"}, unknown, 0, 1},
		{"unknown skill interactive", []string{"builder", "reveiw", "--interactive"}, unknown, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeDir := t.TempDir()
			marker := filepath.Join(fakeDir, "launched")
			// The fake agent adds one line to the marker file for each
			// launch, and keeps its arguments.
			fake := "#!/bin/sh\necho launch >> '" + marker + "'\nprintf '%s\\n' \"$@\" > '" + marker + ".args'\n"
			if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
				t.Fatal(err)
			}
			out, err := runBuilderLoopCommandWithPath(bin, builderLoopFixture(t, true), tc.args, 5*time.Second, fakeDir)
			exit := 0
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				exit = exitErr.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if exit != tc.exit {
				t.Fatalf("%s must exit %d, not %d: %v\n%s", strings.Join(tc.args, " "), tc.exit, exit, err, out)
			}
			data, err := os.ReadFile(marker)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if launches := strings.Count(string(data), "launch\n"); launches != tc.launches {
				t.Fatalf("%s must start the agent %d times, not %d:\n%s", strings.Join(tc.args, " "), tc.launches, launches, out)
			}
			if !strings.Contains(out, tc.line) {
				t.Fatalf("%s must print %q:\n%s", strings.Join(tc.args, " "), tc.line, out)
			}
			// The error lists the builder skills that do resolve.
			if tc.line == unknown && !strings.Contains(out, "signal-check") {
				t.Fatalf("%s must list the available builder skills:\n%s", strings.Join(tc.args, " "), out)
			}
			if tc.launches > 0 {
				args, err := os.ReadFile(marker + ".args")
				if err != nil {
					t.Fatal(err)
				}
				if !strings.HasPrefix(string(args), "--dangerously-skip-permissions\n") || !strings.Contains(string(args), "# Signal check") {
					t.Fatalf("%s must start the agent with the skill active:\n%s", strings.Join(tc.args, " "), args)
				}
			}
		})
	}
}

// When the builder agent cannot start, spekk builder (with or without
// --once) and spekk loop builder print the start error once and exit 1.
// They do not start the agent again, and spekk loop builder does not run
// its commit step. Two fake agents cause start errors that are not "not
// found": a file with no "#!" line (exec format error), and a script whose
// interpreter is not executable (permission denied). In the third case,
// PATH holds only git, so no claude is found.
func TestBuildersExitWhenAgentCannotStart(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	interpreter := filepath.Join(t.TempDir(), "sh")
	if err := os.WriteFile(interpreter, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for _, agent := range []struct{ name, script string }{
		{"exec format error", "not a program\n"},
		{"interpreter not executable", "#!" + interpreter + "\n"},
		{"claude not on PATH", ""},
	} {
		for _, command := range [][]string{{"builder"}, {"builder", "--once"}, {"loop", "builder"}} {
			t.Run(strings.Join(command, " ")+"/"+agent.name, func(t *testing.T) {
				dir := builderLoopFixture(t, true)
				// A commit step would commit this file.
				if err := os.WriteFile(filepath.Join(dir, "pending.txt"), []byte("pending\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				fakeDir := t.TempDir()
				line := "Build failed: error launching Claude Code"
				if command[0] == "loop" {
					line = "Builder agent failed: error launching Claude Code"
				}
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, bin, command...)
				cmd.Dir = dir
				if agent.script == "" {
					line = "Claude Code CLI not found"
					if err := os.Symlink(git, filepath.Join(fakeDir, "git")); err != nil {
						t.Fatal(err)
					}
					cmd.Env = append(os.Environ(), "PATH="+fakeDir)
				} else {
					if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(agent.script), 0o755); err != nil {
						t.Fatal(err)
					}
					cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"))
				}
				output, err := cmd.CombinedOutput()
				out := string(output)
				if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
					t.Fatalf("start error must exit 1: %v\n%s", err, out)
				}
				if strings.Count(out, line) != 1 || strings.Contains(out, "Continuing to next assertion...") || strings.Contains(out, "Committing changes...") {
					t.Fatalf("start error must print %q once, with no retry and no commit step:\n%s", line, out)
				}
				count, err := exec.Command("git", "-C", dir, "rev-list", "--count", "HEAD").Output()
				if err != nil || strings.TrimSpace(string(count)) != "1" {
					t.Fatalf("start error must not commit: %v %q", err, count)
				}
			})
		}
	}
}

func TestLoopBuilderWaitsForInterruptedChild(t *testing.T) {
	loopBuilderInterruptedChild(t, []string{"loop", "builder"}, 130)
}

// An agent that handles Ctrl+C and exits 0 (an interactive claude session
// does this) must not make the interrupted build count, in either
// continuous builder command.
func TestBuildersDoNotCountInterruptedChildThatExitsZero(t *testing.T) {
	for _, command := range [][]string{{"loop", "builder"}, {"builder"}} {
		t.Run(strings.Join(command, " "), func(t *testing.T) {
			loopBuilderInterruptedChild(t, command, 0)
		})
	}
}

// loopBuilderInterruptedChild interrupts the first build of the continuous
// builder command. The fake agent exits with trapStatus on SIGINT. The second
// build completes the assertion, so the count must be 1 for each trapStatus.
// Only spekk loop builder has a commit step to check.
func loopBuilderInterruptedChild(t *testing.T, command []string, trapStatus int) {
	bin := buildBuilderLoopCLI(t)

	dir := builderLoopFixture(t, true)
	fakeDir := t.TempDir()
	fake := `#!/bin/sh
if [ -f "$CHILD_DONE" ]; then
  sed 's/status: not_started/status: done/' "$ASSERTION_FILE" > "$ASSERTION_FILE.tmp" && mv "$ASSERTION_FILE.tmp" "$ASSERTION_FILE"
  printf 'SECOND_BUILD\n'
  exit 0
fi
trap 'sleep 0.3; printf done > "$CHILD_DONE"; printf result > "$RESULT_FILE"; exit ` + strconv.Itoa(trapStatus) + `' INT
printf 'CHILD_READY\n'
i=0
while [ "$i" -lt 40 ]; do
  sleep 0.1
  i=$((i + 1))
done
exit 1
`
	if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	childDone := filepath.Join(fakeDir, "child_done")
	resultFile := filepath.Join(dir, "result.txt")
	assertionFile := filepath.Join(dir, "specs", "sample", "assertions", "work.md")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, command...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"), "CHILD_DONE="+childDone, "RESULT_FILE="+resultFile, "ASSERTION_FILE="+assertionFile)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	interrupted := false
	stopped := false
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		output.WriteString(line + "\n")
		if !interrupted && strings.Contains(line, "CHILD_READY") {
			interrupted = true
			if err := cmd.Process.Signal(os.Interrupt); err != nil {
				t.Fatal(err)
			}
		}
		if !stopped && strings.Contains(line, "Waiting for new work") {
			stopped = true
			if err := cmd.Process.Signal(os.Interrupt); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("loop exited with error: %v\n%s", err, output.String())
	}
	if !interrupted || !stopped || !strings.Contains(output.String(), "SECOND_BUILD") {
		t.Fatalf("loop did not continue after the interrupted child:\n%s", output.String())
	}
	if _, err := os.Stat(childDone); err != nil {
		t.Fatalf("child did not receive SIGINT: %v\n%s", err, output.String())
	}
	if !strings.Contains(output.String(), "Builder loop complete. 1 assertion completed.") {
		t.Fatalf("completion count is wrong:\n%s", output.String())
	}
	if command[0] != "loop" {
		return
	}
	show := exec.Command("git", "show", "HEAD~1:result.txt")
	show.Dir = dir
	if out, err := show.CombinedOutput(); err != nil || string(out) != "result" {
		t.Fatalf("commit step did not run after the child exited: %v\n%s\n%s", err, out, output.String())
	}
}

// A second SIGINT while the interrupted agent still runs stops both
// continuous builder commands after that build: the command waits for the
// agent, runs the commit step (spekk loop builder), starts no other build,
// and exits 0 with the count. The fake agent ignores the first SIGINT and
// exits only after the second. The assertion stays not_started, so a loop
// that continues starts a second build, and the test stops it at once.
// TestOnceBuilderSignalsDuringBuild covers spekk builder --once.
func TestBuildersStopAfterBuildOnSecondInterrupt(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	fake := `#!/bin/sh
if [ -e "$FIRST_DONE" ]; then
  printf 'SECOND_BUILD\n'
  exit 0
fi
n=0
trap 'n=$((n + 1)); printf "AGENT_INT %s\n" "$n"' INT
printf change > change.txt
printf 'AGENT_READY\n'
i=0
while [ "$n" -lt 2 ] && [ "$i" -lt 100 ]; do
  sleep 0.05
  i=$((i + 1))
done
printf done > "$FIRST_DONE"
printf 'AGENT_DONE\n'
exit 130
`
	for _, command := range [][]string{{"loop", "builder"}, {"builder"}} {
		t.Run(strings.Join(command, " "), func(t *testing.T) {
			dir := builderLoopFixture(t, true)
			fakeDir := t.TempDir()
			if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, command...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"), "FIRST_DONE="+filepath.Join(fakeDir, "first_done"))
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			var output strings.Builder
			scanner := bufio.NewScanner(stdout)
			for scanner.Scan() {
				line := scanner.Text()
				output.WriteString(line + "\n")
				switch {
				case strings.Contains(line, "AGENT_READY"), strings.Contains(line, "AGENT_INT 1"):
					if err := cmd.Process.Signal(os.Interrupt); err != nil {
						t.Fatal(err)
					}
				case strings.Contains(line, "SECOND_BUILD"):
					// The loop continued: stop it now, not at the timeout.
					cancel()
				}
			}
			err = cmd.Wait()
			out := output.String()
			if err != nil {
				t.Fatalf("second Ctrl+C must stop the loop with status 0 after the build: %v\n%s", err, out)
			}
			if strings.Contains(out, "SECOND_BUILD") || !strings.Contains(out, "AGENT_INT 2") {
				t.Fatalf("loop must start no other build after the second Ctrl+C:\n%s", out)
			}
			agentDone := strings.Index(out, "AGENT_DONE")
			complete := strings.Index(out, "Builder loop complete. 0 assertions completed.")
			if agentDone < 0 || complete < agentDone {
				t.Fatalf("loop must wait for the agent and then print the count:\n%s", out)
			}
			if command[0] != "loop" {
				return
			}
			show := exec.Command("git", "show", "HEAD:change.txt")
			show.Dir = dir
			if got, err := show.CombinedOutput(); err != nil || string(got) != "change" {
				t.Fatalf("commit step must commit the interrupted build: %v %q\n%s", err, got, out)
			}
		})
	}
}

// spekk builder --once sends the first two SIGINTs of a build to the agent,
// waits for the agent, and exits 1. After the second SIGINT, a further SIGINT
// or SIGTERM exits at once with status 128 plus the signal number, so Ctrl+C
// alone ends --once by the third press. SIGTERM after one SIGINT goes to the
// agent, and the command waits for it and exits 1. The fake agent survives
// SIGINT and SIGTERM, and exits only when the test releases it.
func TestOnceBuilderSignalsDuringBuild(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	cases := []struct {
		name    string
		args    []string
		signals []os.Signal
		// exit 1 means that each signal reaches the agent and the command
		// waits for it. Another exit means that the last signal exits at
		// once while the agent runs.
		exit int
	}{
		{"second SIGINT waits for agent", nil, []os.Signal{os.Interrupt, os.Interrupt}, 1},
		{"third SIGINT exits at once", nil, []os.Signal{os.Interrupt, os.Interrupt, os.Interrupt}, 130},
		{"SIGTERM after second SIGINT exits at once", nil, []os.Signal{os.Interrupt, os.Interrupt, syscall.SIGTERM}, 143},
		{"SIGTERM after first SIGINT waits for agent", nil, []os.Signal{os.Interrupt, syscall.SIGTERM}, 1},
	}
	// A skill run handles the same signals in the same way
	// (builder-skill-run-signals).
	for i := range cases {
		c := cases[i]
		cases[i].args = []string{"builder", "--once"}
		c.name = "skill run " + c.name
		c.args = []string{"builder", "signal-check"}
		cases = append(cases, c)
	}
	fake := `#!/bin/sh
trap 'printf "AGENT_SIGNAL\n"' INT TERM
printf '%s' "$$" > "$AGENT_PID"
printf 'AGENT_READY\n'
i=0
while [ ! -e "$RELEASE" ] && [ "$i" -lt 100 ]; do
  sleep 0.05
  i=$((i + 1))
done
printf 'AGENT_DONE\n'
exit 130
`
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := builderLoopFixture(t, true)
			fakeDir := t.TempDir()
			if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
				t.Fatal(err)
			}
			pidFile := filepath.Join(fakeDir, "agent_pid")
			release := filepath.Join(fakeDir, "release")
			agentGone := false
			t.Cleanup(func() {
				_ = os.WriteFile(release, nil, 0o644)
				if agentGone {
					return
				}
				if data, err := os.ReadFile(pidFile); err == nil {
					if pid, err := strconv.Atoi(string(data)); err == nil {
						_ = syscall.Kill(pid, syscall.SIGKILL)
					}
				}
			})
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			command := strings.Join(c.args, " ")
			cmd := exec.CommandContext(ctx, bin, c.args...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"), "AGENT_PID="+pidFile, "RELEASE="+release)
			// The agent keeps the write end open after the command exits, so
			// the test reads the pipe itself and waits for the command apart.
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			cmd.Stdout = w
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			w.Close()
			lines := make(chan string)
			go func() {
				scanner := bufio.NewScanner(r)
				for scanner.Scan() {
					lines <- scanner.Text()
				}
				close(lines)
			}()
			waited := make(chan error, 1)
			go func() { waited <- cmd.Wait() }()
			var output strings.Builder
			sent := 0
			send := func() {
				if err := cmd.Process.Signal(c.signals[sent]); err != nil {
					t.Fatal(err)
				}
				sent++
			}
		read:
			for {
				select {
				case line, ok := <-lines:
					if !ok {
						lines = nil
						continue
					}
					output.WriteString(line + "\n")
					switch {
					case strings.Contains(line, "AGENT_READY"), strings.Contains(line, "AGENT_SIGNAL") && sent < len(c.signals):
						send()
					case strings.Contains(line, "AGENT_SIGNAL") && c.exit == 1:
						// Each signal reached the agent: let it exit.
						if err := os.WriteFile(release, nil, 0o644); err != nil {
							t.Fatal(err)
						}
					}
				case err = <-waited:
					break read
				case <-ctx.Done():
					t.Fatalf("%s timed out:\n%s", command, output.String())
				}
			}
			agentRuns := false
			if data, readErr := os.ReadFile(pidFile); readErr == nil {
				if pid, atoiErr := strconv.Atoi(string(data)); atoiErr == nil {
					agentRuns = syscall.Kill(pid, 0) == nil
				}
			}
			// Read the rest of the output. The agent ends the pipe when it
			// exits.
			_ = os.WriteFile(release, nil, 0o644)
			for lines != nil {
				line, ok := <-lines
				if !ok {
					break
				}
				output.WriteString(line + "\n")
			}
			agentGone = true
			out := output.String()
			got := 0
			if exitErr, ok := err.(*exec.ExitError); ok {
				got = exitErr.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if sent != len(c.signals) || got != c.exit {
				t.Fatalf("%s sent %d of %d signals and exited %d, want %d:\n%s", command, sent, len(c.signals), got, c.exit, out)
			}
			if c.exit != 1 {
				if !agentRuns {
					t.Fatalf("%s waited for the agent after the last signal:\n%s", command, out)
				}
				return
			}
			if strings.Count(out, "AGENT_SIGNAL") != len(c.signals) || strings.Contains(out, "Builder agent completed") {
				t.Fatalf("%s must send each signal to the agent and not report a completed build:\n%s", command, out)
			}
			agentDone := strings.Index(out, "AGENT_DONE")
			report := strings.Index(out, "Builder agent was interrupted")
			if c.signals[len(c.signals)-1] == syscall.SIGTERM {
				report = strings.Index(out, "Builder agent stopped")
			}
			if agentDone < 0 || report < agentDone {
				t.Fatalf("%s must wait for the agent and then report the build:\n%s", command, out)
			}
		})
	}
}

// A Ctrl+C that reaches the loop during the commit step must not leave git
// running: the loop waits for the step, then exits. Before the fix the loop
// exited at once, and the orphan git wrote to .git while t.TempDir removed
// it (main CI, 2026-11-27: "unlinkat .../.git: directory not empty").
func TestLoopBuilderInterruptWaitsForCommitStep(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := builderLoopFixture(t, true)
	fakeDir := t.TempDir()
	gitDone := filepath.Join(fakeDir, "git_done")
	// The fake builder leaves a change and fails. The git wrapper makes the
	// commit step slow, and records when the last git command of the step
	// exits.
	files := map[string]string{
		"claude": "#!/bin/sh\nprintf partial > partial.txt\nexit 1\n",
		"git": `#!/bin/sh
[ "$1" = status ] && sleep 0.5
"$REAL_GIT" "$@"
rc=$?
[ "$1" = commit ] && printf done > "$GIT_DONE"
exit $rc
`,
	}
	for name, script := range files {
		if err := os.WriteFile(filepath.Join(fakeDir, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "loop", "builder")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"), "REAL_GIT="+realGit, "GIT_DONE="+gitDone)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	interrupted := false
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		output.WriteString(line + "\n")
		if !interrupted && strings.Contains(line, "Committing changes...") {
			interrupted = true
			if err := cmd.Process.Signal(os.Interrupt); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil || !interrupted {
		t.Fatalf("loop must exit 0 after Ctrl+C: %v\n%s", err, output.String())
	}
	if _, err := os.Stat(gitDone); err != nil {
		t.Fatalf("loop exited before the commit step finished: %v\n%s", err, output.String())
	}
	show := exec.Command("git", "show", "HEAD:partial.txt")
	show.Dir = dir
	if out, err := show.CombinedOutput(); err != nil || string(out) != "partial" {
		t.Fatalf("commit step did not complete: %v\n%s\n%s", err, out, output.String())
	}
	if !strings.Contains(output.String(), "Builder loop complete. 0 assertions completed.") {
		t.Fatalf("completion count is wrong:\n%s", output.String())
	}
}

// A signal that reaches the loop while spekk next runs must not let the loop
// start a builder agent: the loop exits after spekk next and leaves no agent
// behind. Before the fix the handler exited while the loop started claude, so
// an orphan builder agent wrote to the repository after the exit.
func TestLoopBuilderSignalDuringNextStartsNoAgent(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			// The defective code loses the race in about half of the runs,
			// so several runs make the test fail reliably.
			for run := 0; run < 3; run++ {
				dir := builderLoopFixture(t, true)
				fakeDir := t.TempDir()
				slow := filepath.Join(fakeDir, "slow_started")
				release := filepath.Join(fakeDir, "release")
				agent := filepath.Join(fakeDir, "agent_started")
				// The first git command is the first one of spekk next. The
				// wrapper records its start, then waits until the test lets
				// it continue (5 s at most).
				files := map[string]string{
					"claude": "#!/bin/sh\n: > \"$AGENT_STARTED\"\nexit 1\n",
					"git":    "#!/bin/sh\nif mkdir \"$SLOW_STARTED.lock\" 2>/dev/null; then\n  : > \"$SLOW_STARTED\"\n  i=0\n  while [ ! -e \"$RELEASE\" ] && [ $i -lt 100 ]; do sleep 0.05; i=$((i+1)); done\nfi\nexec \"$REAL_GIT\" \"$@\"\n",
				}
				for name, script := range files {
					if err := os.WriteFile(filepath.Join(fakeDir, name), []byte(script), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, bin, "loop", "builder")
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"), "REAL_GIT="+realGit, "SLOW_STARTED="+slow, "RELEASE="+release, "AGENT_STARTED="+agent)
				stdout, err := cmd.StdoutPipe()
				if err != nil {
					t.Fatal(err)
				}
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				for {
					if _, err := os.Stat(slow); err == nil {
						break
					}
					if ctx.Err() != nil {
						t.Fatal("spekk next did not start git")
					}
					time.Sleep(10 * time.Millisecond)
				}
				if err := cmd.Process.Signal(sig); err != nil {
					t.Fatal(err)
				}
				// Let spekk next continue only after the loop reports that it
				// handles the signal.
				var output strings.Builder
				scanner := bufio.NewScanner(stdout)
				for scanner.Scan() {
					line := scanner.Text()
					output.WriteString(line + "\n")
					if strings.Contains(line, "Exiting gracefully") {
						if err := os.WriteFile(release, nil, 0o644); err != nil {
							t.Fatal(err)
						}
					}
				}
				if err := scanner.Err(); err != nil {
					t.Fatal(err)
				}
				err = cmd.Wait()
				// An agent that the loop started just before it exited
				// needs a moment to write its marker.
				time.Sleep(300 * time.Millisecond)
				if _, statErr := os.Stat(agent); statErr == nil {
					t.Fatalf("run %d: builder agent started after %s:\n%s", run, sig, output.String())
				}
				if err != nil || !strings.Contains(output.String(), "Builder loop complete. 0 assertions completed.") {
					t.Fatalf("run %d: loop must exit 0 with the count line: %v\n%s", run, err, output.String())
				}
			}
		})
	}
}

// A signal that reaches only the coach loop during its spec commit step must
// not let the loop exit while git writes to the repository. Before the fix
// the loop exited at once with status 0 and left git add and git commit
// running.
func TestLoopCoachSignalDuringCommitWaitsForGit(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	// other is the second signal for each first signal, so both exit
	// statuses (130 and 143) are checked.
	other := map[os.Signal]os.Signal{os.Interrupt: syscall.SIGTERM, syscall.SIGTERM: os.Interrupt}
	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		// second is the signal that the test sends while the loop waits
		// for git. nil sends none: git finishes and the loop exits 0.
		for _, second := range []os.Signal{nil, other[sig]} {
			name := sig.String() + "/git finishes"
			if second != nil {
				name = sig.String() + "/second " + second.String()
			}
			t.Run(name, func(t *testing.T) {
				coachSignalDuringCommit(t, bin, realGit, sig, second)
			})
		}
	}
}

func coachSignalDuringCommit(t *testing.T, bin, realGit string, sig, second os.Signal) {
	dir := builderLoopFixture(t, false)
	fakeDir := t.TempDir()
	starts := filepath.Join(fakeDir, "agent_starts")
	addStarted := filepath.Join(fakeDir, "add_started")
	gitPid := filepath.Join(fakeDir, "git_pid")
	release := filepath.Join(fakeDir, "release")
	gitDone := filepath.Join(fakeDir, "git_done")
	// The fake coach agent writes a spec and exits. The git wrapper records
	// its PID and the start of git add, then waits until the test releases
	// it (5 s at most). It records when git commit exits.
	files := map[string]string{
		"claude": "#!/bin/sh\nprintf x >> \"$AGENT_STARTS\"\nprintf spec > specs/new.md\nexit 0\n",
		"git": `#!/bin/sh
if [ "$1" = add ]; then
  printf '%s' "$$" > "$GIT_PID"
  : > "$ADD_STARTED"
  i=0; while [ ! -e "$RELEASE" ] && [ $i -lt 100 ]; do sleep 0.05; i=$((i+1)); done
fi
"$REAL_GIT" "$@"
rc=$?
[ "$1" = commit ] && printf done > "$GIT_DONE"
exit $rc
`,
	}
	for name, script := range files {
		if err := os.WriteFile(filepath.Join(fakeDir, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Stop a git wrapper that a second signal left behind, so it does not
	// write to dir while t.TempDir removes it. It cannot have exited: the
	// test did not release it, and its wait is longer than the test.
	t.Cleanup(func() {
		if second == nil {
			return
		}
		if data, err := os.ReadFile(gitPid); err == nil {
			if pid, err := strconv.Atoi(string(data)); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "loop", "coach")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"), "REAL_GIT="+realGit, "AGENT_STARTS="+starts, "ADD_STARTED="+addStarted, "GIT_PID="+gitPid, "RELEASE="+release, "GIT_DONE="+gitDone)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(addStarted); err == nil {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("the commit step did not start git add")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Signal(sig); err != nil {
		t.Fatal(err)
	}
	// The test sends the second signal, or releases git, only after the
	// loop reports that it handles the first signal.
	var output strings.Builder
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		output.WriteString(line + "\n")
		if !strings.Contains(line, "Exiting gracefully") {
			continue
		}
		if second != nil {
			if err := cmd.Process.Signal(second); err != nil {
				t.Fatal(err)
			}
		} else if err := os.WriteFile(release, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	err = cmd.Wait()
	out := output.String()
	_, doneErr := os.Stat(gitDone)
	// Count real agent starts, not the launch line: the loop can print
	// that line before its launch gate refuses the start.
	if data, _ := os.ReadFile(starts); string(data) != "x" {
		t.Fatalf("a coach agent started after %s (starts %q):\n%s", sig, data, out)
	}
	if second != nil {
		want := 128 + int(second.(syscall.Signal))
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != want {
			t.Fatalf("second %s must exit %d at once: %v\n%s", second, want, err, out)
		}
		if doneErr == nil {
			t.Fatalf("loop waited for git after the second signal:\n%s", out)
		}
		return
	}
	if err != nil {
		t.Fatalf("loop must exit 0 after the commit step: %v\n%s", err, out)
	}
	if doneErr != nil {
		t.Fatalf("loop exited before the commit step finished: %v\n%s", doneErr, out)
	}
	show := exec.Command("git", "show", "HEAD:specs/new.md")
	show.Dir = dir
	if data, err := show.CombinedOutput(); err != nil || string(data) != "spec" {
		t.Fatalf("commit step did not complete: %v\n%s\n%s", err, data, out)
	}
}

// SIGTERM that reaches only the loop during a build must stop the agent
// before the loop exits. Before the fix each command exited at once (status
// 0, or 143 for spekk builder), and the agent kept running and writing to
// the repository. The fake agent exits 0, so a count of 1 would show that
// the loop counted the interrupted build. spekk builder --once exits 1
// after the agent exits, because the build did not finish.
func TestLoopBuilderSigtermDuringBuildWaitsForAgent(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	commands := []struct {
		args []string
		// launch is the line that the command prints for each agent start,
		// and commit is the first line of its commit step ("" if none).
		launch, commit, complete string
		// exit is the exit status after the agent exits.
		exit int
	}{
		{[]string{"loop", "builder"}, "Launching Builder Agent...", "Committing changes...", "Builder loop complete. 0 assertions completed.", 0},
		{[]string{"builder"}, "Launching Claude Code Builder Agent...", "", "Builder loop complete. 0 assertions completed.", 0},
		// --once prints no completion count, and the stopped build exits 1.
		{[]string{"builder", "--once"}, "Launching Claude Code Builder Agent...", "", "", 1},
		// A skill run is like --once (builder-skill-run-signals).
		{[]string{"builder", "signal-check"}, "Starting Builder Agent with skill: signal-check", "", "", 1},
		{[]string{"loop", "coach"}, "Launching Coach Agent...", "Checking for new specs to commit...", "", 0},
	}
	for _, c := range commands {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			// second is the signal that the test sends while the loop waits
			// for the agent. nil sends none: the agent exits and the loop
			// exits 0.
			for _, second := range []os.Signal{nil, os.Interrupt, syscall.SIGTERM} {
				name := "agent exits"
				if second != nil {
					name = "second " + second.String()
				}
				t.Run(name, func(t *testing.T) {
					sigtermDuringBuild(t, bin, c.args, c.launch, c.commit, c.complete, c.exit, second)
				})
			}
		})
	}
}

// sigtermDuringBuild sends SIGTERM to the command while its fake agent
// runs, and then the second signal (if not nil). Without a second signal,
// the command must exit with status exit after the agent exits.
func sigtermDuringBuild(t *testing.T, bin string, args []string, launch, commit, complete string, exit int, second os.Signal) {
	dir := builderLoopFixture(t, true)
	fakeDir := t.TempDir()
	pidFile := filepath.Join(fakeDir, "agent_pid")
	termFile := filepath.Join(fakeDir, "agent_term")
	release := filepath.Join(fakeDir, "release")
	doneFile := filepath.Join(fakeDir, "agent_done")
	// The fake agent leaves a change, then waits. On SIGTERM it
	// records the signal and waits until the test releases it (5 s
	// at most), so the loop must wait for it. It prints AGENT_DONE
	// just before it exits, so the output order shows whether the
	// loop waited.
	fake := `#!/bin/sh
trap 'printf term > "$AGENT_TERM"; i=0; while [ ! -e "$RELEASE" ] && [ $i -lt 100 ]; do sleep 0.05; i=$((i+1)); done; printf done > "$AGENT_DONE"; printf "AGENT_DONE\n"; exit 0' TERM
printf '%s' "$$" > "$AGENT_PID"
printf partial > specs/partial.txt
printf 'AGENT_READY\n'
i=0
while [ $i -lt 100 ]; do sleep 0.05; i=$((i+1)); done
exit 1
`
	if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	// agentGone is true when the test saw that the agent PID no
	// longer exists. The PID can then belong to another process, so
	// the cleanup must not kill it.
	agentGone := false
	t.Cleanup(func() {
		// Release an agent that a defective loop left behind, so it
		// does not write to dir while t.TempDir removes it.
		_ = os.WriteFile(release, nil, 0o644)
		if agentGone {
			return
		}
		if data, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(string(data)); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"), "AGENT_PID="+pidFile, "AGENT_TERM="+termFile, "RELEASE="+release, "AGENT_DONE="+doneFile)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := make(chan string)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	var output strings.Builder
	// next returns the next output line; ok is false at the end.
	next := func() (string, bool) {
		select {
		case line, ok := <-lines:
			output.WriteString(line + "\n")
			return line, ok
		case <-ctx.Done():
			t.Fatalf("loop timed out:\n%s", output.String())
			return "", false
		}
	}
	for {
		line, ok := next()
		if !ok {
			t.Fatalf("loop exited before the agent started:\n%s", output.String())
		}
		if strings.Contains(line, "AGENT_READY") {
			break
		}
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(termFile); err == nil {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("builder agent did not receive SIGTERM:\n%s", output.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if second != nil {
		if err := cmd.Process.Signal(second); err != nil {
			t.Fatal(err)
		}
	} else if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if second != nil {
		// The agent still holds the stdout pipe, so the test waits
		// for the loop process and not for the end of its output.
		err = cmd.Wait()
		for range lines {
		}
		out := output.String()
		want := 128 + int(second.(syscall.Signal))
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != want {
			t.Fatalf("second %s must exit %d at once: %v\n%s", second, want, err, out)
		}
		if _, statErr := os.Stat(doneFile); statErr == nil {
			t.Fatalf("loop waited for the agent after the second signal:\n%s", out)
		}
		return
	}
	for {
		if _, ok := next(); !ok {
			break
		}
	}
	err = cmd.Wait()
	out := output.String()
	got := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		got = exitErr.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	// "Builder agent completed" also matches the skill run line.
	if got != exit || strings.Contains(out, "Builder agent completed") {
		t.Fatalf("loop must exit %d after the agent exits, and not report a completed build: %v\n%s", exit, err, out)
	}
	// The agent holds the stdout pipe until it exits, so the test
	// reads its AGENT_DONE line also when the loop exited first. Only
	// the order shows that the loop waited for the agent.
	// The loop prints its stop line after the agent exits.
	agentDone := strings.Index(out, "AGENT_DONE")
	stopped := strings.Index(out, "agent stopped")
	if agentDone < 0 || stopped < agentDone {
		t.Fatalf("loop exited before the agent exited:\n%s", out)
	}
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(string(data))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(pid, 0); err != syscall.ESRCH {
		t.Fatalf("builder agent %d still runs after the loop exited: %v", pid, err)
	}
	agentGone = true
	if (commit != "" && strings.Contains(out, commit)) || strings.Count(out, launch) != 1 {
		t.Fatalf("loop must not commit or start another agent after SIGTERM:\n%s", out)
	}
	log := exec.Command("git", "rev-list", "--count", "HEAD")
	log.Dir = dir
	if count, err := log.Output(); err != nil || strings.TrimSpace(string(count)) != "1" {
		t.Fatalf("loop committed the interrupted build: %v %s", err, count)
	}
	if !strings.Contains(out, complete) {
		t.Fatalf("count must not include the interrupted build:\n%s", out)
	}
}

// builderLoopCLI is the built command that the tests share: each build took
// about one second, and no test changes the binary. TestMain removes it.
var builderLoopCLI struct {
	once sync.Once
	dir  string
	err  error
}

func buildBuilderLoopCLI(t *testing.T) string {
	t.Helper()
	c := &builderLoopCLI
	c.once.Do(func() {
		if c.dir, c.err = os.MkdirTemp("", "spekk-cli-"); c.err != nil {
			return
		}
		build := exec.Command(filepath.Join(runtime.GOROOT(), "bin", "go"), "build", "-o", filepath.Join(c.dir, "spekk"), "./cmd/spekk")
		build.Dir = filepath.Join("..", "..")
		if out, err := build.CombinedOutput(); err != nil {
			c.err = fmt.Errorf("build CLI: %w\n%s", err, out)
		}
	})
	if c.err != nil {
		t.Fatal(c.err)
	}
	return filepath.Join(c.dir, "spekk")
}

func interruptWaitingBuilderLoop(bin, dir string, args []string, waitText, path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	if path != "" {
		cmd.Env = append(os.Environ(), "PATH="+path+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	var output strings.Builder
	interrupted := false
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		output.WriteString(line + "\n")
		if !interrupted && strings.Contains(line, waitText) {
			interrupted = true
			if err := cmd.Process.Signal(os.Interrupt); err != nil {
				return output.String(), err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return output.String(), err
	}
	return output.String(), cmd.Wait()
}

func builderLoopFixture(t *testing.T, ready bool) string {
	t.Helper()
	dir := t.TempDir()
	assertionDir := filepath.Join(dir, "specs", "sample", "assertions")
	skillDir := filepath.Join(dir, ".spekk", "skills", "builder")
	for _, d := range []string{assertionDir, skillDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	parent := "---\nid: sample\ncreated: 2026-10-28T00:00:00Z\npriority: 1\n---\n\n# Sample\n"
	assertion := "---\nid: work\nparent: sample\ncreated: 2026-10-28T00:00:00Z\npriority: 1\nstatus: done\n---\n\n# Work\n"
	if ready {
		assertion = strings.Replace(assertion, "status: done", "status: not_started", 1)
	}
	for path, data := range map[string]string{
		filepath.Join(dir, "specs", "sample", "sample.md"): parent,
		filepath.Join(assertionDir, "work.md"):             assertion,
		// A project skill for the skill run spekk builder signal-check.
		filepath.Join(skillDir, "signal-check.md"): "# Signal check\n",
	} {
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-b", "main"}, {"config", "user.email", "test@example.com"}, {"config", "user.name", "Test"}, {"add", "."}, {"commit", "-m", "Initialize"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	return dir
}

func runBuilderLoopCommand(bin, dir string, args []string, limit time.Duration) (string, error) {
	return runBuilderLoopCommandWithPath(bin, dir, args, limit, "")
}

func runBuilderLoopCommandWithPath(bin, dir string, args []string, limit time.Duration, path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	if path != "" {
		cmd.Env = append(os.Environ(), "PATH="+path+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// The SIGTERM fix for spekk builder and spekk loop coach must not change
// what SIGINT does during a build, or what SIGTERM does when no agent runs.
func TestAgentLoopSignalsKeepOldBehavior(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	// run starts the command with fake claude and git scripts. At each
	// output line that contains a key of signals, it sends that signal to
	// the command once. It returns the output and the result of Wait.
	run := func(t *testing.T, dir string, args []string, scripts map[string]string, signals map[string]os.Signal) (string, error) {
		t.Helper()
		fakeDir := t.TempDir()
		release := filepath.Join(fakeDir, "release")
		// Release a fake agent that the command leaves behind, so it does
		// not write to dir while t.TempDir removes it.
		t.Cleanup(func() { _ = os.WriteFile(release, nil, 0o644) })
		for name, script := range scripts {
			if err := os.WriteFile(filepath.Join(fakeDir, name), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PATH="+fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"), "RELEASE="+release)
		// stdin stays open and empty, so a --confirm prompt waits.
		stdin, stdinW, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer stdin.Close()
		defer stdinW.Close()
		cmd.Stdin = stdin
		// Wait closes the read end of a StdoutPipe and can lose lines that
		// are still in the pipe, so the test uses its own pipe.
		stdout, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer stdout.Close()
		cmd.Stdout = w
		err = cmd.Start()
		w.Close()
		if err != nil {
			t.Fatal(err)
		}
		var output strings.Builder
		done := make(chan struct{})
		go func() {
			defer close(done)
			scanner := bufio.NewScanner(stdout)
			for scanner.Scan() {
				line := scanner.Text()
				output.WriteString(line + "\n")
				for key, sig := range signals {
					if strings.Contains(line, key) {
						delete(signals, key)
						_ = cmd.Process.Signal(sig)
					}
				}
			}
		}()
		// A fake agent that the command leaves behind holds the pipe open.
		// The test releases it after the command exits, and then reads the
		// output to the end.
		err = cmd.Wait()
		if writeErr := os.WriteFile(release, nil, 0o644); writeErr != nil {
			t.Fatal(writeErr)
		}
		<-done
		return output.String(), err
	}
	waitForRelease := "i=0; while [ ! -e \"$RELEASE\" ] && [ $i -lt 100 ]; do sleep 0.05; i=$((i+1)); done"

	t.Run("builder SIGTERM without agent ends the process", func(t *testing.T) {
		out, err := run(t, builderLoopFixture(t, false), []string{"builder"}, nil, map[string]os.Signal{"Waiting for new work": syscall.SIGTERM})
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("builder must end by SIGTERM: %v\n%s", err, out)
		}
		if ws, ok := exit.Sys().(syscall.WaitStatus); !ok || !ws.Signaled() || ws.Signal() != syscall.SIGTERM {
			t.Fatalf("builder must end by SIGTERM: %v\n%s", err, out)
		}
	})

	t.Run("builder --once SIGTERM without agent ends the process", func(t *testing.T) {
		// --confirm makes --once wait for an answer before it starts an
		// agent, so SIGTERM arrives when no agent runs.
		out, err := run(t, builderLoopFixture(t, true), []string{"builder", "--once", "--confirm"}, nil, map[string]os.Signal{"Spec: sample": syscall.SIGTERM})
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("builder --once must end by SIGTERM: %v\n%s", err, out)
		}
		if ws, ok := exit.Sys().(syscall.WaitStatus); !ok || !ws.Signaled() || ws.Signal() != syscall.SIGTERM {
			t.Fatalf("builder --once must end by SIGTERM: %v\n%s", err, out)
		}
	})

	// The command ignores SIGINT during an interactive session, and SIGTERM
	// ends it at once. The agent ends the session after the signal.
	t.Run("builder --interactive SIGINT and SIGTERM during session", func(t *testing.T) {
		for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
			claude := "#!/bin/sh\nprintf 'AGENT_READY\\n'\nsleep 0.5\nexit 0\n"
			out, err := run(t, builderLoopFixture(t, true), []string{"builder", "--interactive"}, map[string]string{"claude": claude}, map[string]os.Signal{"AGENT_READY": sig})
			ended := err == nil && strings.Contains(out, "Builder agent session ended")
			var exit *exec.ExitError
			terminated := errors.As(err, &exit) && exit.Sys().(syscall.WaitStatus).Signal() == syscall.SIGTERM
			if sig == os.Interrupt && !ended || sig == syscall.SIGTERM && !terminated {
				t.Fatalf("%s: wrong end of the session: %v\n%s", sig, err, out)
			}
		}
	})

	t.Run("builder SIGINT during build continues", func(t *testing.T) {
		// On SIGINT the fake agent sets the assertion to done, so the loop
		// has no work after the build and starts no other agent. The second
		// SIGINT then reaches a loop that only waits for work.
		claude := "#!/bin/sh\ntrap 'f=specs/sample/assertions/work.md; sed \"s/status: not_started/status: done/\" \"$f\" > \"$f.tmp\" && mv \"$f.tmp\" \"$f\"; printf \"AGENT_INT\\n\"; exit 130' INT\nprintf 'AGENT_READY\\n'\n" + waitForRelease + "\nexit 1\n"
		out, err := run(t, builderLoopFixture(t, true), []string{"builder"}, map[string]string{"claude": claude}, map[string]os.Signal{"AGENT_READY": os.Interrupt, "Waiting for new work": os.Interrupt})
		if err != nil || !strings.Contains(out, "AGENT_INT") || !strings.Contains(out, "Build did not succeed.") || !strings.Contains(out, "Builder loop complete. 0 assertions completed.") {
			t.Fatalf("Ctrl+C must go to the agent, and the loop must continue: %v\n%s", err, out)
		}
	})

	// coach-loop-interrupt-during-session replaced the old exit at once.
	t.Run("coach SIGINT during session commits the session", func(t *testing.T) {
		// The fake agent writes a spec only when SIGINT reaches it, and
		// then exits 0. The spec is in the session commit only if the loop
		// forwarded SIGINT and waited for the agent before the commit step.
		claude := "#!/bin/sh\ntrap 'printf x > specs/sample/new.md; printf \"AGENT_INT\\n\"; exit 0' INT\nprintf 'AGENT_READY\\n'\n" + waitForRelease + "\nexit 1\n"
		dir := builderLoopFixture(t, false)
		out, err := run(t, dir, []string{"loop", "coach"}, map[string]string{"claude": claude}, map[string]os.Signal{"AGENT_READY": os.Interrupt})
		if err != nil || !strings.Contains(out, "AGENT_INT") || !strings.Contains(out, "New specs committed successfully") || strings.Contains(out, "Session 2") {
			t.Fatalf("Ctrl+C must go to the agent, and the loop must commit the session and exit 0: %v\n%s", err, out)
		}
		show := exec.Command("git", "show", "--name-only", "--format=%s", "HEAD")
		show.Dir = dir
		if got, err := show.CombinedOutput(); err != nil || string(got) != "Add new specs from coach session 1\n\nspecs/sample/new.md\n" {
			t.Fatalf("session commit is wrong: %v\n%s", err, got)
		}
	})

	t.Run("coach SIGTERM without agent exits at once", func(t *testing.T) {
		// The session changes nothing, so the commit step ends at once and
		// SIGTERM arrives in the pause between sessions, when no child runs.
		// TestLoopCoachSignalDuringCommitWaitsForGit covers a signal during
		// the commit step.
		scripts := map[string]string{"claude": "#!/bin/sh\nexit 0\n"}
		out, err := run(t, builderLoopFixture(t, false), []string{"loop", "coach"}, scripts, map[string]os.Signal{"No new specs to commit": syscall.SIGTERM})
		if err != nil || !strings.Contains(out, "Exiting gracefully") || strings.Contains(out, "agent stopped") {
			t.Fatalf("coach loop must exit 0 at once on SIGTERM without an agent: %v\n%s", err, out)
		}
	})
}
