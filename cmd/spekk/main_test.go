package main

import (
	"os"
	"testing"

	"github.com/spekk-ai/spekk-cli/internal/testenv"
)

// TestMain fails the run when a test changed the developer's real spekk
// config directory. It removes the command that the tests share.
func TestMain(m *testing.M) {
	code := testenv.Main(m)
	if dir := builderLoopCLI.dir; dir != "" {
		os.RemoveAll(dir)
	}
	os.Exit(code)
}
