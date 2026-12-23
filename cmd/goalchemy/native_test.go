package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestNativeAndCompare(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("requires Node.js")
	}
	t.Chdir(t.TempDir())
	write := func(file, body string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", `package main
import ("io";"os")
func main(){io.Copy(os.Stdout,os.Stdin);os.Stderr.WriteString(os.Args[1]);os.Exit(7)}
`)
	const ts = `const input: Buffer = require("node:fs").readFileSync(0);
process.stdout.write(input);
process.stderr.write(process.argv[2]);
process.exitCode = 7;`
	write("main.ts", ts)
	const data = "\x00binary\xff\n"
	write("fixture", data)
	for _, file := range []string{"main.go", "main.ts"} {
		root := newRoot()
		root.SetArgs([]string{"run", file, "--", "-arg"})
		var out, diag bytes.Buffer
		root.SetIn(strings.NewReader(data))
		root.SetOut(&out)
		root.SetErr(&diag)
		if err := root.ExecuteContext(context.Background()); err != exitCode(7) || out.String() != data || diag.String() != "-arg" {
			t.Fatalf("%s: %v, %q, %q", file, err, out.String(), diag.String())
		}
	}
	for _, tc := range []struct {
		from, to, want string
		status         int
	}{
		{"", "", "match: stdout, stderr, exit 7", 0},
		{"write(input)", "write('hello')", "stdout differs", 1},
		{"process.argv[2]", "'mismatch'", "stderr differs", 1},
		{"= 7;", "= 2;", "exit status differs", 1},
	} {
		write("main.ts", strings.Replace(ts, tc.from, tc.to, 1))
		var output bytes.Buffer
		if got := run(context.Background(), []string{"compare", "main.go", "main.ts", "--input", "fixture", "--", "-arg"}, &output, &output); got != tc.status || !strings.Contains(output.String(), tc.want) {
			t.Fatalf("want %s: %d, %s", tc.want, got, output.String())
		}
	}
}
