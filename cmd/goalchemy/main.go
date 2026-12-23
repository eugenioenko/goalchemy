// Command goalchemy validates and transpiles Goalchemy programs.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/eugenioenko/goalchemy/internal/link"
)

const Version = link.CompilerVersion

func main() { os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr)) }

// Handlers already write their own diagnostics (sometimes as JSON).
type exitCode int

func (e exitCode) Error() string { return fmt.Sprintf("exit status %d", e) }

func action(fn func(context.Context, []string, io.Writer, io.Writer) int) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		if code := fn(cmd.Context(), args, cmd.OutOrStdout(), cmd.ErrOrStderr()); code != 0 {
			return exitCode(code)
		}
		return nil
	}
}

func newRoot() *cobra.Command {
	root := &cobra.Command{Use: "goalchemy", Short: "Compile Go-compatible source into portable programs and SDKs", Version: Version, SilenceUsage: true, SilenceErrors: true}
	root.SetVersionTemplate("goalchemy {{.Version}}\n")
	root.AddCommand(newInit(), newCheck(), newBuild(), newRun(), newCompare(), newCompile(), newSpec(), newDoc(), newDocs(), newTest(),
		&cobra.Command{Use: "features", Short: "List supported language features and targets", Args: cobra.NoArgs, RunE: action(runFeatures)},
		&cobra.Command{Use: "version", Short: "Print the compiler version", Args: cobra.NoArgs, Run: func(cmd *cobra.Command, _ []string) { cmd.Println("goalchemy", Version) }})
	return root
}

// legacyFlags accepts Go-style -name and -name=value for registered flags.
// Skip values (which may themselves look like flags) and literal arguments.
func legacyFlags(root *cobra.Command, args []string) []string {
	args = append([]string(nil), args...)
	cmd := root
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "-") {
			for _, child := range cmd.Commands() {
				if child.Name() == arg {
					cmd = child
					break
				}
			}
			continue
		}
		name, _, assigned := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-"), "=")
		if arg == "-help" {
			args[i] = "--help"
			continue
		}
		f := cmd.Flags().Lookup(name)
		if f == nil {
			continue
		}
		if !strings.HasPrefix(arg, "--") {
			args[i] = "-" + arg
		}
		if f.NoOptDefVal == "" && !assigned {
			i++
		}
	}
	return args
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	root := newRoot()
	root.SetOut(stdout)
	root.SetErr(stderr)
	if len(args) == 0 {
		fmt.Fprint(stderr, root.UsageString())
		return 2
	}
	root.SetArgs(legacyFlags(root, args))
	if err := root.ExecuteContext(ctx); err != nil {
		var status exitCode
		if errors.As(err, &status) {
			return int(status)
		}
		fmt.Fprintln(stderr, "goalchemy:", err)
		return 2
	}
	return 0
}
