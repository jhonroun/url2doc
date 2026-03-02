package convert

import (
	"strings"

	"golang.org/x/net/html"
)

var DefaultDropTags = []string{
	"nav",
	"aside",
	"header",
	"footer",
	"script",
	"style",
	"noscript",
	"template",
	"svg",
}

var DefaultDropHints = []string{
	"sidebar",
	"sidenav",
	"toc",
	"table-of-contents",
	"breadcrumb",
	"breadcrumbs",
	"menu",
	"navbar",
	"nav",
	"footer",
	"header",
}

type Options struct {
	UseDefaultRules bool
	DropTags        []string
	DropHints       []string
	DropAriaHidden  bool
}

type cleanerRules struct {
	blockedTags    map[string]struct{}
	blockedHints   []string
	dropAriaHidden bool
}

func DefaultOptions() Options {
	return Options{
		UseDefaultRules: true,
		DropAriaHidden:  true,
	}
}

func CleanHTML(raw string) (string, error) {
	return CleanHTMLWithOptions(raw, DefaultOptions())
}

func CleanHTMLWithOptions(raw string, opts Options) (string, error) {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return "", err
	}

	rules := buildRules(opts)
	cleanNode(doc, rules)

	var b strings.Builder
	if err := html.Render(&b, doc); err != nil {
		return "", err
	}
	return b.String(), nil
}

func buildRules(opts Options) cleanerRules {
	blockedTags := make(map[string]struct{})
	blockedHints := make([]string, 0, len(DefaultDropHints)+len(opts.DropHints))

	if opts.UseDefaultRules {
		for _, tag := range DefaultDropTags {
			normalized := normalizeRuleValue(tag)
			if normalized == "" {
				continue
			}
			blockedTags[normalized] = struct{}{}
		}
		blockedHints = append(blockedHints, normalizeRuleSlice(DefaultDropHints)...)
	}
	for _, tag := range opts.DropTags {
		normalized := normalizeRuleValue(tag)
		if normalized == "" {
			continue
		}
		blockedTags[normalized] = struct{}{}
	}
	blockedHints = append(blockedHints, normalizeRuleSlice(opts.DropHints)...)
	blockedHints = dedupePreserveOrder(blockedHints)

	return cleanerRules{
		blockedTags:    blockedTags,
		blockedHints:   blockedHints,
		dropAriaHidden: opts.DropAriaHidden,
	}
}

func cleanNode(node *html.Node, rules cleanerRules) {
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		if shouldDropNode(child, rules) {
			node.RemoveChild(child)
			child = next
			continue
		}
		cleanNode(child, rules)
		child = next
	}
}

func shouldDropNode(n *html.Node, rules cleanerRules) bool {
	if n.Type != html.ElementNode {
		return false
	}

	tag := normalizeRuleValue(n.Data)
	if _, blocked := rules.blockedTags[tag]; blocked {
		return true
	}

	if len(rules.blockedHints) > 0 {
		// Common docs layout noise (sidebar, toc, breadcrumbs, global nav).
		classID := strings.ToLower(attr(n, "class") + " " + attr(n, "id") + " " + attr(n, "role"))
		for _, hint := range rules.blockedHints {
			if strings.Contains(classID, hint) {
				return true
			}
		}
	}

	if rules.dropAriaHidden && strings.EqualFold(attr(n, "aria-hidden"), "true") {
		return true
	}

	return false
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func normalizeRuleSlice(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		normalized := normalizeRuleValue(value)
		if normalized == "" {
			continue
		}
		out = append(out, normalized)
	}
	return out
}

func normalizeRuleValue(in string) string {
	return strings.ToLower(strings.TrimSpace(in))
}

func dedupePreserveOrder(values []string) []string {
	if len(values) == 0 {
		return values
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
