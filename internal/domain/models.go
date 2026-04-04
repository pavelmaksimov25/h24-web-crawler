package domain

// PageInfo holds the analysis results for a crawled page.
type PageInfo struct {
	URL               string
	Title             string
	HTMLVersion       string
	HeadingH1         int
	HeadingH2         int
	HeadingH3         int
	HeadingH4         int
	HeadingH5         int
	HeadingH6         int
	InternalLinks     int
	ExternalLinks     int
	InaccessibleLinks int
	HasLoginForm      bool
}
