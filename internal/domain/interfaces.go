package domain

import (
	"context"

	"golang.org/x/net/html"
)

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

// NodeAnalyzer extracts structured information from a pre-parsed HTML node tree.
type NodeAnalyzer interface {
	AnalyzeNode(ctx context.Context, doc *html.Node, pageURL string) (PageInfo, error)
}

// LinkChecker tests whether URLs are accessible.
type LinkChecker interface {
	CheckLinks(ctx context.Context, urls []string) (inaccessible int, err error)
}
