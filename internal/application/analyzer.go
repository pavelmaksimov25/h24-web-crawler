package application

import (
	"context"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// AnalyzerService orchestrates the URL analysis workflow.
type AnalyzerService struct {
	fetcher  domain.PageFetcher
	analyzer domain.PageAnalyzer
}

// NewAnalyzerService constructs the service with injected dependencies.
func NewAnalyzerService(f domain.PageFetcher, a domain.PageAnalyzer) *AnalyzerService {
	return &AnalyzerService{fetcher: f, analyzer: a}
}

// Analyze validates the URL, then fetches and analyzes the page concurrently
// with context cancellation support.
func (s *AnalyzerService) Analyze(ctx context.Context, rawURL string) (domain.PageInfo, error) {
	if err := domain.ValidateURL(rawURL); err != nil {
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
		ch <- result{info: info}
	}()

	select {
	case r := <-ch:
		return r.info, r.err
	case <-ctx.Done():
		return domain.PageInfo{}, ctx.Err()
	}
}
