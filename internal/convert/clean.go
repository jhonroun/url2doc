package convert

import (
	"strings"

	"golang.org/x/net/html"
)

var blockedTags = map[string]struct{}{
	"nav":      {},
	"aside":    {},
	"header":   {},
	"footer":   {},
	"script":   {},
	"style":    {},
	"noscript": {},
	"template": {},
	"svg":      {},
}

var blockedClassHints = []string{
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

func CleanHTML(raw string) (string, error) {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return "", err
	}

	cleanNode(doc)

	var b strings.Builder
	if err := html.Render(&b, doc); err != nil {
		return "", err
	}
	return b.String(), nil
}

func cleanNode(node *html.Node) {
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		if shouldDropNode(child) {
			node.RemoveChild(child)
			child = next
			continue
		}
		cleanNode(child)
		child = next
	}
}

func shouldDropNode(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}

	tag := strings.ToLower(strings.TrimSpace(n.Data))
	if _, blocked := blockedTags[tag]; blocked {
		return true
	}

	// Common docs layout noise (sidebar, toc, breadcrumbs, global nav).
	classID := strings.ToLower(attr(n, "class") + " " + attr(n, "id") + " " + attr(n, "role"))
	for _, hint := range blockedClassHints {
		if strings.Contains(classID, hint) {
			return true
		}
	}

	if strings.EqualFold(attr(n, "aria-hidden"), "true") {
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
