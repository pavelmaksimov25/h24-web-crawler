package application

import (
	"context"
	"fmt"
	"net/url"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// AnalyzerService orchestrates the URL analysis workflow.
type AnalyzerService struct {
	fetcher      domain.PageFetcher
	analyzer     domain.PageAnalyzer
	linkAnalyzer domain.LinkAnalyzer
	linkChecker  domain.LinkChecker
}

// NewAnalyzerService constructs the service with injected dependencies.
func NewAnalyzerService(f domain.PageFetcher, a domain.PageAnalyzer, la domain.LinkAnalyzer, lc domain.LinkChecker) *AnalyzerService {
	return &AnalyzerService{fetcher: f, analyzer: a, linkAnalyzer: la, linkChecker: lc}
}

// I decided to keep it here for now as making the whole new structure for 20 lines function is a bit overhead.
// Later could be extracted to the URL validator.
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

// Analyze validates the URL, then fetches and analyzes the page in a
// background goroutine with context cancellation support.
func (s *AnalyzerService) Analyze(ctx context.Context, rawURL string) (domain.PageInfo, error) {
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
		info, err := s.analyzer.Analyze(ctx, body)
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
		// Prefer the goroutine result if it completed at the same time as cancellation.
		select {
		case r := <-ch:
			return r.info, r.err
		default:
			return domain.PageInfo{}, fmt.Errorf("%w: %v", domain.ErrFetchFailed, ctx.Err())
		}
	}
}
