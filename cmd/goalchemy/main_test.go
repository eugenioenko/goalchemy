package main

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"
)

func TestCommandTree(t *testing.T) {
	for _, tc := range []struct {
		args string
		code int
		want string
	}{
		{"help compile", 0, "--target"}, {"spec validate -help", 0, "--json"},
		{"help docs", 0, "--format"}, {"completion bash", 0, "__start_goalchemy"},
		{"version", 0, "goalchemy " + Version}, {"--version", 0, "goalchemy " + Version},
		{"check --unknown", 2, "unknown flag"}, {"no-such-command", 2, "unknown command"},
		{"compile -target go -names source -compact-names", 2, "conflicts"},
	} {
		t.Run(tc.args, func(t *testing.T) {
			var out, err bytes.Buffer
			code := run(context.Background(), strings.Fields(tc.args), &out, &err)
			actual := out.String()
			if tc.code != 0 {
				actual = err.String()
			}
			if code != tc.code || !strings.Contains(actual, tc.want) {
				t.Fatalf("exit %d, out %q, err %q", code, out.String(), err.String())
			}
		})
	}
}

func TestLegacyFlags(t *testing.T) {
	args := []string{"docs", "-C", "-title", "-title", "-out", "-format=json", "--", "-json"}
	want := []string{"docs", "--C", "-title", "--title", "-out", "--format=json", "--", "-json"}
	if got := legacyFlags(newRoot(), args); !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
