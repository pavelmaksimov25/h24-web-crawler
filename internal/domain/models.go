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
