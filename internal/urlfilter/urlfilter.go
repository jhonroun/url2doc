package urlfilter

import (
	"net/url"
	"strings"

	"git.lemtech.ru/rusernam/url2doc/internal/normalize"
)

type Options struct {
	AllowPathPrefixes     []string
	DenyPathPrefixes      []string
	DropTrackingQuery     bool
	TrackingParamPrefixes []string
}

type Result struct {
	URL        *url.URL
	Kept       bool
	Changed    bool
	SkipReason string
}

var DefaultTrackingParamPrefixes = []string{
	"utm_",
	"fbclid",
	"gclid",
	"msclkid",
	"mc_cid",
	"mc_eid",
	"_hsenc",
	"_hsmi",
}

func Apply(in *url.URL, opts Options) Result {
	if in == nil {
		return Result{Kept: false, SkipReason: "nil_url"}
	}

	current := cloneURL(in)
	changed := false

	if opts.DropTrackingQuery {
		prefixes := opts.TrackingParamPrefixes
		if len(prefixes) == 0 {
			prefixes = DefaultTrackingParamPrefixes
		}
		next, removed := dropTrackingQuery(current, prefixes)
		current = next
		if removed {
			changed = true
		}
	}

	if !allowedByPath(current.Path, opts.AllowPathPrefixes) {
		return Result{
			Kept:       false,
			Changed:    changed,
			SkipReason: "not_in_allowed_path",
		}
	}

	if deniedByPath(current.Path, opts.DenyPathPrefixes) {
		return Result{
			Kept:       false,
			Changed:    changed,
			SkipReason: "denied_path",
		}
	}

	return Result{
		URL:     current,
		Kept:    true,
		Changed: changed,
	}
}

func dropTrackingQuery(in *url.URL, prefixes []string) (*url.URL, bool) {
	if in == nil {
		return nil, false
	}
	if len(prefixes) == 0 || in.RawQuery == "" {
		return in, false
	}

	q := in.Query()
	removed := false
	for key := range q {
		if matchesAnyPrefix(key, prefixes) {
			q.Del(key)
			removed = true
		}
	}
	if !removed {
		return in, false
	}

	cloned := cloneURL(in)
	cloned.RawQuery = q.Encode()
	norm, err := normalize.NormalizeParsedURL(cloned)
	if err != nil {
		// Keep non-normalized fallback URL if normalization fails unexpectedly.
		return cloned, true
	}
	return norm, true
}

// allowedByPath returns true when AllowPathPrefixes is empty (no restriction)
// or when the path starts with at least one of the allowed prefixes.
func allowedByPath(urlPath string, rawPrefixes []string) bool {
	if len(rawPrefixes) == 0 {
		return true
	}
	urlPath = strings.TrimSpace(strings.ToLower(urlPath))
	if urlPath == "" {
		urlPath = "/"
	}
	for _, p := range rawPrefixes {
		p = normalizePathPrefix(p)
		if p == "" || p == "/" {
			return true
		}
		if urlPath == p || strings.HasPrefix(urlPath, p+"/") {
			return true
		}
	}
	return false
}

func deniedByPath(path string, rawPrefixes []string) bool {
	if len(rawPrefixes) == 0 {
		return false
	}

	path = strings.TrimSpace(strings.ToLower(path))
	if path == "" {
		path = "/"
	}
	for _, p := range rawPrefixes {
		p = normalizePathPrefix(p)
		if p == "" {
			continue
		}
		if p == "/" {
			return true
		}
		if strings.HasSuffix(p, "/") {
			if strings.HasPrefix(path, p) {
				return true
			}
			continue
		}
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

func normalizePathPrefix(in string) string {
	in = strings.TrimSpace(strings.ToLower(in))
	if in == "" {
		return ""
	}
	if !strings.HasPrefix(in, "/") {
		in = "/" + in
	}
	if in != "/" {
		in = strings.TrimRight(in, "/")
	}
	return in
}

func matchesAnyPrefix(key string, prefixes []string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	for _, p := range prefixes {
		p = strings.ToLower(strings.TrimSpace(p))
		if p == "" {
			continue
		}
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

func cloneURL(in *url.URL) *url.URL {
	cloned := *in
	return &cloned
}
