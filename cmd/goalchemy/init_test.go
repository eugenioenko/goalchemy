package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitOffline(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new sdk")
	t.Setenv("PATH", t.TempDir())
	var out, err bytes.Buffer
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"init", dir, "--module", "bad\npath"}, 2},
		{[]string{"init", dir, "--module", "example.com/sdk"}, 0},
		{[]string{"init", dir}, 2},
	} {
		if code := run(context.Background(), tc.args, &out, &err); code != tc.want {
			t.Fatalf("%v: %d %s", tc.args, code, &err)
		}
	}
	for _, file := range []string{"sdk.go", "goalchemy.yaml", "go.mod", ".goalchemy/go.mod", ".goalchemy/LICENSE", ".goalchemy/lib/context/context.go", ".goalchemy/std/strings/strings.go"} {
		if _, err := os.Stat(filepath.Join(dir, file)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInitBuildFromOutsideModule(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOALCHEMY_ROOT", "")
	if err := initProject("sdk", "example.com/hello"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("hello.go", []byte("package main\nfunc main(){println(123)}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"check", "-C", "sdk", "."},
		{"build", "--config", "sdk/goalchemy.yaml"},
		{"docs", "--config", "sdk/goalchemy.yaml", "--format", "site", "--out", "site"},
		{"compile", "--target", "python", "--out", "output", "hello.go"},
	} {
		var out, err bytes.Buffer
		if code := run(context.Background(), args, &out, &err); code != 0 {
			t.Fatalf("%v: %d %s", args, code, &err)
		}
	}
	data, err := os.ReadFile("site/package.json")
	if err != nil || !strings.Contains(string(data), "pnpm install && pnpm dev") {
		t.Fatalf("website startup script: %s %v", data, err)
	}
}
