package application

import "github.com/pavelmaksimov25/h24-web-crawler/internal/domain"

// AnalyzerService orchestrates the URL analysis workflow.
type AnalyzerService struct {
	fetcher  domain.PageFetcher
	analyzer domain.PageAnalyzer
}

// NewAnalyzerService constructs the service with injected dependencies.
func NewAnalyzerService(f domain.PageFetcher, a domain.PageAnalyzer) *AnalyzerService {
	return &AnalyzerService{fetcher: f, analyzer: a}
}

// Analyze validates the URL, fetches the page, parses it, and returns results.
func (s *AnalyzerService) Analyze(rawURL string) (domain.PageInfo, error) {
	if err := domain.ValidateURL(rawURL); err != nil {
		return domain.PageInfo{}, err
	}
	body, err := s.fetcher.Fetch(rawURL)
	if err != nil {
		return domain.PageInfo{}, err
	}
	info, err := s.analyzer.Analyze(body)
	if err != nil {
		return domain.PageInfo{}, err
	}
	info.URL = rawURL
	return info, nil
}
