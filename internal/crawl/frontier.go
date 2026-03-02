package crawl

import (
	"errors"
	"net/url"

	"git.lemtech.ru/rusernam/url2doc/internal/normalize"
)

type Item struct {
	URL   *url.URL
	Depth int
}

type Frontier struct {
	queue              []Item
	visited            map[string]struct{}
	variantsPerPath    map[string]int
	maxVariantsPerPath int
}

func NewFrontier(maxVariantsPerPath int) (*Frontier, error) {
	if maxVariantsPerPath < 1 {
		return nil, errors.New("maxVariantsPerPath must be >= 1")
	}
	return &Frontier{
		queue:              make([]Item, 0),
		visited:            make(map[string]struct{}),
		variantsPerPath:    make(map[string]int),
		maxVariantsPerPath: maxVariantsPerPath,
	}, nil
}

func (f *Frontier) Enqueue(u *url.URL, depth int) (bool, string) {
	if u == nil {
		return false, "nil_url"
	}

	key := normalize.StorageKey(u)
	if _, exists := f.visited[key]; exists {
		return false, "visited"
	}

	pathKey := u.Scheme + "://" + u.Host + u.Path
	if f.variantsPerPath[pathKey] >= f.maxVariantsPerPath {
		return false, "max_variants_per_path"
	}

	f.queue = append(f.queue, Item{
		URL:   u,
		Depth: depth,
	})
	f.visited[key] = struct{}{}
	f.variantsPerPath[pathKey]++
	return true, ""
}

func (f *Frontier) Dequeue() (Item, bool) {
	if len(f.queue) == 0 {
		return Item{}, false
	}
	item := f.queue[0]
	f.queue = f.queue[1:]
	return item, true
}

func (f *Frontier) Len() int {
	return len(f.queue)
}
