package normalize

import (
	"errors"
	"net"
	"net/url"
	"path"
	"sort"
	"strings"
)

var errUnsupportedScheme = errors.New("unsupported scheme")

func NormalizeURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, err
	}
	return NormalizeParsedURL(u)
}

func NormalizeParsedURL(u *url.URL) (*url.URL, error) {
	if u == nil {
		return nil, errors.New("nil URL")
	}

	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return nil, errUnsupportedScheme
	}

	c := *u
	c.Scheme = strings.ToLower(c.Scheme)
	c.Host = normalizeHost(c.Host)
	c.Fragment = ""
	c.Path = normalizePath(c.Path)
	c.RawPath = ""
	c.RawQuery = normalizeQuery(c.Query())
	return &c, nil
}

func StorageKey(u *url.URL) string {
	if u == nil {
		return ""
	}
	c := *u
	c.Fragment = ""
	return c.String()
}

func IsCrawlableHref(href string) bool {
	href = strings.TrimSpace(href)
	if href == "" || strings.HasPrefix(href, "#") {
		return false
	}

	l := strings.ToLower(href)
	return !strings.HasPrefix(l, "mailto:") &&
		!strings.HasPrefix(l, "tel:") &&
		!strings.HasPrefix(l, "javascript:")
}

func ResolveAndNormalize(base *url.URL, href string) (*url.URL, error) {
	if base == nil {
		return nil, errors.New("nil base URL")
	}
	if !IsCrawlableHref(href) {
		return nil, errors.New("non-crawlable href")
	}
	target, err := base.Parse(href)
	if err != nil {
		return nil, err
	}
	return NormalizeParsedURL(target)
}

func IsSameHost(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(a.Hostname(), b.Hostname())
}

func normalizeHost(host string) string {
	h, p, err := net.SplitHostPort(host)
	if err != nil {
		return strings.ToLower(host)
	}
	h = strings.ToLower(h)
	switch p {
	case "80", "443":
		return h
	default:
		return net.JoinHostPort(h, p)
	}
}

func normalizePath(p string) string {
	if p == "" {
		return "/"
	}
	clean := path.Clean("/" + p)
	if clean == "." {
		return "/"
	}
	if clean == "/" {
		return clean
	}
	last := path.Base(clean)
	if strings.Contains(last, ".") {
		return clean
	}
	if !strings.HasSuffix(clean, "/") {
		return clean + "/"
	}
	return clean
}

func normalizeQuery(values url.Values) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		vs := append([]string(nil), values[k]...)
		sort.Strings(vs)
		for _, v := range vs {
			parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
		}
	}
	return strings.Join(parts, "&")
}
