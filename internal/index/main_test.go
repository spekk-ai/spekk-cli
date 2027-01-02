package index

import (
	"fmt"
	"os"
	"testing"

	"github.com/spekk-ai/spekk-cli/internal/crossbranch"
	"github.com/spekk-ai/spekk-cli/internal/testenv"
)

// TestMain isolates the tests from the developer's git config and from the
// developer's clone. An index build reads the observations of each visible
// observer/* branch of the repository that holds the working directory, so in
// the source tree each test read each branch of the clone.
func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "spekk-index-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "index tests:", err)
		return 1
	}
	defer os.RemoveAll(dir)
	if err := os.Chdir(dir); err != nil {
		fmt.Fprintln(os.Stderr, "index tests:", err)
		return 1
	}
	if root := crossbranch.RepoRoot(); root != "" {
		fmt.Fprintf(os.Stderr, "index tests: the temporary directory is in the git repository %s, so each test would read its branches; set TMPDIR to a directory outside it\n", root)
		return 1
	}
	return testenv.Main(m)
}
