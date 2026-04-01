package domain

import "context"

// PageInfo holds the analysis results for a crawled page.
type PageInfo struct {
	URL         string
	Title       string
	HTMLVersion string
}

// PageFetcher retrieves raw HTML content from a URL.
type PageFetcher interface {
	Fetch(ctx context.Context, url string) (htmlBody string, err error)
}

// PageAnalyzer extracts structured information from raw HTML.
type PageAnalyzer interface {
	Analyze(ctx context.Context, htmlBody string) (PageInfo, error)
}
