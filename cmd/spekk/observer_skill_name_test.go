package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A headless skill run locks .spekk/observer-<id>.lock, where <id> is the
// frontmatter id of the skill and not its filename (install-cron). Every name
// that starts the same skill locks the same file, so two runs of one skill
// cannot overlap. The help and the error list show the same names.
func TestObserverSkillRunUsesSkillID(t *testing.T) {
	bin := buildBuilderLoopCLI(t)
	fakeDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(fakeDir, "claude"), []byte("#!/bin/sh\necho AGENT_STARTED\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	project := func(t *testing.T) string {
		dir := builderLoopFixture(t, true)
		skills := filepath.Join(dir, ".spekk", "skills", "observer")
		if err := os.MkdirAll(skills, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, id := range map[string]string{
			"no-id": "", "release-check": "release", "quoted": `"quoted-id"`,
			// Two files with one id: the id starts only the first one.
			"copy-a": "shared", "copy-b": "shared",
		} {
			content := "# Skill\n"
			if id != "" {
				content = "---\nid: " + id + "\n---\n" + content
			}
			if err := os.WriteFile(filepath.Join(skills, name+".md"), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}

	for name, lock := range map[string]string{
		"consolidate":       "observer-consolidate.lock",
		"consolidate-skill": "observer-consolidate.lock",
		"prune":             "observer-prune.lock",
		"release":           "observer-release.lock",
		"release-check":     "observer-release.lock",
		"no-id":             "observer-no-id.lock",
		"quoted":            "observer-quoted.lock",
		"copy-a":            "observer-shared.lock",
		"copy-b":            "observer-copy-b.lock",
	} {
		t.Run(name, func(t *testing.T) {
			dir := project(t)
			out, err := runBuilderLoopCommandWithPath(bin, dir, []string{"observer", name, "--headless"}, 5*time.Second, fakeDir)
			if err != nil || !strings.Contains(out, "AGENT_STARTED") {
				t.Fatalf("must start the agent: %v\n%s", err, out)
			}
			locks, err := filepath.Glob(filepath.Join(dir, ".spekk", "*.lock"))
			if err != nil || len(locks) != 1 || filepath.Base(locks[0]) != lock {
				t.Fatalf("must lock only %s, got %v (%v)", lock, locks, err)
			}
		})
	}

	const names = "copy-b consolidate coverage-gap no-id prune quoted release shared"
	t.Run("help and error list", func(t *testing.T) {
		dir := project(t)
		help, err := runBuilderLoopCommandWithPath(bin, dir, []string{"observer", "--help"}, 5*time.Second, fakeDir)
		if err != nil {
			t.Fatal(err)
		}
		_, help, _ = strings.Cut(help, "AVAILABLE SKILLS:\n")
		help, _, _ = strings.Cut(help, "\n\n")
		wrong, err := runBuilderLoopCommandWithPath(bin, dir, []string{"observer", "consolidat"}, 5*time.Second, fakeDir)
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatalf("an unknown name must exit 1: %v", err)
		}
		_, wrong, _ = strings.Cut(wrong, "Available observer skills: ")
		wrong, _, _ = strings.Cut(wrong, "\n")
		for _, list := range []string{help, strings.ReplaceAll(wrong, ",", "")} {
			got := strings.Fields(list)
			if len(got) != len(strings.Fields(names)) {
				t.Fatalf("must list %s, got %v", names, got)
			}
			for _, want := range strings.Fields(names) {
				if !strings.Contains(" "+strings.Join(got, " ")+" ", " "+want+" ") {
					t.Fatalf("must list %s, got %v", names, got)
				}
			}
		}
	})
}
