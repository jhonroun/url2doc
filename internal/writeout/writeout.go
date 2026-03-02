package writeout

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrExists = errors.New("target file already exists")

type Document struct {
	SourceURL   string
	FinalURL    string
	FetchedAt   time.Time
	Title       string
	ContentType string
	Body        string
}

func WriteMarkdown(path string, doc Document, overwrite bool) error {
	if path == "" {
		return errors.New("empty output path")
	}
	if !overwrite {
		if _, err := os.Stat(path); err == nil {
			return ErrExists
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	payload := formatMarkdown(doc)
	return os.WriteFile(path, []byte(payload), 0o644)
}

func formatMarkdown(doc Document) string {
	title := sanitizeOneLine(doc.Title)
	ct := sanitizeOneLine(doc.ContentType)
	if ct == "" {
		ct = "text/html"
	}
	if doc.FetchedAt.IsZero() {
		doc.FetchedAt = time.Now().UTC()
	}

	body := strings.TrimSpace(doc.Body)
	if body == "" && title != "" {
		body = "# " + title
	}
	if body == "" {
		body = "(empty page)"
	}

	return fmt.Sprintf(`<!--
source: %s
final_url: %s
fetched_at: %s
title: %s
content_type: %s
-->
%s
`, doc.SourceURL, doc.FinalURL, doc.FetchedAt.Format(time.RFC3339), title, ct, body)
}

func sanitizeOneLine(in string) string {
	in = strings.ReplaceAll(in, "\r", " ")
	in = strings.ReplaceAll(in, "\n", " ")
	return strings.TrimSpace(in)
}
