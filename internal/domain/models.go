package domain

// PageInfo holds the analysis results for a crawled page.
type PageInfo struct {
	URL               string
	Title             string
	HTMLVersion       string
	InternalLinks     int
	ExternalLinks     int
	InaccessibleLinks int
	HasLoginForm      bool
}

// LinkAnalysis holds the result of link extraction from an HTML document.
type LinkAnalysis struct {
	InternalLinks int
	ExternalLinks int
	Links         []string // deduplicated resolved HTTP(S) URLs for accessibility checking
}
