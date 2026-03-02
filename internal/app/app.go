package app

import (
	"context"
	"fmt"
	"log"
	"sync"

	"git.lemtech.ru/rusernam/url2doc/internal/config"
	"git.lemtech.ru/rusernam/url2doc/internal/normalize"
	"git.lemtech.ru/rusernam/url2doc/internal/renderclient"
)

type result struct {
	source string
	final  string
	title  string
	status int
	err    error
}

func Run(ctx context.Context, cfg config.Config) error {
	client := renderclient.New(cfg.RenderEndpoint, cfg.RenderTimeout, cfg.RenderRetryMax)

	starts := make([]string, 0, len(cfg.Starts))
	for _, s := range cfg.Starts {
		norm, err := normalize.NormalizeURL(s)
		if err != nil {
			return fmt.Errorf("normalize start URL %q: %w", s, err)
		}
		starts = append(starts, norm.String())
	}

	sem := make(chan struct{}, cfg.Concurrency)
	out := make(chan result, len(starts))
	var wg sync.WaitGroup

	for _, start := range starts {
		start := start
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			resp, err := client.Render(ctx, renderclient.RenderRequest{
				URL:    start,
				WaitMS: cfg.RenderWaitMS,
			})
			if err != nil {
				out <- result{source: start, err: err}
				return
			}
			out <- result{
				source: start,
				final:  resp.FinalURL,
				title:  resp.Title,
				status: resp.Status,
			}
		}()
	}

	wg.Wait()
	close(out)

	var failed int
	for r := range out {
		if r.err != nil {
			failed++
			log.Printf("[error] start=%s err=%v", r.source, r.err)
			continue
		}
		log.Printf("[rendered] source=%s final=%s status=%d title=%q", r.source, r.final, r.status, r.title)
	}

	if failed > 0 {
		return fmt.Errorf("render failures: %d", failed)
	}
	return nil
}
