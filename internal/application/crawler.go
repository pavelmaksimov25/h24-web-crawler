package application

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// WebPageCrawler orchestrates the URL crawling workflow.
type WebPageCrawler struct {
	fetcher  domain.Fetcher
	analyzer domain.Analyzer
	timeout  time.Duration
}

// NewWebPageCrawler constructs the crawler with injected dependencies and a crawl timeout.
func NewWebPageCrawler(fetcher domain.Fetcher, analyzer domain.Analyzer, timeout time.Duration) *WebPageCrawler {
	return &WebPageCrawler{fetcher: fetcher, analyzer: analyzer, timeout: timeout}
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

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	if ctx.Err() != nil {
		return domain.PageInfo{}, fmt.Errorf("%w: %v", domain.ErrCrawlTimeout, ctx.Err())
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
		ch <- result{info: info}
	}()

	select {
	case r := <-ch:
		if r.err != nil && ctx.Err() != nil {
			return domain.PageInfo{}, fmt.Errorf("%w: %v", domain.ErrCrawlTimeout, ctx.Err())
		}
		return r.info, r.err
	case <-ctx.Done():
		select {
		case r := <-ch:
			if r.err != nil {
				return domain.PageInfo{}, fmt.Errorf("%w: %v", domain.ErrCrawlTimeout, ctx.Err())
			}
			return r.info, nil
		default:
			return domain.PageInfo{}, fmt.Errorf("%w: %v", domain.ErrCrawlTimeout, ctx.Err())
		}
	}
}
