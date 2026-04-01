package domain

import "context"

// PageFetcher retrieves raw HTML content from a URL.
type PageFetcher interface {
	Fetch(ctx context.Context, url string) (htmlBody string, err error)
}

// PageAnalyzer extracts structured information from raw HTML.
type PageAnalyzer interface {
	Analyze(ctx context.Context, htmlBody string) (PageInfo, error)
}
