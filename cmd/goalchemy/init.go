package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/mod/module"

	"github.com/eugenioenko/goalchemy"
)

const runtimeModule = "github.com/eugenioenko/goalchemy"

func newInit() *cobra.Command {
	cmd := &cobra.Command{
		Use: "init [directory]", Short: "Create a Go-compatible SDK in a new or empty directory",
		Example: "  goalchemy init hello --module example.com/hello",
		Args:    cobra.MaximumNArgs(1),
	}
	name := cmd.Flags().String("module", "example.com/sdk", "Go module path for the SDK")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}
		if err := module.CheckImportPath(*name); err != nil {
			return err
		}
		if *name == runtimeModule || strings.HasPrefix(*name, runtimeModule+"/") {
			return fmt.Errorf("choose a module path outside %s", runtimeModule)
		}
		if err := initProject(dir, *name); err != nil {
			return err
		}
		cmd.Printf("Created SDK in %s. Run goalchemy check and goalchemy build in that directory.\n", dir)
		return nil
	}
	return cmd
}

// Only copy source packages used by SDK authors. A local replacement keeps
// both Goalchemy and regular Go tools on the same offline library snapshot.
func initProject(dir, name string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("directory %q is not empty", dir)
	}
	write := func(path string, data []byte) error {
		path = filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return err
		}
		if _, err = f.Write(data); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	}
	files := map[string]string{
		"go.mod":            fmt.Sprintf("module %s\n\ngo 1.25\n\nrequire %s v%s\n\nreplace %s => ./.goalchemy\n", name, runtimeModule, Version, runtimeModule),
		".goalchemy/go.mod": "module " + runtimeModule + "\n\ngo 1.25\n",
		".gitignore":        "/out/\n",
		"goalchemy.yaml": `schema_version: 1
packages: [.]
gate: sequential
targets:
  typescript: {out: out/typescript}
  python: {out: out/python}
`,
		"sdk.go": `// Package sdk is a portable greeting library.
package sdk

import "github.com/eugenioenko/goalchemy/std/strings"

// Greet returns a greeting with surrounding whitespace removed from the name.
func Greet(name string) string {
	return "Hello, " + strings.TrimSpace(name) + "!"
}
`,
	}
	for path, body := range files {
		if err := write(path, []byte(body)); err != nil {
			return err
		}
	}
	for _, root := range []string{"LICENSE", "std", "lib"} {
		err := fs.WalkDir(goalchemy.Assets, root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || path != "LICENSE" && (!strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go")) {
				return nil
			}
			data, err := goalchemy.Assets.ReadFile(path)
			if err != nil {
				return err
			}
			return write(".goalchemy/"+path, data)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
