package convert

import (
	"strings"

	md "github.com/JohannesKaufmann/html-to-markdown"
)

func HTMLToMarkdown(raw string) (string, error) {
	clean, err := CleanHTML(raw)
	if err != nil {
		return "", err
	}

	converter := md.NewConverter("", true, nil)
	out, err := converter.ConvertString(clean)
	if err != nil {
		return "", err
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return "", nil
	}
	return out + "\n", nil
}
