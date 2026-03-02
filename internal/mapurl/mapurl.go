package mapurl

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"net/url"
	"path/filepath"
	"strings"
)

func ToFilePath(baseOutDir string, u *url.URL) (string, error) {
	if u == nil {
		return "", errors.New("nil URL")
	}
	if baseOutDir == "" {
		return "", errors.New("baseOutDir is required")
	}

	hostDir := sanitizeHost(u.Host)
	parts := []string{baseOutDir}
	if !outDirAlreadyHost(baseOutDir, hostDir) {
		parts = append(parts, hostDir)
	}
	segments := pathSegments(u.Path)
	fileName := "index.md"

	if len(segments) == 0 {
		fileName = "index.md"
	} else {
		last := segments[len(segments)-1]
		if strings.HasSuffix(u.Path, "/") {
			parts = append(parts, segments...)
			fileName = "index.md"
		} else {
			parts = append(parts, segments[:len(segments)-1]...)
			fileName = sanitizeFileBase(last) + ".md"
		}
	}

	if u.RawQuery != "" {
		qh := hash8(u.RawQuery)
		fileBase := strings.TrimSuffix(fileName, ".md")
		fileName = fileBase + ".q-" + qh + ".md"
	}

	return filepath.Join(append(parts, fileName)...), nil
}

func sanitizeHost(host string) string {
	return sanitizeSegment(host)
}

func pathSegments(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	raw := strings.Split(path, "/")
	out := make([]string, 0, len(raw))
	for _, seg := range raw {
		s := strings.TrimSpace(seg)
		if s == "" {
			continue
		}
		out = append(out, sanitizeSegment(s))
	}
	return out
}

func sanitizeSegment(seg string) string {
	r := strings.NewReplacer(
		"<", "_",
		">", "_",
		":", "_",
		"\"", "_",
		"|", "_",
		"?", "_",
		"*", "_",
	)
	return r.Replace(seg)
}

func sanitizeFileBase(name string) string {
	if name == "" {
		return "index"
	}
	return sanitizeSegment(name)
}

func hash8(in string) string {
	sum := sha1.Sum([]byte(in))
	return hex.EncodeToString(sum[:])[:8]
}

func outDirAlreadyHost(baseOutDir, hostDir string) bool {
	if hostDir == "" {
		return false
	}
	baseName := filepath.Base(filepath.Clean(baseOutDir))
	return strings.EqualFold(baseName, hostDir)
}
