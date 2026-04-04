package application

import (
	"context"
	"fmt"
	"net/url"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// WebPageCrawler orchestrates the URL crawling workflow.
type WebPageCrawler struct {
	fetcher      domain.Fetcher
	analyzer     domain.Analyzer
	linkAnalyzer domain.LinkAnalyzer
	linkChecker  domain.LinkChecker
}

// NewWebPageCrawler constructs the crawler with injected dependencies.
func NewWebPageCrawler(f domain.Fetcher, a domain.Analyzer, la domain.LinkAnalyzer, lc domain.LinkChecker) *WebPageCrawler {
	return &WebPageCrawler{fetcher: f, analyzer: a, linkAnalyzer: la, linkChecker: lc}
}

func validateURL(rawURL string) error {
	if rawURL == "" {
		return domain.ErrInvalidURL
	}
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return domain.ErrInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return domain.ErrInvalidURL
	}
	if u.Host == "" {
		return domain.ErrInvalidURL
	}
	return nil
}

// Crawl validates the URL, then fetches and analyzes the page in a
// background goroutine with context cancellation support.
func (s *WebPageCrawler) Crawl(ctx context.Context, rawURL string) (domain.PageInfo, error) {
	if err := validateURL(rawURL); err != nil {
		return domain.PageInfo{}, err
	}

	type result struct {
		info domain.PageInfo
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		body, err := s.fetcher.Fetch(ctx, rawURL)
		if err != nil {
			ch <- result{err: err}
			return
		}
		info, err := s.analyzer.Analyze(ctx, body, rawURL)
		if err != nil {
			ch <- result{err: err}
			return
		}
		info.URL = rawURL

		linkResult, err := s.linkAnalyzer.AnalyzeLinks(ctx, body, rawURL)
		if err != nil {
			ch <- result{err: err}
			return
		}
		info.InternalLinks = linkResult.InternalLinks
		info.ExternalLinks = linkResult.ExternalLinks

		inaccessible, err := s.linkChecker.CheckLinks(ctx, linkResult.Links)
		if err != nil {
			ch <- result{err: err}
			return
		}
		info.InaccessibleLinks = inaccessible

		ch <- result{info: info}
	}()

	select {
	case r := <-ch:
		return r.info, r.err
	case <-ctx.Done():
		select {
		case r := <-ch:
			return r.info, r.err
		default:
			return domain.PageInfo{}, fmt.Errorf("%w: %v", domain.ErrFetchFailed, ctx.Err())
		}
	}
}
