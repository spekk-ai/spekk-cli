package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// gitStageAndCommit stages all changes and commits with the given message.
// Returns true if a commit was created, false if nothing to commit.
func gitStageAndCommit(message string) (bool, error) {
	out, err := exec.Command("git", "status", "--porcelain").Output()
	if err != nil {
		return false, fmt.Errorf("git status failed: %w", err)
	}

	if strings.TrimSpace(string(out)) == "" {
		return false, nil
	}

	if err := exec.Command("git", "add", ".").Run(); err != nil {
		return false, fmt.Errorf("git add failed: %w", err)
	}

	if err := exec.Command("git", "commit", "-m", message).Run(); err != nil {
		return false, fmt.Errorf("git commit failed: %w", err)
	}

	return true, nil
}

// gitStageSpecsAndCommit stages spec-related changes and commits.
func gitStageSpecsAndCommit(message string) (bool, error) {
	out, err := exec.Command("git", "status", "--porcelain").Output()
	if err != nil {
		return false, fmt.Errorf("git status failed: %w", err)
	}

	status := string(out)
	if strings.TrimSpace(status) == "" {
		return false, nil
	}

	if !strings.Contains(status, "specs/") {
		return false, nil
	}

	if err := exec.Command("git", "add", "specs/").Run(); err != nil {
		return false, fmt.Errorf("git add failed: %w", err)
	}

	if err := exec.Command("git", "commit", "-m", message).Run(); err != nil {
		return false, fmt.Errorf("git commit failed: %w", err)
	}

	return true, nil
}

// stopHint is the start-up hint of the continuous builder loops.
const stopHint = "Ctrl+C interrupts the current build. Press it again to stop after this build."

// stopAfterBuildMessage is printed when a second Ctrl+C stops a continuous
// builder loop after the current build.
const stopAfterBuildMessage = "\nReceived SIGINT again. Stopping after this build..."

// formatLoopComplete reports the number of successful builds in this run.
func formatLoopComplete(count int64) string {
	noun := "assertions"
	if count == 1 {
		noun = "assertion"
	}
	return fmt.Sprintf("Builder loop complete. %d %s completed.", count, noun)
}

// agentStop serializes the two decisions that race in a loop that starts
// agents: the signal handler decides to stop, and the loop decides to start
// an agent. The loop holds launch from beginLaunch until the agent is
// registered in active (afterStart), and never while the agent runs. Thus a
// handler that stops the loop prevents every later start, and a handler that
// gets launch after a start sees the agent in active.
type agentStop struct {
	launch   sync.Mutex
	stopping bool
	// interrupted is set when SIGINT reaches the running agent, and reset
	// when the next agent starts.
	interrupted bool
	// stopOnSecondInterrupt is set by a continuous builder loop. Then a
	// second SIGINT to the same running agent sets afterBuild: the loop
	// finishes that build and then stops.
	stopOnSecondInterrupt bool
	afterBuild            bool
	// started is set by afterStart. Only the loop goroutine uses it.
	started bool
	active  *processHolder
}

func newAgentStop() *agentStop {
	s := &agentStop{}
	s.active = &processHolder{afterStart: func() {
		s.started = true
		s.launch.Unlock()
	}}
	return s
}

// beginLaunch locks launch and reports whether the loop can start an agent.
// When it returns true, the caller starts the agent with launchClaude and
// s.active, then calls endLaunch. When it returns false, the loop stops.
func (s *agentStop) beginLaunch() bool {
	s.launch.Lock()
	if s.stopping || s.afterBuild {
		s.launch.Unlock()
		return false
	}
	s.started = false
	s.interrupted = false
	return true
}

// endLaunch releases launch if the agent did not start, and reports whether
// a signal stopped the loop during the run of the agent.
func (s *agentStop) endLaunch() bool {
	if s.started {
		s.launch.Lock()
	}
	stopping := s.stopping
	s.launch.Unlock()
	return stopping
}

// handle sends sig to the running agent and reports whether an agent runs.
// If interrupt is true and an agent runs, the loop continues after the agent
// exits, unless the signal is a second interrupt that sets afterBuild. In
// all other cases the loop stops: no agent starts after handle.
func (s *agentStop) handle(sig os.Signal, interrupt bool) bool {
	s.launch.Lock()
	defer s.launch.Unlock()
	running := s.active.isSet()
	if !interrupt || !running {
		s.stopping = true
	}
	if interrupt && running {
		if s.interrupted && s.stopOnSecondInterrupt {
			s.afterBuild = true
		}
		s.interrupted = true
	}
	if running {
		s.active.signal(sig)
	}
	return running
}

// wasInterrupted reports whether SIGINT reached the agent of the last launch.
func (s *agentStop) wasInterrupted() bool {
	s.launch.Lock()
	defer s.launch.Unlock()
	return s.interrupted
}

// stopsAfterBuild reports whether a second interrupt asked the loop to stop
// after the current build.
func (s *agentStop) stopsAfterBuild() bool {
	s.launch.Lock()
	defer s.launch.Unlock()
	return s.afterBuild
}

// exitOnNextSignal waits for one more signal on sigCh, then exits at once
// with status 128 plus the signal number.
func exitOnNextSignal(sigCh <-chan os.Signal) {
	again := <-sigCh
	colorLog(colorYellow, fmt.Sprintf("\nReceived %s again. Exiting now.", again))
	code := 1
	if n, ok := again.(syscall.Signal); ok {
		code = 128 + int(n)
	}
	os.Exit(code)
}

// RunBuilderLoop runs the continuous builder loop.
func RunBuilderLoop(installDir string, exitWhenDone bool) {
	colorLog(colorCyan, "Starting Builder Loop...")
	colorLog(colorBlue, "This will continuously get next assertions and implement them.")
	colorLog(colorYellow, stopHint)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	stop := newAgentStop()
	stop.stopOnSecondInterrupt = true
	// steps is locked while the loop runs a child other than the builder
	// agent: spekk next, or the git commands of the commit step. When the
	// loop exits on a signal, it locks steps first, so it does not exit
	// while such a child still writes to the repository. A second signal
	// during this wait exits at once with status 128 + the signal number.
	var steps sync.Mutex
	var completed atomic.Int64
	exitAfterSteps := func() {
		steps.Lock()
		colorLog(colorGreen, formatLoopComplete(completed.Load()))
		os.Exit(0)
	}
	go func() {
		for sig := range sigCh {
			interrupt := sig == syscall.SIGINT
			if stop.handle(sig, interrupt) {
				if interrupt && !stop.stopsAfterBuild() {
					colorLog(colorYellow, "\nInterrupting current build...")
					continue
				}
				if interrupt {
					// The loop sees the stop after the commit step of
					// this build, and exits there.
					colorLog(colorYellow, stopAfterBuildMessage)
					exitOnNextSignal(sigCh)
				}
				// SIGTERM during a build: the agent stops first. The loop
				// sees the stop when launchClaude returns, and exits there
				// without the commit step.
				colorLog(colorYellow, fmt.Sprintf("\nReceived %s. Stopping the builder agent and waiting for it to exit...", sig))
			} else {
				colorLog(colorYellow, fmt.Sprintf("\nReceived %s. Exiting gracefully...", sig))
				go exitAfterSteps()
			}
			exitOnNextSignal(sigCh)
		}
	}()

	spekkBin := findSpekkBin()
	iteration := 0

	for {
		iteration++
		colorLog(colorBright, fmt.Sprintf("\n--- Builder Loop Iteration %d ---", iteration))

		// Get next assertion
		colorLog(colorBlue, "Getting next priority assertion...")

		steps.Lock()
		result, err := getNextAssertionForLoop(spekkBin)
		steps.Unlock()
		if err != nil {
			colorLog(colorYellow, "Parser error (transient). Retrying in 5s...")
			colorLog(colorYellow, "   "+err.Error())
			time.Sleep(5 * time.Second)
			continue
		}

		if result.Type == "complete" {
			if iteration == 1 && !exitWhenDone {
				colorLog(colorGreen, formatLoopComplete(0))
			}
			if exitWhenDone {
				colorLog(colorGreen, formatLoopComplete(completed.Load()))
				return
			}
			colorLog(colorGreen, "All assertions completed. Waiting for new work...")
			time.Sleep(5 * time.Second)
			continue
		}

		if result.Type == "none_eligible" {
			colorLog(colorYellow, result.Message+" Waiting...")
			time.Sleep(5 * time.Second)
			continue
		}

		if result.Type != "assertion" {
			colorLog(colorYellow, "Unexpected result type from parser. Retrying in 5s...")
			time.Sleep(5 * time.Second)
			continue
		}

		colorLog(colorGreen, fmt.Sprintf("Working on: %s (%s)", result.ID, result.Title))
		colorLog(colorBlue, fmt.Sprintf("   File: %s", result.File))
		colorLog(colorBlue, fmt.Sprintf("   Status: %s", result.Status))
		colorLog(colorBlue, fmt.Sprintf("   Priority: %d", result.Priority))

		// Launch builder agent
		colorLog(colorMagenta, "Launching Builder Agent...")

		opts := LaunchOptions{
			Agent:      "builder",
			InstallDir: installDir,
		}
		message, err := BuildActivationMessage(opts)
		if err != nil {
			colorLog(colorRed, fmt.Sprintf("Error building activation message: %s", err))
			os.Exit(1)
		}

		if !stop.beginLaunch() {
			exitAfterSteps()
		}
		success, launchErr := launchClaude(
			[]string{"--dangerously-skip-permissions", message},
			stop.active,
		)

		// If the start fails, the loop exits before endLaunch, so a signal
		// cannot make it exit 0 at the same time.
		if launchErr != nil {
			colorLog(colorRed, "Builder agent failed: "+launchErr.Error())
			os.Exit(1)
		}

		// A SIGTERM during the build stops the loop before the agent exits.
		// The interrupted build is not counted and not committed.
		if stop.endLaunch() {
			colorLog(colorYellow, "Builder agent stopped")
			exitAfterSteps()
		}

		// A build that Ctrl+C interrupted does not count, whatever the exit
		// status of the agent.
		if stop.wasInterrupted() {
			colorLog(colorYellow, "Builder agent was interrupted")
		} else if success {
			colorLog(colorGreen, "Builder agent completed work")
			completed.Add(1)
		} else {
			colorLog(colorRed, "Builder agent exited with error")
		}

		// Commit changes. The log line comes after the lock, so a caller
		// that sees it knows that an interrupt waits for the commit step.
		steps.Lock()
		colorLog(colorBlue, "Committing changes...")
		commitMsg := fmt.Sprintf("Complete %s\n\n%s", result.ID, result.Title)
		committed, commitErr := gitStageAndCommit(commitMsg)
		steps.Unlock()
		if commitErr != nil {
			colorLog(colorRed, "Git operations failed: "+commitErr.Error())
		} else if committed {
			colorLog(colorGreen, "Changes committed successfully")
		} else {
			colorLog(colorYellow, "No changes to commit")
		}

		// A second Ctrl+C during the build stops the loop here, after the
		// commit step.
		if stop.stopsAfterBuild() {
			exitAfterSteps()
		}

		// Brief pause
		colorLog(colorBlue, "Preparing for next iteration...")
		time.Sleep(500 * time.Millisecond)
	}
}

// RunCoachLoop runs the continuous coach loop.
func RunCoachLoop(installDir string) {
	colorLog(colorCyan, "Starting Coach Loop...")
	colorLog(colorBlue, "This will launch the coach agent for interactive spec creation.")
	colorLog(colorYellow, "Press Ctrl+C to exit gracefully.")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	stop := newAgentStop()
	// steps is locked while the spec commit step runs. As in RunBuilderLoop,
	// the exit on a signal locks steps first, so the loop does not exit
	// while a git child still writes to the repository.
	var steps sync.Mutex
	exitAfterSteps := func() {
		steps.Lock()
		os.Exit(0)
	}
	// interrupted is set when the signal that stops the loop is SIGINT.
	var interrupted atomic.Bool
	go func() {
		sig := <-sigCh
		// No agent starts after the signal. A signal during a session goes
		// to the agent, and the loop sees the stop when launchClaude
		// returns. After SIGTERM it exits there without the commit step.
		// After SIGINT it runs the commit step for the session first. When
		// no agent runs, the loop exits when the commit step is not running.
		interrupted.Store(sig == syscall.SIGINT)
		if stop.handle(sig, false) {
			colorLog(colorYellow, fmt.Sprintf("\nReceived %s. Stopping the coach agent and waiting for it to exit...", sig))
		} else {
			colorLog(colorYellow, fmt.Sprintf("\nReceived %s. Exiting gracefully...", sig))
			go exitAfterSteps()
		}
		exitOnNextSignal(sigCh)
	}()

	session := 0

	for {
		session++
		colorLog(colorBright, fmt.Sprintf("\n--- Coach Loop Session %d ---", session))

		// Launch coach agent
		colorLog(colorMagenta, "Launching Coach Agent...")

		opts := LaunchOptions{
			Agent:      "coach",
			InstallDir: installDir,
		}
		message, err := BuildActivationMessage(opts)
		if err != nil {
			colorLog(colorRed, fmt.Sprintf("Error building activation message: %s", err))
			os.Exit(1)
		}

		if !stop.beginLaunch() {
			exitAfterSteps()
		}
		success, launchErr := launchClaude(
			[]string{"--dangerously-skip-permissions", message},
			stop.active,
		)

		if launchErr != nil {
			colorLog(colorRed, "Coach agent failed: "+launchErr.Error())
			os.Exit(1)
		}

		stopped := stop.endLaunch()
		if stopped && !interrupted.Load() {
			colorLog(colorYellow, "Coach agent stopped")
			os.Exit(0)
		}

		if success {
			colorLog(colorGreen, "Coach session completed")
		} else {
			colorLog(colorRed, "Coach agent exited with error")
		}

		// Commit spec changes. The log line comes after the lock, so a
		// caller that sees it knows that a signal waits for the commit step.
		steps.Lock()
		colorLog(colorBlue, "Checking for new specs to commit...")
		commitMsg := fmt.Sprintf("Add new specs from coach session %d", session)
		committed, commitErr := gitStageSpecsAndCommit(commitMsg)
		steps.Unlock()
		if commitErr != nil {
			colorLog(colorRed, "Git operations failed: "+commitErr.Error())
		} else if committed {
			colorLog(colorGreen, "New specs committed successfully")
		} else {
			colorLog(colorYellow, "No new specs to commit")
		}

		// Ctrl+C during the session: its specs are committed, and no
		// other session starts.
		if stopped {
			colorLog(colorYellow, "Coach loop stopped")
			os.Exit(0)
		}

		// Brief pause
		time.Sleep(500 * time.Millisecond)
	}
}

// getNextAssertionForLoop calls the parser without filters.
func getNextAssertionForLoop(spekkBin string) (*AssertionResult, error) {
	cmd := exec.Command(spekkBin, "next")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("parser command failed: %w", err)
	}

	var result AssertionResult
	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("malformed JSON from parser: %w", err)
	}
	return &result, nil
}
