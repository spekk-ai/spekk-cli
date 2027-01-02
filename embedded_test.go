package spekk

import (
	"io/fs"
	"os"
	"strings"
	"testing"
)

// TestEmbeddedFS_SpekkDevLoopSkill verifies the spekk-dev-loop skill ships
// with the binary via the embedded FS, and that its frontmatter declares
// name: spekk-dev-loop as required by the assertion.
func TestEmbeddedFS_SpekkDevLoopSkill(t *testing.T) {
	const path = "specs/install-spekk-dev-loop-skill/spekk-dev-loop-skill.md"

	data, err := fs.ReadFile(EmbeddedFS, path)
	if err != nil {
		t.Fatalf("expected %s in embedded FS: %v", path, err)
	}

	content := string(data)
	for _, want := range []string{
		"name: spekk-dev-loop",
		"spekk skill show builder review",
		"spekk builder review",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("embedded spekk-dev-loop skill missing %q", want)
		}
	}
}

// TestEmbeddedFS_ObserverCoverageGapSkill verifies the coverage-gap observer
// skill ships with the binary via the embedded FS, and that its frontmatter
// declares the id and description required by the assertion.
func TestEmbeddedFS_ObserverCoverageGapSkill(t *testing.T) {
	const path = "specs/observer-skills/coverage-gap-skill.md"

	data, err := fs.ReadFile(EmbeddedFS, path)
	if err != nil {
		t.Fatalf("expected %s in embedded FS: %v", path, err)
	}

	content := string(data)
	for _, want := range []string{
		"id: coverage-gap",
		"description:",
		"## Triggers",
		"## Workflow",
		"## Validation",
		"## Examples",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("embedded coverage-gap skill missing %q", want)
		}
	}
}

// TestEmbeddedFS_ObserverPruneSkill verifies the prune observer skill ships
// with the binary via the embedded FS, and that its frontmatter/body declare
// the id, description, and required sections per the assertion.
func TestEmbeddedFS_ObserverPruneSkill(t *testing.T) {
	const path = "specs/observer-skills/prune-skill.md"

	data, err := fs.ReadFile(EmbeddedFS, path)
	if err != nil {
		t.Fatalf("expected %s in embedded FS: %v", path, err)
	}

	content := string(data)
	for _, want := range []string{
		"id: prune",
		"description:",
		"## Triggers",
		"## Workflow",
		"## Output Format",
		"## Validation",
		"## Examples",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("embedded prune skill missing %q", want)
		}
	}
}

// TestEmbeddedFS_BuilderReviewSkill verifies the review builder skill ships
// with the binary via the embedded FS, and that its frontmatter and body
// carry the fields and the sections, in order, that the
// review-skill-markdown-exists assertion requires.
func TestEmbeddedFS_BuilderReviewSkill(t *testing.T) {
	const path = "specs/builder-skills/review-skill.md"

	data, err := fs.ReadFile(EmbeddedFS, path)
	if err != nil {
		t.Fatalf("expected %s in embedded FS: %v", path, err)
	}

	content := string(data)
	for _, want := range []string{"id: review", "description:"} {
		if !strings.Contains(content, want) {
			t.Errorf("embedded review skill missing %q", want)
		}
	}

	last := -1
	for _, heading := range []string{
		"## Triggers",
		"## Workflow",
		"## Output Format",
		"## Validation",
		"## Examples",
	} {
		idx := strings.Index(content, heading)
		if idx < 0 {
			t.Errorf("embedded review skill missing %q", heading)
			continue
		}
		if idx < last {
			t.Errorf("embedded review skill has %q out of order", heading)
		}
		last = idx
	}
}

// TestPruneCandidateType_RegisteredInBothContractDocs verifies the
// prune_candidate observation type is registered in both places the
// Observation Output Contract's allowed-type list lives, per the
// prune-candidate-type-registered assertion. Read from disk (not the
// embedded FS) since observer-skill-discovery.md is a spec doc, not a
// packaged skill, and is never embedded.
func TestPruneCandidateType_RegisteredInBothContractDocs(t *testing.T) {
	for _, path := range []string{
		"specs/observer-agent/observer.prompt.md",
		"specs/observer-skill-discovery/observer-skill-discovery.md",
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		if !strings.Contains(string(data), "prune_candidate") {
			t.Errorf("%s: expected allowed-type list to include \"prune_candidate\"", path)
		}
	}
}

// TestEmbeddedFS_CoachPropertyTestsSkill verifies the property-tests coach
// skill ships with the binary via the embedded FS, and that it declares the
// id and the sections the assertion requires.
func TestEmbeddedFS_CoachPropertyTestsSkill(t *testing.T) {
	const path = "specs/coach-skills-system/property-tests-skill.md"

	data, err := fs.ReadFile(EmbeddedFS, path)
	if err != nil {
		t.Fatalf("expected %s in embedded FS: %v", path, err)
	}

	content := string(data)
	for _, want := range []string{
		"id: property-tests",
		"## Triggers",
		"## Workflow",
		"## Validation",
		"value gate",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("embedded property-tests skill missing %q", want)
		}
	}
}

// TestShippedPromptsKeepChecksFast verifies that each text that an agent reads
// while it plans, builds and reviews gives the fast checks rule, and that none
// orders a full test run for a change (specs/fast-checks).
func TestShippedPromptsKeepChecksFast(t *testing.T) {
	const page = "https://spekk-ai.github.io/spekk-cli/fast-checks/"
	for path, rules := range map[string][]string{
		"specs/builder-agent/builder.prompt.md": {
			"VERY IMPORTANT: Keep Checks Fast", "two minutes at most", "the tests that fit the change", "run the wider group", "run apart and block nothing",
			"red full run is the first task", "commits since the last green run", "security, authorization, data loss and migrations", "Never skip an assertion or raise a time limit", "earn its time",
		},
		"specs/builder-skills/review-skill.md": {
			"what it adds and what it costs", "tests that fit the change", "Run the wider group", "it runs apart", "security, authorization, data loss or a migration", "More than two minutes is a fault",
		},
		"specs/install-spekk-dev-loop-skill/spekk-dev-loop-skill.md": {
			"VERY IMPORTANT: keep checks fast", "two minutes at most", "the wider group", "run apart", "red full run is the first task", "Checks of security, authorization, data loss and migrations",
		},
		"specs/coach-agent/coach.prompt.md": {
			"Important: keep checks fast", "two minutes at most", "runs apart", "Checks of security, authorization, data loss and migrations",
		},
	} {
		data, err := fs.ReadFile(EmbeddedFS, path)
		if err != nil {
			t.Fatalf("expected %s in embedded FS: %v", path, err)
		}
		content := string(data)
		for _, want := range append(rules, page) {
			if !strings.Contains(content, want) {
				t.Errorf("%s: missing %q", path, want)
			}
		}
		for _, order := range []string{"run all tests", "all tests must pass", "all tests pass", "full test suite passes", "go test ./..."} {
			if strings.Contains(strings.ToLower(content), order) {
				t.Errorf("%s: orders a full test run: %q", path, order)
			}
		}
	}
	if _, err := os.Stat("docs/fast-checks.md"); err != nil {
		t.Errorf("the prompts link to a page that does not exist: %v", err)
	}
}
