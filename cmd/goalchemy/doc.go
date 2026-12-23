package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/eugenioenko/goalchemy"
)

const targetDocs = "docs-web/src/content/docs/targets/"

func newDoc() *cobra.Command {
	return &cobra.Command{
		Use:     "doc [topic | package[.symbol]]",
		Short:   "Read the bundled language, target and runtime reference offline",
		Example: "  goalchemy doc language\n  goalchemy doc targets/python\n  goalchemy doc std/strings.TrimSpace\n  goalchemy doc lib/crypto",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				cmd.Println("Topics: language, diagnostics, usage, api, targets, targets/<name>, library")
				cmd.Println("Use 'goalchemy doc library' for the package index or 'goalchemy doc std/bytes.Buffer.Read' for a symbol.")
				cmd.Println("Use 'goalchemy help <command>' for command flags and examples.")
				return nil
			}
			topic := args[0]
			body, err := reference(topic)
			if err != nil {
				return err
			}
			cmd.Println(strings.TrimSpace(body))
			return nil
		},
	}
}

func reference(topic string) (string, error) {
	files := map[string]string{
		"language": "specs/language.md", "diagnostics": "specs/diagnostics.md",
		"usage": "docs/usage.md", "api": "docs/api-documentation.md",
		"targets": targetDocs + "index.md", "targets/tinygo": "docs/tinygo.md", "targets/rust-nostd": "docs/rust-no-std.md",
	}
	if name, ok := strings.CutPrefix(topic, "targets/"); ok && files[topic] == "" && !strings.Contains(name, "/") {
		files[topic] = targetDocs + name + ".md"
	}
	if file := files[topic]; file != "" {
		if raw, err := goalchemy.Assets.ReadFile(file); err == nil {
			body := markdownText(raw)
			if strings.HasPrefix(body, "---\n") {
				_, body, _ = strings.Cut(body, "\n---\n")
			}
			return body, nil
		}
	}
	raw, err := goalchemy.Assets.ReadFile("docs/library.md")
	if err != nil {
		return "", err
	}
	// Split the generated reference at package and symbol headings. Use the
	// import path to distinguish std/errors and lib/errors, for example.
	sections := strings.Split(markdownText(raw), "\n## ")
	if topic == "library" {
		return strings.Join(sections[:3], "\n## "), nil
	}
	pkg, symbol, hasSymbol := strings.Cut(topic, ".")
	for _, section := range sections[1:] {
		parts := strings.Split(section, "\n### ")
		if !strings.Contains(parts[0], `import "github.com/eugenioenko/goalchemy/`+pkg+`"`) {
			continue
		}
		if !hasSymbol {
			return "## " + section, nil
		}
		for _, part := range parts[1:] {
			name, _, _ := strings.Cut(part, "\n")
			if strings.TrimPrefix(name, "type ") == symbol {
				return "### " + part, nil
			}
		}
	}
	return "", fmt.Errorf("unknown reference %q, see 'goalchemy doc' or 'goalchemy doc library'", topic)
}

// Git may check out the embedded Markdown with CRLF on Windows.
func markdownText(raw []byte) string {
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}
