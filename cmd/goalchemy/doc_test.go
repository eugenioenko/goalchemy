package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestOfflineDoc(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for topic, want := range map[string]string{"language": "Goalchemy", "library": "std/bytes", "targets/python": "Python", "std/strings.TrimSpace": "func TrimSpace(", "std/bytes.Buffer.Read": " Read(", "lib/crypto.AES256GCMEncrypt": "func AES256GCMEncrypt(", "lib/errors": "/lib/errors", "std/errors": "/std/errors"} {
		t.Run(topic, func(t *testing.T) {
			var out, err bytes.Buffer
			if run(context.Background(), []string{"doc", topic}, &out, &err) != 0 || !strings.Contains(out.String(), want) {
				t.Fatalf("missing %q, stderr %s, output %.160s", want, err.String(), out.String())
			}
		})
	}
	for _, topic := range []string{"missing", "targets/../usage", "std/bytes.Whoops"} {
		if _, err := reference(topic); err == nil {
			t.Errorf("unexpected topic %s", topic)
		}
	}
}

func TestWindowsReferenceHeadings(t *testing.T) {
	if got := markdownText([]byte("## std/strings\r\n### TrimSpace\r\n")); got != "## std/strings\n### TrimSpace\n" {
		t.Fatalf("headings: %q", got)
	}
}
