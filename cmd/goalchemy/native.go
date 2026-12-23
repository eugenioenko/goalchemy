package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// An explicit target always selects the transpiler. A bare source file
// selects its own runtime, including programs outside the Goalchemy subset.
func nativeRun(cmd *cobra.Command, args []string) bool {
	if cmd.Flags().Changed("target") || len(args) == 0 {
		return false
	}
	ext := filepath.Ext(args[0])
	return ext == ".go" || ext == ".ts"
}

func splitProgramArgs(cmd *cobra.Command, args []string) ([]string, []string) {
	if n := cmd.ArgsLenAtDash(); n >= 0 {
		return args[:n], args[n:]
	}
	return args, nil
}

// Build the Go reference before executing it so a nonzero exit is returned
// verbatim, without the go run wrapper's extra stderr and status conversion.
func nativeCommand(ctx context.Context, dir, tmp string, files, argv []string, diagnostics io.Writer) (*exec.Cmd, error) {
	if len(files) == 0 {
		return nil, errors.New("expected a Go or TypeScript file")
	}
	var child *exec.Cmd
	switch filepath.Ext(files[0]) {
	case ".ts":
		if len(files) != 1 {
			return nil, errors.New("expected one TypeScript entry point")
		}
		child = exec.CommandContext(ctx, "node", append([]string{"--experimental-strip-types", "--disable-warning=ExperimentalWarning", "--", files[0]}, argv...)...)
	case ".go":
		binary := filepath.Join(tmp, "reference.exe")
		buildArgs := []string{"build", "-o", binary}
		for _, file := range files {
			if !strings.HasSuffix(file, ".go") {
				return nil, errors.New("expected Go files from one directory")
			}
			if strings.HasPrefix(file, "-") {
				file = "./" + file
			}
			buildArgs = append(buildArgs, file)
		}
		compile := exec.CommandContext(ctx, "go", buildArgs...)
		compile.Dir, compile.Stdout, compile.Stderr = dir, diagnostics, diagnostics
		if err := compile.Run(); err != nil {
			return nil, fmt.Errorf("build Go reference: %w", err)
		}
		child = exec.CommandContext(ctx, binary, argv...)
	default:
		return nil, fmt.Errorf("expected .go or .ts, got %q", files[0])
	}
	child.Dir = dir
	return child, nil
}

func execute(child *exec.Cmd, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	child.Stdin, child.Stdout, child.Stderr = stdin, stdout, stderr
	err := child.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() >= 0 {
		return ee.ExitCode(), nil
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}

func runNative(cmd *cobra.Command, dir string, args []string) error {
	if cmd.Flags().NFlag() > 0 && (cmd.Flags().NFlag() != 1 || !cmd.Flags().Changed("C")) {
		return errors.New("use --target for compiler flags with a source file")
	}
	tmp, err := os.MkdirTemp("", "goalchemy-native-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	files, argv := splitProgramArgs(cmd, args)
	child, err := nativeCommand(cmd.Context(), dir, tmp, files, argv, cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	code, err := execute(child, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	if code != 0 {
		return exitCode(code)
	}
	return nil
}

func newCompare() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "compare reference.go candidate.ts [-- arguments...]",
		Short:   "Run Go and TypeScript on the same input and compare both streams and exit status",
		Long:    "Run a trusted Go file and TypeScript entry point in the current directory. Replay stdin or --input for each. Compare the SHA-256 digests of stdout and stderr separately and check the exit codes. A terminal supplies empty input.",
		Example: "  goalchemy compare main.go main.ts --input fixture.txt\n  echo hello | goalchemy compare main.go main.ts",
	}
	input := cmd.Flags().String("input", "", "read test input from a file instead of stdin")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		files, argv := splitProgramArgs(cmd, args)
		if len(files) != 2 || filepath.Ext(files[0]) != ".go" || filepath.Ext(files[1]) != ".ts" {
			return errors.New("expected reference.go candidate.ts [-- arguments...]")
		}
		dir, err := os.MkdirTemp("", "goalchemy-compare-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		reader := cmd.InOrStdin()
		if *input != "" {
			f, err := os.Open(*input)
			if err != nil {
				return err
			}
			defer f.Close()
			reader = f
		} else if f, ok := reader.(*os.File); ok {
			if info, err := f.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
				reader = strings.NewReader("")
			}
		}
		// Spool once, then give each child a fresh, read-only file descriptor.
		data := filepath.Join(dir, "input")
		spool, err := os.OpenFile(data, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = io.Copy(spool, reader)
		closeErr := spool.Close()
		if err != nil || closeErr != nil {
			return errors.Join(err, closeErr)
		}
		type result struct {
			code     int
			out, err string
		}
		var pair [2]result
		for i, file := range files {
			child, err := nativeCommand(cmd.Context(), "", dir, []string{file}, argv, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			in, err := os.Open(data)
			if err != nil {
				return err
			}
			out, diag := sha256.New(), sha256.New()
			code, err := execute(child, in, out, diag)
			in.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}
			pair[i] = result{code, string(out.Sum(nil)), string(diag.Sum(nil))}
		}
		a, b := pair[0], pair[1]
		if a == b {
			cmd.Printf("match: stdout, stderr, exit %d\n", a.code)
			return nil
		}
		if a.out != b.out {
			cmd.PrintErrln("stdout differs")
		}
		if a.err != b.err {
			cmd.PrintErrln("stderr differs")
		}
		if a.code != b.code {
			cmd.PrintErrf("exit status differs: Go %d, TypeScript %d\n", a.code, b.code)
		}
		return exitCode(1)
	}
	return cmd
}
