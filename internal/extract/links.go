package extract

import (
	"strings"

	"golang.org/x/net/html"
)

func HrefsFromHTML(raw string) ([]string, error) {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	out := make([]string, 0, 32)

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, "a") {
			for _, a := range n.Attr {
				if strings.EqualFold(a.Key, "href") {
					href := strings.TrimSpace(a.Val)
					if href == "" {
						continue
					}
					if _, exists := seen[href]; exists {
						continue
					}
					seen[href] = struct{}{}
					out = append(out, href)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out, nil
}
