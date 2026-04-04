package domain

// ParsedDocument is an opaque wrapper around a parsed HTML tree.
// Created by the application layer after parsing, consumed by NodeAnalyzer
// implementations in infrastructure. Keeps the domain free of external
// parsing library dependencies.
type ParsedDocument struct {
	root any
}

// NewParsedDocument wraps a parsed tree root (typically *html.Node).
func NewParsedDocument(root any) ParsedDocument {
	return ParsedDocument{root: root}
}

// Root returns the underlying parsed tree root.
func (d ParsedDocument) Root() any {
	return d.root
}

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
