package main

import (
	"fmt"
	"go/build"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/eugenioenko/goalchemy/internal/frontend"
)

// A release built with -trimpath has no build machine GOROOT. The source
// importer reads build.Default, while go/packages selects the same version
// through GOTOOLCHAIN. Only compiler commands need this lookup.
func prepareGo(cmd *cobra.Command, _ []string) error {
	tool := exec.CommandContext(cmd.Context(), "go", "env", "GOROOT")
	tool.Env = append(os.Environ(), "GOTOOLCHAIN="+frontend.ReferenceToolchain)
	root, err := tool.Output()
	if err != nil {
		return fmt.Errorf("source loading requires %s on PATH: %w", frontend.ReferenceToolchain, err)
	}
	build.Default.GOROOT = strings.TrimSpace(string(root))
	return nil
}
