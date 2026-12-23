package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/eugenioenko/goalchemy/internal/catalog"
	"github.com/eugenioenko/goalchemy/internal/diagnostics"
	"github.com/eugenioenko/goalchemy/internal/link"
	"github.com/eugenioenko/goalchemy/internal/specgen"
)

func newSpec() *cobra.Command {
	cmd := &cobra.Command{Use: "spec", Short: "Validate or generate contract specifications"}
	cmd.AddCommand(newValidate(), newGenerate())
	return cmd
}

func newValidate() *cobra.Command {
	cmd := &cobra.Command{Use: "validate", Short: "Validate the contract catalog", Example: "  goalchemy spec validate", Args: cobra.NoArgs}
	cmd.PreRunE = prepareGo
	fs := cmd.Flags()
	asJSON := fs.Bool("json", false, "write diagnostics as JSON")
	root := fs.String("root", "", "catalog root directory (default: embedded catalog)")
	cmd.RunE = action(func(ctx context.Context, args []string, stdout, stderr io.Writer) int {
		fsys := catalog.FS()
		if *root != "" {
			fsys = os.DirFS(*root)
		}
		cat, ds := catalog.Load(fsys)
		if *asJSON {
			_ = diagnostics.Write(stdout, ds, true)
		} else {
			_ = diagnostics.Write(stderr, ds, false)
			if !diagnostics.HasErrors(ds) {
				fmt.Fprintf(stdout, "ok: %d type contracts, %d function contracts, %d targets\n",
					len(cat.Types), len(cat.Functions), len(cat.Targets))
			}
		}
		if diagnostics.HasErrors(ds) {
			return 1
		}
		return 0
	})
	return cmd
}
func newGenerate() *cobra.Command {
	cmd := &cobra.Command{Use: "generate", Short: "Regenerate contract specifications", Example: "  goalchemy spec generate --check", Args: cobra.NoArgs}
	cmd.PreRunE = prepareGo
	fs := cmd.Flags()
	check := fs.Bool("check", false, "verify generated files are current instead of writing them")
	root := fs.String("root", ".", "repository root")
	cmd.RunE = action(func(ctx context.Context, args []string, stdout, stderr io.Writer) int {
		cat, ds := catalog.Load(os.DirFS(*root))
		if diagnostics.HasErrors(ds) {
			_ = diagnostics.Write(stderr, ds, false)
			return 1
		}
		files, err := specgen.Generate(cat)
		if err != nil {
			fmt.Fprintln(stderr, "spec generate:", err)
			return 1
		}
		if *check {
			problems := specgen.Check(cat, files)
			for _, p := range problems {
				fmt.Fprintln(stderr, "GCC009:", p)
			}
			if len(problems) > 0 {
				fmt.Fprintln(stderr, "run goalchemy spec generate to refresh generated files")
				return 1
			}
			fmt.Fprintf(stdout, "ok: %d generated files are current\n", len(files))
			return 0
		}
		for p, data := range files {
			if err := link.WriteFile(*root, p, data); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
		}
		fmt.Fprintf(stdout, "wrote %d generated files\n", len(files))
		return 0
	})
	return cmd
}
