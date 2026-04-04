package domain

import "context"

// Fetcher retrieves raw HTML content from a URL.
type Fetcher interface {
	Fetch(ctx context.Context, url string) (htmlBody string, err error)
}

// Analyzer extracts structured information from raw HTML.
type Analyzer interface {
	Analyze(ctx context.Context, htmlBody string, pageURL string) (PageInfo, error)
}

// Crawler orchestrates fetching and analysis of a web page.
type Crawler interface {
	Crawl(ctx context.Context, url string) (PageInfo, error)
}

// LinkAnalyzer extracts and classifies links from raw HTML.
type LinkAnalyzer interface {
	AnalyzeLinks(ctx context.Context, htmlBody string, pageURL string) (LinkAnalysis, error)
}

// LinkChecker tests whether URLs are accessible.
type LinkChecker interface {
	CheckLinks(ctx context.Context, urls []string) (inaccessible int, err error)
}
