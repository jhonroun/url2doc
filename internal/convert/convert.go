package convert

import (
	"regexp"
	"strings"

	md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/JohannesKaufmann/html-to-markdown/plugin"
)

// tripleNewlines matches three or more consecutive blank lines produced by the
// html-to-markdown converter when adjacent block elements each emit two newlines.
var tripleNewlines = regexp.MustCompile(`\n{3,}`)

func HTMLToMarkdown(raw string) (string, error) {
	return HTMLToMarkdownWithOptions(raw, DefaultOptions())
}

func HTMLToMarkdownWithOptions(raw string, opts Options) (string, error) {
	clean, err := CleanHTMLWithOptions(raw, opts)
	if err != nil {
		return "", err
	}

	converter := md.NewConverter("", true, &md.Options{
		// Fenced code blocks (```) preserve indentation reliably and are
		// unambiguous in Markdown; the default "indented" style can lose
		// indentation when nested inside lists or block-quotes.
		CodeBlockStyle: "fenced",
	})
	// GitHubFlavored adds: Tables, Strikethrough, TaskListItems.
	// Without Table(), <table> elements are rendered as flat text.
	converter.Use(plugin.GitHubFlavored())

	out, err := converter.ConvertString(clean)
	if err != nil {
		return "", err
	}

	// Collapse 3+ consecutive blank lines to a single blank line.
	// The converter emits \n\n after every block element, which can stack up
	// when several adjacent blocks are converted in sequence.
	out = tripleNewlines.ReplaceAllString(out, "\n\n")

	out = strings.TrimSpace(out)
	if out == "" {
		return "", nil
	}
	return out + "\n", nil
}
