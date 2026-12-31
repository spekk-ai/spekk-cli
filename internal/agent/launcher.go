// Package agent provides shared agent launching functionality.
package agent

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/spekk-ai/spekk-cli/internal/cli"
)

// LaunchOptions configures agent launching behavior.
type LaunchOptions struct {
	Agent      string
	InstallDir string
	SkillName  string
	SkillArgs  []string
	// ExtraMessage is appended to the activation message (e.g., skill content).
	ExtraMessage string
}

// BuildActivationMessage constructs the full message for the agent,
// including optional skill activation.
func BuildActivationMessage(opts LaunchOptions) (string, error) {
	resolver := &cli.PromptResolver{
		Cwd: cwd(),
	}

	message, err := resolver.CreateActivationMessage(opts.Agent)
	if err != nil {
		return "", err
	}

	if opts.ExtraMessage != "" {
		message += opts.ExtraMessage
	}

	return message, nil
}

// BuildSkillMessage builds skill activation content to append to the base message.
func BuildSkillMessage(installDir, agent, subcommand string, args []string) (string, error) {
	sr := &cli.SkillResolver{
		Cwd:        cwd(),
		InstallDir: installDir,
	}

	skill := sr.ResolveSkill(agent, subcommand)
	if skill == nil {
		return "", nil
	}

	var sb strings.Builder
	sb.WriteString("\n\n---\n\n**Skill Activation: `spekk " + agent + " " + subcommand + "`**\n\n")
	sb.WriteString("The user has launched you with a skill active via `spekk " + agent + " " + subcommand + "`.\n")
	sb.WriteString("Follow the inlined skill workflow below immediately — do not wait for trigger detection.\n")
	sb.WriteString("\n<skill-content>\n" + sanitizeSkillContent(skill.Content) + "\n</skill-content>\n")

	// Handle meeting-specific transcript argument
	if subcommand == "meeting" && len(args) > 1 {
		transcriptFile := args[1]
		resolvedPath := resolvePath(transcriptFile)
		info, err := os.Stat(resolvedPath)
		if err != nil {
			return "", fmt.Errorf("Transcript file not found: %s", resolvedPath)
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("path is not a regular file: %s", resolvedPath)
		}
		data, err := os.ReadFile(resolvedPath)
		if err != nil {
			return "", fmt.Errorf("Transcript file not found: %s", resolvedPath)
		}
		sb.WriteString(fmt.Sprintf("\nThe user provided a transcript file: %s\n", transcriptFile))
		sb.WriteString("\n<transcript>\n" + string(data) + "\n</transcript>\n")
		sb.WriteString("\nProcess this transcript now.\n")
	} else if subcommand == "meeting" {
		sb.WriteString("\nNo transcript file was provided. Ask the user to paste or provide their meeting transcript.\n")
	}

	return sb.String(), nil
}

// Launch spawns the `claude` CLI with the given message and inherited stdio.
// extraArgs go before the message. It forwards SIGINT and preserves the exit
// code.
func Launch(message string, extraArgs ...string) error {
	args := append([]string{"--dangerously-skip-permissions"}, extraArgs...)
	cmd := exec.Command("claude", append(args, message)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		if isNotFound(err) {
			fmt.Fprintln(os.Stderr, "Error: Claude Code CLI not found. Please install Claude Code first.")
			fmt.Fprintln(os.Stderr, "Visit: https://claude.ai/code for installation instructions.")
			os.Exit(1)
		}
		return fmt.Errorf("Error launching Claude Code: %w", err)
	}

	// Forward SIGINT to child process
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT)
	go func() {
		for range sigCh {
			if cmd.Process != nil {
				cmd.Process.Signal(syscall.SIGINT)
			}
		}
	}()

	err := cmd.Wait()
	signal.Stop(sigCh)

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		return err
	}

	return nil
}

// agentHelpExtras supplies agent-specific OPTIONS and EXAMPLES blocks
// that get inserted into the shared help template. Agents not listed here
// fall back to the default skill-only template.
var agentHelpExtras = map[string]struct {
	Options  string
	Examples string
}{
	"builder": {
		Options: `  --once                 Build one assertion, then exit
  --exit-when-done       Exit after the last assertion in continuous mode
  --dry-run, -d          Print what would run and exit; start no agent
  --spec, -s <id>        Build only the assertions of this spec
  --assertion <id>       Build this assertion one time, whatever its status
  --confirm, -c          Ask before each build
  --interactive, -i      Work with the builder in one interactive session
  A skill run honors only --once and --dry-run.
`,
		Examples: `  spekk builder                           # Implement the ready assertions, one at a time
  spekk builder --dry-run                 # Print the next assertion, build nothing
  spekk builder --exit-when-done          # Exit after the last assertion
  spekk builder review                    # Review what was built, in a fresh session
`,
	},
	"observer": {
		Options: `  --quiet                Preference for minimal output (Claude agent decides)
  --mcp-config <file>    Load the MCP servers in <file> for this run only
`,
		Examples: `  spekk observer                          # Scan recent change; file at most one observation
  spekk observer coverage-gap             # Launch observer with coverage-gap skill
  spekk observer --quiet                  # Observer with quiet preference
`,
	},
}

// SkillNames returns the names of the skills that the resolver finds for an
// agent in all layers. Each name is the one a user types: the legacy alias, or
// else the InvocationName of the skill. A name appears once.
func SkillNames(sr *cli.SkillResolver, agent string) []string {
	reverseAliases := make(map[string]string)
	for alias, stem := range sr.ListAliases(agent) {
		reverseAliases[stem] = alias
	}
	var names []string
	for _, s := range sr.ListSkills(agent) {
		name := s.Name
		if alias, ok := reverseAliases[s.Name]; ok {
			name = alias
		} else if skill := sr.ResolveSkill(agent, s.Name); skill != nil {
			name = sr.InvocationName(agent, skill)
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// UnknownSkillError says that no skill of the agent has the name, and lists
// the skills that the resolver finds. The agent commands print it and exit 1,
// so that a mistyped name does not start a default run.
func UnknownSkillError(sr *cli.SkillResolver, agent, name string) error {
	available := ""
	if names := SkillNames(sr, agent); len(names) > 0 {
		available = fmt.Sprintf("\nAvailable %s skills: %s", agent, strings.Join(names, ", "))
	}
	return fmt.Errorf("no %s skill has the name %q.%s\nRun `spekk %s --help` for usage.", agent, name, available, agent)
}

// ShowHelp displays agent help with available skills.
func ShowHelp(installDir, agent string) {
	fmt.Print(buildHelpText(installDir, agent))
}

// buildHelpText constructs the help string for an agent: dynamic skill listing
// (from all resolver layers, deduped) plus agent-specific options/examples
// when registered in agentHelpExtras.
func buildHelpText(installDir, agent string) string {
	sr := &cli.SkillResolver{
		Cwd:        cwd(),
		InstallDir: installDir,
	}

	var skillLines string
	if names := SkillNames(sr, agent); len(names) > 0 {
		skillLines = "  " + strings.Join(names, "\n  ")
	} else {
		skillLines = "  (none found)"
	}

	displayName := agent
	if agent != "" {
		displayName = strings.ToUpper(agent[:1]) + agent[1:]
	}

	extras := agentHelpExtras[agent]
	optionsBlock := extras.Options + "  --help, -h             Show this help message"

	examplesBlock := extras.Examples
	if examplesBlock == "" {
		examplesBlock = fmt.Sprintf(`  spekk %s                          # Launch interactive %s
  spekk %s meeting                  # Launch %s with meeting skill active
  spekk %s meeting notes.txt        # Process a transcript file
`, agent, agent, agent, agent, agent)
	}

	return fmt.Sprintf(`
spekk %s - Launch the %s Agent

USAGE:
  spekk %s [SKILL] [OPTIONS]

AVAILABLE SKILLS:
%s

OPTIONS:
%s

EXAMPLES:
%s`, agent, displayName, agent, skillLines, optionsBlock, examplesBlock)
}

func homeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

func cwd() string {
	d, _ := os.Getwd()
	return d
}

func resolvePath(p string) string {
	if strings.HasPrefix(p, "~/") || p == "~" {
		home := homeDir()
		if home != "" {
			p = filepath.Join(home, p[1:])
		}
	}
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	wd, _ := os.Getwd()
	return filepath.Join(wd, p)
}

// sanitizeSkillContent strips any closing </skill-content> tags (case-insensitive)
// from skill markdown to prevent content from breaking out of the wrapper boundary.
func sanitizeSkillContent(content string) string {
	lower := strings.ToLower(content)
	var result strings.Builder
	result.Grow(len(content))
	i := 0
	for i < len(content) {
		idx := strings.Index(lower[i:], "</skill-content")
		if idx == -1 {
			result.WriteString(content[i:])
			break
		}
		result.WriteString(content[i : i+idx])
		// Find the end of this tag (closing >)
		tagEnd := strings.IndexByte(content[i+idx:], '>')
		if tagEnd == -1 {
			// No closing >, skip the rest as a partial tag
			break
		}
		// Skip the entire tag
		i = i + idx + tagEnd + 1
	}
	return result.String()
}

func isNotFound(err error) bool {
	return strings.Contains(err.Error(), "executable file not found") ||
		strings.Contains(err.Error(), "no such file or directory")
}
