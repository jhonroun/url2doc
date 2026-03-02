package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"git.lemtech.ru/rusernam/url2doc/internal/config"
	"git.lemtech.ru/rusernam/url2doc/internal/convert"
	"git.lemtech.ru/rusernam/url2doc/internal/crawl"
	"git.lemtech.ru/rusernam/url2doc/internal/extract"
	"git.lemtech.ru/rusernam/url2doc/internal/mapurl"
	"git.lemtech.ru/rusernam/url2doc/internal/normalize"
	"git.lemtech.ru/rusernam/url2doc/internal/renderclient"
	"git.lemtech.ru/rusernam/url2doc/internal/writeout"
)

type stats struct {
	rendered         int
	saved            int
	skippedExists    int
	skippedDepth     int
	skippedHost      int
	skippedVisited   int
	skippedVariants  int
	renderErrors     int
	writeErrors      int
	normalizeErrors  int
	extractLinkError int
}

func Run(ctx context.Context, cfg config.Config) error {
	client := renderclient.New(cfg.RenderEndpoint, cfg.RenderTimeout, cfg.RenderRetryMax)
	frontier, err := crawl.NewFrontier(cfg.MaxVariantsPerPath)
	if err != nil {
		return err
	}

	allowedHosts := make(map[string]struct{}, len(cfg.Starts))
	for _, s := range cfg.Starts {
		norm, err := normalize.NormalizeURL(s)
		if err != nil {
			return fmt.Errorf("normalize start URL %q: %w", s, err)
		}
		allowedHosts[strings.ToLower(norm.Hostname())] = struct{}{}
		if ok, reason := frontier.Enqueue(norm, 0); !ok {
			log.Printf("[skip_start] url=%s reason=%s", norm.String(), reason)
		}
	}
	if frontier.Len() == 0 {
		return errors.New("nothing to crawl after start URL normalization")
	}

	st := stats{}
	for frontier.Len() > 0 {
		if st.saved >= cfg.MaxPages {
			log.Printf("[limit] reached max-pages=%d", cfg.MaxPages)
			break
		}

		item, ok := frontier.Dequeue()
		if !ok {
			break
		}
		if cfg.MaxDepth >= 0 && item.Depth > cfg.MaxDepth {
			st.skippedDepth++
			continue
		}

		resp, err := client.Render(ctx, renderclient.RenderRequest{
			URL:    item.URL.String(),
			WaitMS: cfg.RenderWaitMS,
		})
		if err != nil {
			st.renderErrors++
			log.Printf("[render_error] url=%s err=%v", item.URL.String(), err)
			continue
		}
		st.rendered++

		finalURL, err := normalizeFinalURL(item.URL, resp.FinalURL)
		if err != nil {
			st.normalizeErrors++
			log.Printf("[normalize_error] request=%s final=%s err=%v", item.URL.String(), resp.FinalURL, err)
			continue
		}
		if _, ok := allowedHosts[strings.ToLower(finalURL.Hostname())]; !ok {
			st.skippedHost++
			log.Printf("[skip_host] request=%s final=%s", item.URL.String(), finalURL.String())
			continue
		}

		mdBody, err := convert.HTMLToMarkdown(resp.HTML)
		if err != nil {
			st.writeErrors++
			log.Printf("[convert_error] url=%s err=%v", finalURL.String(), err)
			continue
		}

		outPath, err := mapurl.ToFilePath(cfg.OutDir, finalURL)
		if err != nil {
			st.writeErrors++
			log.Printf("[path_error] url=%s err=%v", finalURL.String(), err)
			continue
		}

		doc := writeout.Document{
			SourceURL:   item.URL.String(),
			FinalURL:    finalURL.String(),
			FetchedAt:   time.Now().UTC(),
			Title:       resp.Title,
			ContentType: resp.ContentType,
			Body:        mdBody,
		}
		if err := writeout.WriteMarkdown(outPath, doc, cfg.Overwrite); err != nil {
			if errors.Is(err, writeout.ErrExists) {
				st.skippedExists++
			} else {
				st.writeErrors++
				log.Printf("[write_error] path=%s err=%v", outPath, err)
			}
		} else {
			st.saved++
			log.Printf("[saved] url=%s path=%s", finalURL.String(), outPath)
		}

		hrefs, err := extract.HrefsFromHTML(resp.HTML)
		if err != nil {
			st.extractLinkError++
			log.Printf("[extract_links_error] url=%s err=%v", finalURL.String(), err)
			continue
		}

		for _, href := range hrefs {
			resolved, err := normalize.ResolveAndNormalize(finalURL, href)
			if err != nil {
				continue
			}
			if _, ok := allowedHosts[strings.ToLower(resolved.Hostname())]; !ok {
				st.skippedHost++
				continue
			}

			enqueued, reason := frontier.Enqueue(resolved, item.Depth+1)
			if enqueued {
				continue
			}
			switch reason {
			case "visited":
				st.skippedVisited++
			case "max_variants_per_path":
				st.skippedVariants++
			}
		}
	}

	log.Printf("[summary] rendered=%d saved=%d skipped_exists=%d skipped_depth=%d skipped_host=%d skipped_visited=%d skipped_variants=%d render_errors=%d write_errors=%d normalize_errors=%d extract_link_errors=%d",
		st.rendered, st.saved, st.skippedExists, st.skippedDepth, st.skippedHost, st.skippedVisited, st.skippedVariants, st.renderErrors, st.writeErrors, st.normalizeErrors, st.extractLinkError)

	if st.saved == 0 && st.renderErrors > 0 {
		return fmt.Errorf("crawl finished with render errors and no saved pages")
	}
	return nil
}

func normalizeFinalURL(requestURL *url.URL, finalRaw string) (*url.URL, error) {
	finalRaw = strings.TrimSpace(finalRaw)
	if finalRaw == "" {
		return requestURL, nil
	}
	return normalize.NormalizeURL(finalRaw)
}
