package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"git.lemtech.ru/rusernam/url2doc/internal/config"
	"git.lemtech.ru/rusernam/url2doc/internal/convert"
	"git.lemtech.ru/rusernam/url2doc/internal/crawl"
	"git.lemtech.ru/rusernam/url2doc/internal/httpclient"
	"git.lemtech.ru/rusernam/url2doc/internal/imgcache"
	"git.lemtech.ru/rusernam/url2doc/internal/normalize"
	"git.lemtech.ru/rusernam/url2doc/internal/renderclient"
	"git.lemtech.ru/rusernam/url2doc/internal/report"
	"git.lemtech.ru/rusernam/url2doc/internal/rewrite"
	"git.lemtech.ru/rusernam/url2doc/internal/robots"
	"git.lemtech.ru/rusernam/url2doc/internal/urlfilter"
	"git.lemtech.ru/rusernam/url2doc/internal/writeout"
)

// fetchFunc is the unified page-fetch abstraction accepted by renderWorker.
// Both the native Go HTTP client and the browser render client satisfy it.
type fetchFunc func(ctx context.Context, rawURL string) (renderclient.RenderResponse, error)

type stats struct {
	rendered         int
	saved            int
	skippedExists    int
	skippedDepth     int
	skippedHost      int
	skippedDenyPath  int
	skippedAllowPath int
	skippedRobots    int
	skippedVisited   int
	skippedVariants  int
	filteredTracking int
	renderErrors     int
	writeErrors      int
	normalizeErrors  int
	rewriteErrors    int
	reportErrors     int
	robotsErrors     int
	serviceDown      int
	lastRenderErr    error
}

type renderResult struct {
	item crawl.Item
	resp renderclient.RenderResponse
	err  error
}

func Run(ctx context.Context, cfg config.Config) error {
	startedAt := time.Now().UTC()

	// Build the fetch function based on --browser.
	// Without --browser the fast native Go HTTP client is used; no Python service needed.
	// With --browser the Python render service (camoufox/playwright) handles JS-heavy pages.
	var fetch fetchFunc
	if cfg.Browser {
		rc := renderclient.New(cfg.RenderEndpoint, cfg.RenderTimeout, cfg.RenderRetryMax)
		waitMS := cfg.RenderWaitMS
		fetch = func(ctx context.Context, rawURL string) (renderclient.RenderResponse, error) {
			return rc.Render(ctx, renderclient.RenderRequest{URL: rawURL, WaitMS: waitMS})
		}
		log.Printf("[info] render backend: browser (camoufox/playwright) via %s", cfg.RenderEndpoint)
	} else {
		hc := httpclient.New(cfg.RenderTimeout)
		fetch = hc.Fetch
		log.Printf("[info] render backend: native Go HTTP client")
	}

	frontier, err := crawl.NewFrontier(cfg.MaxVariantsPerPath)
	if err != nil {
		return err
	}

	st := stats{}
	filterOpts := urlfilter.Options{
		AllowPathPrefixes:     cfg.AllowPathPrefixes,
		DenyPathPrefixes:      cfg.DenyPathPrefixes,
		DropTrackingQuery:     cfg.DropTrackingQuery,
		TrackingParamPrefixes: cfg.TrackingParamPrefixes,
	}
	cleanerOpts := convert.DefaultOptions()
	cleanerOpts.UseDefaultRules = cfg.CleanerUseDefaults
	cleanerOpts.DropTags = cfg.CleanerDropTags
	cleanerOpts.DropHints = cfg.CleanerDropHints
	cleanerOpts.DropSelectors = cfg.CleanerDropSelectors

	var imgCache *imgcache.Cache
	if cfg.SaveImages {
		imgCache = imgcache.New(cfg.OutDir, cfg.RenderTimeout)
	}

	var robotsChecker *robots.Checker
	if cfg.RespectRobots {
		robotsChecker = robots.NewChecker(cfg.RobotsUserAgent, cfg.RenderTimeout)
	}

	isAllowedByRobots := func(u *url.URL) bool {
		if robotsChecker == nil {
			return true
		}
		allowed, err := robotsChecker.Allowed(ctx, u)
		if err != nil {
			st.robotsErrors++
			log.Printf("[robots_error] url=%s err=%v", u.String(), err)
			return true
		}
		if !allowed {
			st.skippedRobots++
			log.Printf("[skip_robots] url=%s", u.String())
			return false
		}
		return true
	}

	allowedHosts := make(map[string]struct{}, len(cfg.Starts))
	for _, s := range cfg.Starts {
		norm, err := normalize.NormalizeURL(s)
		if err != nil {
			return fmt.Errorf("normalize start URL %q: %w", s, err)
		}
		filtered := urlfilter.Apply(norm, filterOpts)
		if !filtered.Kept {
			switch filtered.SkipReason {
			case "denied_path":
				st.skippedDenyPath++
			case "not_in_allowed_path":
				st.skippedAllowPath++
			}
			log.Printf("[skip_start] url=%s reason=%s", norm.String(), filtered.SkipReason)
			continue
		}
		if filtered.Changed {
			st.filteredTracking++
		}
		norm = filtered.URL
		if !isAllowedByRobots(norm) {
			continue
		}

		allowedHosts[strings.ToLower(norm.Hostname())] = struct{}{}
		if ok, reason := frontier.Enqueue(norm, 0); !ok {
			log.Printf("[skip_start] url=%s reason=%s", norm.String(), reason)
		}
	}
	if frontier.Len() == 0 {
		return errors.New("nothing to crawl after start URL normalization")
	}

	if len(cfg.AllowPathPrefixes) > 0 {
		log.Printf("[info] path constraint active: only crawling paths with prefix(es) %v", cfg.AllowPathPrefixes)
	}

	pagesByURL := make(map[string]report.Page)
	edgesByKey := make(map[string]report.Edge)

	jobs := make(chan crawl.Item, cfg.Concurrency)
	results := make(chan renderResult, cfg.Concurrency)

	var workers sync.WaitGroup
	for i := 0; i < cfg.Concurrency; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			renderWorker(ctx, fetch, jobs, results)
		}()
	}

	inFlight := 0
	limitLogged := false

	for frontier.Len() > 0 || inFlight > 0 {
		if st.saved >= cfg.MaxPages && !limitLogged {
			log.Printf("[limit] reached max-pages=%d", cfg.MaxPages)
			limitLogged = true
		}

		for inFlight < cfg.Concurrency && frontier.Len() > 0 && st.saved < cfg.MaxPages {
			item, ok := frontier.Dequeue()
			if !ok {
				break
			}
			if cfg.MaxDepth >= 0 && item.Depth > cfg.MaxDepth {
				st.skippedDepth++
				continue
			}
			if !isAllowedByRobots(item.URL) {
				continue
			}

			select {
			case jobs <- item:
				inFlight++
			case <-ctx.Done():
				close(jobs)
				workers.Wait()
				return ctx.Err()
			}
		}

		if inFlight == 0 {
			break
		}

		var result renderResult
		select {
		case result = <-results:
			inFlight--
		case <-ctx.Done():
			close(jobs)
			workers.Wait()
			return ctx.Err()
		}

		if result.err != nil {
			st.renderErrors++
			st.lastRenderErr = result.err
			if errors.Is(result.err, renderclient.ErrServiceUnavailable) {
				st.serviceDown++
			}
			log.Printf("[render_error] url=%s err=%v", result.item.URL.String(), result.err)
			continue
		}
		st.rendered++

		finalURL, err := normalizeFinalURL(result.item.URL, result.resp.FinalURL)
		if err != nil {
			st.normalizeErrors++
			log.Printf("[normalize_error] request=%s final=%s err=%v", result.item.URL.String(), result.resp.FinalURL, err)
			continue
		}
		if _, ok := allowedHosts[strings.ToLower(finalURL.Hostname())]; !ok {
			st.skippedHost++
			log.Printf("[skip_host] request=%s final=%s", result.item.URL.String(), finalURL.String())
			continue
		}
		filteredFinal := urlfilter.Apply(finalURL, filterOpts)
		if !filteredFinal.Kept {
			switch filteredFinal.SkipReason {
			case "denied_path":
				st.skippedDenyPath++
			case "not_in_allowed_path":
				st.skippedAllowPath++
			}
			log.Printf("[skip_filtered] url=%s reason=%s", finalURL.String(), filteredFinal.SkipReason)
			continue
		}
		if filteredFinal.Changed {
			st.filteredTracking++
		}
		finalURL = filteredFinal.URL
		if !isAllowedByRobots(finalURL) {
			continue
		}

		rewritten, err := rewrite.RewriteHTMLLinks(result.resp.HTML, finalURL, rewrite.Options{
			OutDir:       cfg.OutDir,
			AllowedHosts: allowedHosts,
			Filter:       filterOpts,
		})
		if err != nil {
			st.rewriteErrors++
			log.Printf("[rewrite_error] url=%s err=%v", finalURL.String(), err)
			continue
		}
		st.skippedHost += rewritten.SkippedHost
		st.skippedDenyPath += rewritten.SkippedDeniedPath
		st.filteredTracking += rewritten.FilteredTracking

		htmlBody := rewritten.HTML

		// Download images and rewrite to local relative paths
		if imgCache != nil {
			htmlBody = imgCache.RewriteHTMLImages(ctx, htmlBody, finalURL, rewritten.SourcePath)
		}

		mdBody, err := convert.HTMLToMarkdownWithOptions(htmlBody, cleanerOpts)
		if err != nil {
			st.writeErrors++
			log.Printf("[convert_error] url=%s err=%v", finalURL.String(), err)
			continue
		}

		// Append navigation footer (back link + sitemap)
		mdBody = appendNavFooter(mdBody, rewritten.SourcePath, cfg.OutDir)

		outPath := rewritten.SourcePath
		doc := writeout.Document{
			SourceURL:   result.item.URL.String(),
			FinalURL:    finalURL.String(),
			FetchedAt:   time.Now().UTC(),
			Title:       result.resp.Title,
			ContentType: result.resp.ContentType,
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

		relOutPath, err := filepath.Rel(cfg.OutDir, outPath)
		if err != nil {
			relOutPath = outPath
		}
		sourceStorageKey := normalize.StorageKey(finalURL)
		pagesByURL[sourceStorageKey] = report.Page{
			URL:   finalURL.String(),
			Title: result.resp.Title,
			Path:  filepath.ToSlash(relOutPath),
		}

		for _, e := range rewritten.Edges {
			relFrom, err := filepath.Rel(cfg.OutDir, e.FromPath)
			if err != nil {
				relFrom = e.FromPath
			}
			relTo, err := filepath.Rel(cfg.OutDir, e.ToPath)
			if err != nil {
				relTo = e.ToPath
			}
			edgeKey := e.FromURL + "->" + e.ToURL
			edgesByKey[edgeKey] = report.Edge{
				FromURL:  e.FromURL,
				ToURL:    e.ToURL,
				FromPath: filepath.ToSlash(relFrom),
				ToPath:   filepath.ToSlash(relTo),
			}
		}

		for _, target := range rewritten.InternalTargets {
			if !isAllowedByRobots(target) {
				continue
			}
			enqueued, reason := frontier.Enqueue(target, result.item.Depth+1)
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

	close(jobs)
	workers.Wait()

	pages := make([]report.Page, 0, len(pagesByURL))
	for _, p := range pagesByURL {
		pages = append(pages, p)
	}
	edges := make([]report.Edge, 0, len(edgesByKey))
	for _, e := range edgesByKey {
		edges = append(edges, e)
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i].URL < pages[j].URL })
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].FromURL == edges[j].FromURL {
			return edges[i].ToURL < edges[j].ToURL
		}
		return edges[i].FromURL < edges[j].FromURL
	})

	if len(pages) > 0 {
		if err := report.WriteSitemap(cfg.OutDir, pages); err != nil {
			st.reportErrors++
			log.Printf("[report_error] sitemap err=%v", err)
		}
		if err := report.WriteGraph(cfg.OutDir, pages, edges); err != nil {
			st.reportErrors++
			log.Printf("[report_error] graph err=%v", err)
		}
	}

	if cfg.WriteRunReport {
		finishedAt := time.Now().UTC()
		run := report.RunReport{
			StartedAt:  startedAt,
			FinishedAt: finishedAt,
			DurationMS: finishedAt.Sub(startedAt).Milliseconds(),
			Config: report.RunConfig{
				Starts:                cfg.Starts,
				OutDir:                cfg.OutDir,
				RenderEndpoint:        cfg.RenderEndpoint,
				AutoRenderService:     cfg.AutoRenderService,
				Browser:               cfg.Browser,
				Concurrency:           cfg.Concurrency,
				MaxPages:              cfg.MaxPages,
				MaxDepth:              cfg.MaxDepth,
				MaxVariantsPerPath:    cfg.MaxVariantsPerPath,
				DenyPathPrefixes:      cfg.DenyPathPrefixes,
				DropTrackingQuery:     cfg.DropTrackingQuery,
				TrackingParamPrefixes: cfg.TrackingParamPrefixes,
				CleanerUseDefaults:    cfg.CleanerUseDefaults,
				CleanerDropTags:       cfg.CleanerDropTags,
				CleanerDropHints:      cfg.CleanerDropHints,
				CleanerDropSelectors:  cfg.CleanerDropSelectors,
				Overwrite:             cfg.Overwrite,
				RenderTimeout:         cfg.RenderTimeout.String(),
				RenderRetryMax:        cfg.RenderRetryMax,
				RenderWaitMS:          cfg.RenderWaitMS,
				RespectRobots:         cfg.RespectRobots,
				RobotsUserAgent:       cfg.RobotsUserAgent,
			},
			Stats: report.RunStats{
				Rendered: st.rendered,
				Saved:    st.saved,
				Skipped: map[string]int{
					"exists":                st.skippedExists,
					"depth":                 st.skippedDepth,
					"host":                  st.skippedHost,
					"denied_path":           st.skippedDenyPath,
					"not_in_allowed_path":   st.skippedAllowPath,
					"robots_txt":            st.skippedRobots,
					"visited":               st.skippedVisited,
					"max_variants_per_path": st.skippedVariants,
				},
				Errors: map[string]int{
					"render":       st.renderErrors,
					"write":        st.writeErrors,
					"normalize":    st.normalizeErrors,
					"rewrite":      st.rewriteErrors,
					"report":       st.reportErrors,
					"robots_fetch": st.robotsErrors,
				},
				Filtered: map[string]int{
					"tracking_query": st.filteredTracking,
				},
			},
			Pages: len(pages),
			Edges: len(edges),
			Artifacts: report.Artifacts{
				FirstPagePath:   firstPagePath(pages),
				SitemapPath:     filepath.ToSlash(filepath.Join(cfg.OutDir, "sitemap.md")),
				GraphPath:       filepath.ToSlash(filepath.Join(cfg.OutDir, "graph.json")),
				RunReportPath:   filepath.ToSlash(filepath.Join(cfg.OutDir, "run-report.json")),
				RunReportMDPath: filepath.ToSlash(filepath.Join(cfg.OutDir, "run-report.md")),
			},
		}
		if err := report.WriteRunReport(cfg.OutDir, run); err != nil {
			st.reportErrors++
			log.Printf("[report_error] run-report err=%v", err)
		}
		if err := report.WriteRunReportMarkdown(cfg.OutDir, run); err != nil {
			st.reportErrors++
			log.Printf("[report_error] run-report-md err=%v", err)
		}
	}

	// Post-crawl: add "← Up" nav links where the parent exists, and strip
	// any internal .md links whose target page was not actually saved.
	postProcessPages(cfg.OutDir, pages)

	log.Printf("[summary] rendered=%d saved=%d skipped_exists=%d skipped_depth=%d skipped_host=%d skipped_deny_path=%d skipped_allow_path=%d skipped_robots=%d skipped_visited=%d skipped_variants=%d filtered_tracking=%d render_errors=%d write_errors=%d normalize_errors=%d rewrite_errors=%d report_errors=%d robots_errors=%d pages=%d edges=%d",
		st.rendered, st.saved, st.skippedExists, st.skippedDepth, st.skippedHost, st.skippedDenyPath, st.skippedAllowPath, st.skippedRobots, st.skippedVisited, st.skippedVariants, st.filteredTracking, st.renderErrors, st.writeErrors, st.normalizeErrors, st.rewriteErrors, st.reportErrors, st.robotsErrors, len(pages), len(edges))

	if st.saved == 0 && st.renderErrors > 0 {
		if st.serviceDown > 0 {
			return fmt.Errorf(
				"render service unavailable at %s; start it first (e.g. `make run-render` or `powershell -ExecutionPolicy Bypass -File scripts/run_render.ps1`) or pass --render-url",
				cfg.RenderEndpoint,
			)
		}
		isTimeout := st.lastRenderErr != nil &&
			strings.Contains(st.lastRenderErr.Error(), "render request timeout")
		if isTimeout {
			return fmt.Errorf(
				"crawl finished with %d render timeout(s) and no saved pages; try increasing --render-timeout (current: %s): %v",
				st.renderErrors, cfg.RenderTimeout, st.lastRenderErr,
			)
		}
		return fmt.Errorf(
			"crawl finished with %d render error(s) and no saved pages: %v",
			st.renderErrors, st.lastRenderErr,
		)
	}
	return nil
}

// appendNavFooter adds a sitemap link at the bottom of each markdown page.
// "← Up" links are added in a post-crawl pass (postProcessPages / addUpLink)
// after we know which parent pages were actually saved.
func appendNavFooter(body, outPath, outDir string) string {
	sitemapAbs := filepath.Join(outDir, "sitemap.md")
	relSitemap, err := filepath.Rel(filepath.Dir(outPath), sitemapAbs)
	if err != nil || relSitemap == "" {
		relSitemap = "sitemap.md"
	}
	relSitemap = filepath.ToSlash(relSitemap)
	return strings.TrimRight(body, "\n") + "\n\n---\n*[Sitemap](" + relSitemap + ")*\n"
}

func renderWorker(
	ctx context.Context,
	fetch fetchFunc,
	jobs <-chan crawl.Item,
	results chan<- renderResult,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case item, ok := <-jobs:
			if !ok {
				return
			}
			resp, err := fetch(ctx, item.URL.String())
			select {
			case results <- renderResult{item: item, resp: resp, err: err}:
			case <-ctx.Done():
				return
			}
		}
	}
}

func normalizeFinalURL(requestURL *url.URL, finalRaw string) (*url.URL, error) {
	finalRaw = strings.TrimSpace(finalRaw)
	if finalRaw == "" {
		return requestURL, nil
	}
	return normalize.NormalizeURL(finalRaw)
}
