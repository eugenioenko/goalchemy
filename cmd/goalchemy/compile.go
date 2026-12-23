package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/eugenioenko/goalchemy/internal/diagnostics"
	"github.com/eugenioenko/goalchemy/internal/driver"
	"github.com/eugenioenko/goalchemy/internal/ir"
	"github.com/eugenioenko/goalchemy/internal/subset"
)

func newCompile() *cobra.Command {
	cmd := &cobra.Command{Use: "compile [packages...]", Short: "Generate one target or dump the IR", Example: "  goalchemy compile --target python --out out/python ."}
	cmd.PreRunE = prepareGo
	fs := cmd.Flags()
	var sf sourceFlags
	sf.register(fs)
	target := fs.String("target", "go", "output target: "+targetNames()+", or ir")
	out := fs.String("out", "", "output directory")
	nf := registerNameFlags(fs)
	host := registerHostFlag(fs)
	pauseModel := fs.String("pause-model", "frames", "suspending function form: frames or native")
	lineDirectives := fs.Bool("line-directives", true, "annotate generated code with source positions")
	cmd.RunE = action(func(ctx context.Context, args []string, stdout, stderr io.Writer) int {
		names, collisions, err := nf.resolve(fs, "", "")
		if err != nil {
			fmt.Fprintln(stderr, "compile:", err)
			return 2
		}
		res, ds := driver.Build(ctx, driver.Options{Dir: sf.dir, Patterns: args, Tags: sf.tagList(), Gate: subset.Gate(sf.gate)})
		if diagnostics.HasErrors(ds) {
			_ = diagnostics.Write(stderr, ds, sf.json)
			return 1
		}
		writeWarnings(stderr, ds, sf.json)
		if *target == "ir" {
			ir.Dump(stdout, res.IR)
			return 0
		}
		if *out == "" {
			fmt.Fprintln(stderr, "compile: -out is required")
			return 2
		}
		if err := os.MkdirAll(*out, 0o755); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		eds := driver.EmitWithOptions(*target, res, *out, driver.EmitOptions{Names: names, NameCollisions: collisions, PauseModel: *pauseModel, NoLineDirectives: !*lineDirectives, Host: *host})
		if len(eds) > 0 {
			_ = diagnostics.Write(stderr, eds, sf.json)
			return 1
		}
		return 0
	})
	return cmd
}
