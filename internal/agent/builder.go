package agent

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/spekk-ai/spekk-cli/internal/cli"
)

// specIDRe matches valid spec/assertion IDs: lowercase alphanumeric and hyphens.
var specIDRe = regexp.MustCompile(`^[a-z0-9-]+$`)

// ValidateSpecOrAssertionID checks that a spec or assertion ID contains only
// valid characters (lowercase letters, digits, hyphens). This prevents prompt
// injection when IDs are interpolated into activation messages.
func ValidateSpecOrAssertionID(flagName, value string) error {
	if value == "" {
		return nil
	}
	if !specIDRe.MatchString(value) {
		return fmt.Errorf("invalid %s value %q: must contain only lowercase letters, digits, and hyphens (a-z, 0-9, -)", flagName, value)
	}
	return nil
}

// ANSI color codes for console output.
const (
	colorReset   = "\033[0m"
	colorBright  = "\033[1m"
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorBlue    = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan    = "\033[36m"
)

func colorLog(color, message string) {
	fmt.Printf("%s%s%s\n", color, message, colorReset)
}

// BuilderFlags defines the flag set for the builder CLI.
var BuilderFlags = cli.FlagSet{
	"once":         {Names: []string{"--once"}, Type: cli.BoolFlag},
	"exitWhenDone": {Names: []string{"--exit-when-done"}, Type: cli.BoolFlag},
	"dryRun":       {Names: []string{"--dry-run", "-d"}, Type: cli.BoolFlag},
	"confirm":      {Names: []string{"--confirm", "-c"}, Type: cli.BoolFlag},
	"interactive":  {Names: []string{"--interactive", "-i"}, Type: cli.BoolFlag},
	"spec":         {Names: []string{"--spec", "-s"}, Type: cli.StringFlag},
	"assertion":    {Names: []string{"--assertion"}, Type: cli.StringFlag},
	"help":         {Names: []string{"--help", "-h"}, Type: cli.BoolFlag},
}

// BuilderConfig holds parsed builder options.
type BuilderConfig struct {
	Once         bool
	ExitWhenDone bool
	DryRun       bool
	Confirm      bool
	Interactive  bool
	Spec         string
	Assertion    string
	InstallDir   string
}

// ParseBuilderFlags parses args into a BuilderConfig.
func ParseBuilderFlags(args []string) BuilderConfig {
	parsed := cli.ParseFlags(args, BuilderFlags)
	return BuilderConfig{
		Once:         parsed.Bool("once"),
		ExitWhenDone: parsed.Bool("exitWhenDone"),
		DryRun:       parsed.Bool("dryRun"),
		Confirm:      parsed.Bool("confirm"),
		Interactive:  parsed.Bool("interactive"),
		Spec:         parsed.String("spec"),
		Assertion:    parsed.String("assertion"),
	}
}

// argError returns the first argument error that the shared parser reports for
// the flags of an agent. The parser does not know the skill name at skillIndex,
// the one positional argument that the builder and the observer take, so it does
// not see it here. A skillIndex of -1 means that args has no skill name.
func argError(args []string, skillIndex int, flags cli.FlagSet) error {
	if skillIndex >= 0 {
		args = slices.Delete(slices.Clone(args), skillIndex, skillIndex+1)
	}
	return cli.ParseFlags(args, flags).Err
}

// ExtractSkillArg returns the first positional (non-flag) argument
// from the args list, skipping known builder flags and their values.
func ExtractSkillArg(args []string) string {
	return ExtractSkillArgFromFlagSet(args, BuilderFlags)
}

// ExtractSkillArgFromFlagSet returns the first positional (non-flag) argument
// from the args list, skipping known flags (and string-flag values) for the given flag set.
func ExtractSkillArgFromFlagSet(args []string, flags cli.FlagSet) string {
	if i := skillArgIndex(args, flags); i >= 0 {
		return args[i]
	}
	return ""
}

// skillArgIndex returns the index of the first positional argument, or -1
// when there is none. An empty argument is positional: a script with an
// unset variable gives an empty name, which is not the same as no name.
func skillArgIndex(args []string, flags cli.FlagSet) int {
	flagStrings := make(map[string]bool)
	stringFlags := make(map[string]bool)

	for _, def := range flags {
		for _, f := range def.Names {
			flagStrings[f] = true
			if def.Type == cli.StringFlag {
				stringFlags[f] = true
			}
		}
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if flagStrings[arg] {
			if stringFlags[arg] {
				i++ // skip value
			}
			continue
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		return i
	}
	return -1
}

// AssertionResult represents a parsed assertion from the parser.
type AssertionResult struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	File     string `json:"file"`
	Priority int    `json:"priority"`
	Status   string `json:"status"`
	Message  string `json:"message"`
	Spec     *struct {
		ID string `json:"id"`
	} `json:"spec"`
}

// BuildSpekkNextCommand builds the command args for getting the next assertion.
func BuildSpekkNextCommand(spekkBin string, cfg BuilderConfig) []string {
	args := []string{spekkBin, "next"}
	if cfg.Spec != "" {
		args = append(args, "--spec", cfg.Spec)
	}
	if cfg.Assertion != "" {
		args = append(args, "--assertion", cfg.Assertion)
	}
	return args
}

// getNextAssertion calls the parser to get the next assertion.
func getNextAssertion(spekkBin string, cfg BuilderConfig) (*AssertionResult, error) {
	cmdArgs := BuildSpekkNextCommand(spekkBin, cfg)
	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	out, err := cmd.Output()
	if err != nil {
		// Try to parse stdout from the error
		if exitErr, ok := err.(*exec.ExitError); ok {
			if len(out) > 0 {
				var result AssertionResult
				if jsonErr := json.Unmarshal(out, &result); jsonErr == nil {
					return &result, nil
				}
			}
			_ = exitErr
		}
		return nil, fmt.Errorf("failed to get next assertion: %w", err)
	}

	var result AssertionResult
	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("failed to parse assertion JSON: %w", err)
	}
	return &result, nil
}

// checkFilterIDs returns an error that names the --spec or --assertion ID
// that is not in the spec tree. spekk next answers "complete" for such an ID,
// so the loop would wait forever for work that cannot arrive.
//
// When the tree cannot be read, no ID can be checked. The command then prints
// the cause and continues, and the loop reports and retries the same error.
func checkFilterIDs(spekkBin string, cfg BuilderConfig) error {
	if cfg.Spec == "" && cfg.Assertion == "" {
		return nil
	}
	type item struct {
		ID string `json:"id"`
	}
	var tree struct {
		Specs      []item `json:"specs"`
		Assertions []item `json:"assertions"`
	}
	// stderr says why the tree cannot be read, or that the parser skipped a
	// malformed spec file: a skipped file is one reason for a missing ID.
	var stderr strings.Builder
	cmd := exec.Command(spekkBin, "next", "--raw")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err == nil {
		err = json.Unmarshal(out, &tree)
	}
	if err != nil {
		colorLog(colorYellow, strings.TrimSpace(fmt.Sprintf("Cannot check the --spec and --assertion IDs: %s\n%s", err, stderr.String())))
		return nil
	}
	unknown := func(kind, id string) error {
		return errors.New(strings.TrimSpace(fmt.Sprintf("no %s has the ID %q.\n%s", kind, id, stderr.String())))
	}
	if cfg.Spec != "" && !slices.Contains(tree.Specs, item{cfg.Spec}) {
		return unknown("spec", cfg.Spec)
	}
	if cfg.Assertion != "" && !slices.Contains(tree.Assertions, item{cfg.Assertion}) {
		return unknown("assertion", cfg.Assertion)
	}
	return nil
}

// displayAssertion prints assertion details with colored output.
func displayAssertion(a *AssertionResult) {
	colorLog(colorGreen, fmt.Sprintf("Assertion: %s", a.ID))
	colorLog(colorBlue, fmt.Sprintf("   Title: %s", a.Title))
	colorLog(colorBlue, fmt.Sprintf("   File: %s", a.File))
	colorLog(colorBlue, fmt.Sprintf("   Priority: %d", a.Priority))
	colorLog(colorBlue, fmt.Sprintf("   Status: %s", a.Status))
	if a.Spec != nil {
		colorLog(colorBlue, fmt.Sprintf("   Spec: %s", a.Spec.ID))
	}
}

// askConfirmation prompts the user for y/n/q and returns "proceed", "skip", or "quit".
func askConfirmation(message string) string {
	fmt.Printf("%s [y/n/q]: ", message)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
		switch answer {
		case "q":
			return "quit"
		case "n":
			return "skip"
		default:
			return "proceed"
		}
	}
	return "quit"
}

// findSpekkBin returns the path to the spekk binary (self).
func findSpekkBin() string {
	exe, err := os.Executable()
	if err != nil {
		return "spekk"
	}
	return exe
}

type processHolder struct {
	mu         sync.Mutex
	process    *os.Process
	afterStart func()
}

func (ph *processHolder) set(p *os.Process) {
	ph.mu.Lock()
	defer ph.mu.Unlock()
	ph.process = p
}

func (ph *processHolder) signal(sig os.Signal) {
	ph.mu.Lock()
	defer ph.mu.Unlock()
	if ph.process != nil {
		ph.process.Signal(sig)
	}
}

func (ph *processHolder) isSet() bool {
	ph.mu.Lock()
	defer ph.mu.Unlock()
	return ph.process != nil
}

// launchClaude spawns the claude CLI with the given args and inherited stdio.
// Returns true if claude exited successfully.
// holder receives the started process for SIGINT forwarding.
func launchClaude(claudeArgs []string, holder *processHolder) (bool, error) {
	cmd := exec.Command("claude", claudeArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if holder != nil {
		holder.mu.Lock()
	}
	if err := cmd.Start(); err != nil {
		if holder != nil {
			holder.mu.Unlock()
		}
		if isNotFound(err) {
			colorLog(colorRed, "Error: Claude Code CLI not found. Please install Claude Code first.")
			colorLog(colorBlue, "Visit: https://claude.ai/code for installation instructions.")
			os.Exit(1)
		}
		return false, fmt.Errorf("error launching Claude Code: %w", err)
	}

	if holder != nil {
		if holder.afterStart != nil {
			holder.afterStart()
		}
		holder.process = cmd.Process
		holder.mu.Unlock()
	}

	err := cmd.Wait()

	if holder != nil {
		holder.set(nil)
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			colorLog(colorYellow, fmt.Sprintf("Claude Code exited with code %d", exitErr.ExitCode()))
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// RunBuilder is the main entry point for the builder agent.
func RunBuilder(args []string, installDir string) {
	cfg := ParseBuilderFlags(args)
	cfg.InstallDir = installDir
	// spekk next returns the same assertion again for --assertion, also when it
	// is done, so a loop would build it until it is stopped (assertion-flag).
	if cfg.Assertion != "" {
		cfg.Once = true
	}

	sr := &cli.SkillResolver{
		Cwd:        cwd(),
		InstallDir: installDir,
	}
	skillName := ExtractSkillArg(args)
	isSkillRun := sr.ResolveSkill("builder", skillName) != nil

	// Validate spec/assertion flags before any interpolation. A skill run
	// ignores these flags, so it does not check them
	// (builder-skill-run-flags).
	if !isSkillRun {
		if err := ValidateSpecOrAssertionID("--spec", cfg.Spec); err != nil {
			colorLog(colorRed, fmt.Sprintf("Error: %s", err))
			os.Exit(1)
		}
		if err := ValidateSpecOrAssertionID("--assertion", cfg.Assertion); err != nil {
			colorLog(colorRed, fmt.Sprintf("Error: %s", err))
			os.Exit(1)
		}
	}

	// Handle help
	if hasHelp(args) {
		ShowHelp(installDir, "builder")
		return
	}

	// The parser drops an argument that it cannot read. A dropped scope flag
	// would start a wider build (builder-argument-errors-exit).
	skillIndex := skillArgIndex(args, BuilderFlags)
	if err := argError(args, skillIndex, BuilderFlags); err != nil {
		colorLog(colorRed, fmt.Sprintf("Error: %s\nRun `spekk builder --help` for usage.", err))
		os.Exit(1)
	}

	// A name that is not a builder skill is an error. It must not fall
	// back to the build loop (builder-unknown-skill-exits).
	if skillIndex >= 0 && !isSkillRun {
		colorLog(colorRed, fmt.Sprintf("Error: %s", UnknownSkillError(sr, "builder", skillName)))
		os.Exit(1)
	}

	// Skill subcommand. A skill run launches the agent once, after the
	// signal handler below is set up (builder-skill-run-signals).
	skillMessage := ""
	if isSkillRun {
		if !cfg.DryRun {
			colorLog(colorCyan, fmt.Sprintf("Starting Builder Agent with skill: %s", skillName))
		}
		opts := LaunchOptions{
			Agent:      "builder",
			InstallDir: installDir,
		}
		message, err := BuildActivationMessage(opts)
		if err != nil {
			colorLog(colorRed, fmt.Sprintf("Error: %s", err))
			os.Exit(1)
		}
		skillMsg, err := BuildSkillMessage(installDir, "builder", skillName, args)
		if err != nil {
			colorLog(colorRed, fmt.Sprintf("Error: %s", err))
			os.Exit(1)
		}
		skillMessage = message + skillMsg
	}

	// A dry run of a skill run names the skill and starts no agent. It
	// returns before the signal handler is set up (builder-skill-run-flags).
	if cfg.DryRun && skillMessage != "" {
		colorLog(colorCyan, fmt.Sprintf("Dry run - would run builder skill: %s", skillName))
		return
	}

	// Manage SIGINT, and SIGTERM during a build. An interactive session ends
	// this handler before it starts claude.
	stop := newAgentStop()
	// A second SIGINT during a build sets afterBuild, also in --once: the
	// command waits for the agent, and a further signal exits at once.
	stop.stopOnSecondInterrupt = true
	var completed atomic.Int64

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	handlerDone := make(chan struct{})
	go func() {
		defer close(handlerDone)
		for sig := range sigCh {
			if sig == syscall.SIGTERM {
				if stop.handle(sig, false) {
					// The loop sees the stop when launchClaude returns, and
					// exits there.
					colorLog(colorYellow, fmt.Sprintf("\nReceived %s. Stopping the builder agent and waiting for it to exit...", sig))
					exitOnNextSignal(sigCh)
				}
				// No agent runs: SIGTERM ends the process, as before.
				signal.Reset(syscall.SIGTERM)
				p, err := os.FindProcess(os.Getpid())
				if err == nil {
					err = p.Signal(sig)
				}
				if err != nil {
					colorLog(colorRed, "Cannot end on SIGTERM: "+err.Error())
					os.Exit(128 + int(syscall.SIGTERM))
				}
				select {}
			}
			if stop.handle(sig, true) {
				if !stop.stopsAfterBuild() {
					colorLog(colorYellow, "\nInterrupting current build...")
					continue
				}
				// The loop sees the stop after this build, and exits there.
				colorLog(colorYellow, stopAfterBuildMessage)
				exitOnNextSignal(sigCh)
			} else {
				colorLog(colorYellow, "\nReceived SIGINT. Exiting gracefully...")
				if !cfg.Once && !cfg.Interactive && skillMessage == "" {
					colorLog(colorGreen, formatLoopComplete(completed.Load()))
				}
				os.Exit(0)
			}
		}
	}()

	// An ID that does not exist is an error, before any loop or agent
	// starts (spec-flag, assertion-flag). A skill run ignores both flags.
	if !isSkillRun {
		if err := checkFilterIDs(findSpekkBin(), cfg); err != nil {
			colorLog(colorRed, fmt.Sprintf("Error: %s", err))
			os.Exit(1)
		}
	}

	// Interactive mode: suppress SIGINT, let claude handle it. A signal that
	// the handler already has ends the command here, before claude starts.
	if cfg.Interactive && skillMessage == "" {
		signal.Stop(sigCh)
		close(sigCh)
		<-handlerDone
		signal.Ignore(syscall.SIGINT)
		launchInteractiveBuilder(cfg)
		return
	}

	if skillMessage != "" {
		// Like --once: a signal goes to the agent, and the command waits
		// for it.
		if !stop.beginLaunch() {
			// The signal handler ends the process.
			select {}
		}
		success, err := launchClaude([]string{"--dangerously-skip-permissions", skillMessage}, stop.active)
		if stop.endLaunch() {
			colorLog(colorYellow, "Builder agent stopped")
			os.Exit(1)
		}
		if err != nil {
			colorLog(colorRed, fmt.Sprintf("Error: %s", err))
			os.Exit(1)
		}
		if stop.wasInterrupted() {
			// A skill run that Ctrl+C interrupted does not succeed, also
			// when the agent exits 0.
			colorLog(colorYellow, "Builder agent was interrupted")
			os.Exit(1)
		}
		if !success {
			colorLog(colorYellow, "Skill run did not succeed.")
			os.Exit(1)
		}
		colorLog(colorGreen, "Builder agent completed skill work")
		return
	}

	// Mode banner
	if cfg.DryRun {
		colorLog(colorCyan, "Dry run - showing what would be built...")
	} else if cfg.Once {
		colorLog(colorCyan, "Starting Builder Agent (single build)...")
	} else {
		colorLog(colorCyan, "Starting Builder Agent (continuous mode)...")
		colorLog(colorYellow, stopHint)
	}

	spekkBin := findSpekkBin()
	iteration := 0

	for {
		iteration++

		if !cfg.Once {
			colorLog(colorBright, fmt.Sprintf("\n--- Iteration %d ---", iteration))
		}

		colorLog(colorBlue, "Getting next assertion...")

		result, err := getNextAssertion(spekkBin, cfg)
		if err != nil {
			if cfg.Once {
				colorLog(colorRed, err.Error())
				os.Exit(1)
			}
			colorLog(colorYellow, "Parser error (transient). Retrying in 5s...")
			colorLog(colorYellow, "   "+err.Error())
			time.Sleep(5 * time.Second)
			continue
		}

		// Handle result types
		if result.Type == "complete" {
			if cfg.Once {
				colorLog(colorGreen, "No assertions to work on.")
				os.Exit(0)
			}
			if iteration == 1 && !cfg.ExitWhenDone {
				colorLog(colorGreen, formatLoopComplete(0))
			}
			if cfg.ExitWhenDone {
				colorLog(colorGreen, formatLoopComplete(completed.Load()))
				return
			}
			colorLog(colorGreen, "All assertions completed. Waiting for new work...")
			time.Sleep(5 * time.Second)
			continue
		}

		if result.Type == "none_eligible" {
			if cfg.Once {
				colorLog(colorYellow, result.Message)
				os.Exit(0)
			}
			colorLog(colorYellow, result.Message+" Waiting...")
			time.Sleep(5 * time.Second)
			continue
		}

		if result.Type == "error" {
			if cfg.Once {
				colorLog(colorRed, result.Message)
				os.Exit(1)
			}
			colorLog(colorYellow, "Parser returned error (transient). Retrying in 5s...")
			colorLog(colorYellow, "   "+result.Message)
			time.Sleep(5 * time.Second)
			continue
		}

		if result.Type != "assertion" {
			if cfg.Once {
				colorLog(colorRed, "Unexpected result from parser")
				os.Exit(1)
			}
			colorLog(colorYellow, "Unexpected result type from parser. Retrying in 5s...")
			time.Sleep(5 * time.Second)
			continue
		}

		displayAssertion(result)

		// Dry run: display and exit
		if cfg.DryRun {
			colorLog(colorCyan, "\n(Dry run - no build performed)")
			os.Exit(0)
		}

		// Confirm before building
		if cfg.Confirm {
			answer := askConfirmation("Build this assertion?")
			switch answer {
			case "quit":
				colorLog(colorYellow, "Exiting builder.")
				os.Exit(0)
			case "skip":
				colorLog(colorBlue, "Skipping assertion...")
				if cfg.Once {
					os.Exit(0)
				}
				continue
			}
		}

		// Build the assertion
		colorLog(colorMagenta, "Launching Claude Code Builder Agent...")

		opts := LaunchOptions{
			Agent:      "builder",
			InstallDir: installDir,
		}
		message, err := BuildActivationMessage(opts)
		if err != nil {
			colorLog(colorRed, fmt.Sprintf("Error: %s", err))
			os.Exit(1)
		}

		// Add filter override if spec/assertion flags are set
		if cfg.Spec != "" || cfg.Assertion != "" {
			cmdArgs := BuildSpekkNextCommand(spekkBin, cfg)
			override := fmt.Sprintf("**IMPORTANT: Use this command instead of the default `spekk next`:**\n\n```bash\n%s\n```\n\nThis ensures you work on the correct assertion based on the user's filter.\n\n---\n\n",
				strings.Join(cmdArgs, " "))
			message = override + message
		}

		if !stop.beginLaunch() {
			// The signal handler ends the process.
			select {}
		}
		success, launchErr := launchClaude(
			[]string{"--dangerously-skip-permissions", message},
			stop.active,
		)
		if stop.endLaunch() {
			colorLog(colorYellow, "Builder agent stopped")
			if cfg.Once {
				// The stopped build did not finish.
				os.Exit(1)
			}
			colorLog(colorGreen, formatLoopComplete(completed.Load()))
			os.Exit(0)
		}

		// An agent that cannot start ends the builder, also in a continuous
		// loop. A retry would start the same failing agent again forever.
		if launchErr != nil {
			colorLog(colorRed, "Build failed: "+launchErr.Error())
			os.Exit(1)
		} else if stop.wasInterrupted() && (success || cfg.Once) {
			// A build that Ctrl+C interrupted does not count, also when the
			// agent exits 0, and --once exits 1. A failed build in a
			// continuous loop keeps its message below.
			colorLog(colorYellow, "Builder agent was interrupted")
			success = false
		} else if success {
			colorLog(colorGreen, "Builder agent completed work")
			if !cfg.Once {
				completed.Add(1)
			}
		} else {
			colorLog(colorYellow, "Build did not succeed.")
		}

		if cfg.Once {
			if success {
				os.Exit(0)
			}
			os.Exit(1)
		}

		// A second Ctrl+C during the build stops the loop after it.
		if stop.stopsAfterBuild() {
			colorLog(colorGreen, formatLoopComplete(completed.Load()))
			os.Exit(0)
		}

		// Brief pause before next iteration
		colorLog(colorBlue, "Checking for more work...")
		time.Sleep(1 * time.Second)
	}
}

// launchInteractiveBuilder launches claude in interactive mode with --system-prompt.
func launchInteractiveBuilder(cfg BuilderConfig) {
	colorLog(colorCyan, "Starting Builder Agent (interactive mode)...")
	colorLog(colorYellow, "Ctrl+C interrupts the current action. Use /exit to end the session.")

	opts := LaunchOptions{
		Agent:      "builder",
		InstallDir: cfg.InstallDir,
	}
	message, err := BuildActivationMessage(opts)
	if err != nil {
		colorLog(colorRed, fmt.Sprintf("Error: %s", err))
		os.Exit(1)
	}

	// Add filter hint if provided
	if cfg.Spec != "" || cfg.Assertion != "" {
		spekkBin := findSpekkBin()
		cmdArgs := BuildSpekkNextCommand(spekkBin, cfg)
		hint := fmt.Sprintf("**Note: When you run the spekk next command, use these filters:**\n\n```bash\n%s\n```\n\n---\n\n",
			strings.Join(cmdArgs, " "))
		message = hint + message
	}

	// Interactive mode: use --system-prompt so claude waits for user input
	success, launchErr := launchClaude(
		[]string{"--dangerously-skip-permissions", "--system-prompt", message},
		nil,
	)

	if launchErr != nil {
		colorLog(colorRed, fmt.Sprintf("Error: %s", launchErr))
		os.Exit(1)
	}
	if !success {
		colorLog(colorYellow, "Builder agent session did not succeed.")
		os.Exit(1)
	}
	colorLog(colorGreen, "Builder agent session ended")
}

func hasHelp(args []string) bool {
	for _, a := range args {
		if a == "--help" || a == "-h" || a == "help" {
			return true
		}
	}
	return false
}
