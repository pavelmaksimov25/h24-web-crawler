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

// LinkAnalyzer extracts and classifies links from raw HTML.
type LinkAnalyzer interface {
	AnalyzeLinks(ctx context.Context, htmlBody string, pageURL string) (LinkAnalysis, error)
}

// LinkChecker tests whether URLs are accessible.
type LinkChecker interface {
	CheckLinks(ctx context.Context, urls []string) (inaccessible int, err error)
}
