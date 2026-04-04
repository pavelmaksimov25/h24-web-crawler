package application

import (
	"context"
	"strings"
	"sync"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// NodeAnalyzer is an optional interface for analyzers that can work directly
// with a pre-parsed HTML node tree, avoiding redundant parsing.
type NodeAnalyzer interface {
	AnalyzeNode(ctx context.Context, doc *html.Node, pageURL string) (domain.PageInfo, error)
}

// CompositeAnalyzer runs multiple Analyzer implementations and merges their partial results.
type CompositeAnalyzer struct {
	analyzers []domain.Analyzer
}

// NewCompositeAnalyzer creates a CompositeAnalyzer from the given analyzers.
func NewCompositeAnalyzer(analyzers ...domain.Analyzer) *CompositeAnalyzer {
	return &CompositeAnalyzer{analyzers: analyzers}
}

// analyzerResult holds the output of a single analyzer goroutine.
type analyzerResult struct {
	info domain.PageInfo
	err  error
}

// Analyze parses the HTML once, runs all child analyzers concurrently,
// and merges results in registration order. Returns the first error by index.
func (c *CompositeAnalyzer) Analyze(ctx context.Context, htmlBody string, pageURL string) (domain.PageInfo, error) {
	if len(c.analyzers) == 0 {
		return domain.PageInfo{}, nil
	}

	doc, parseErr := html.Parse(strings.NewReader(htmlBody))

	results := make([]analyzerResult, len(c.analyzers))
	var wg sync.WaitGroup

	for idx, a := range c.analyzers {
		wg.Add(1)
		go func(idx int, analyzer domain.Analyzer) {
			defer wg.Done()
			if na, ok := analyzer.(NodeAnalyzer); ok && parseErr == nil {
				results[idx].info, results[idx].err = na.AnalyzeNode(ctx, doc, pageURL)
			} else {
				results[idx].info, results[idx].err = analyzer.Analyze(ctx, htmlBody, pageURL)
			}
		}(idx, a)
	}

	wg.Wait()

	var merged domain.PageInfo
	for _, res := range results {
		if res.err != nil {
			return domain.PageInfo{}, res.err
		}
		merged = mergePageInfo(merged, res.info)
	}
	return merged, nil
}

// mergePageInfo takes non-zero values from overlay into base.
func mergePageInfo(base, overlay domain.PageInfo) domain.PageInfo {
	if overlay.URL != "" {
		base.URL = overlay.URL
	}
	if overlay.Title != "" {
		base.Title = overlay.Title
	}
	if overlay.HTMLVersion != "" {
		base.HTMLVersion = overlay.HTMLVersion
	}
	if overlay.HeadingH1 != 0 {
		base.HeadingH1 = overlay.HeadingH1
	}
	if overlay.HeadingH2 != 0 {
		base.HeadingH2 = overlay.HeadingH2
	}
	if overlay.HeadingH3 != 0 {
		base.HeadingH3 = overlay.HeadingH3
	}
	if overlay.HeadingH4 != 0 {
		base.HeadingH4 = overlay.HeadingH4
	}
	if overlay.HeadingH5 != 0 {
		base.HeadingH5 = overlay.HeadingH5
	}
	if overlay.HeadingH6 != 0 {
		base.HeadingH6 = overlay.HeadingH6
	}
	if overlay.InternalLinks != 0 {
		base.InternalLinks = overlay.InternalLinks
	}
	if overlay.ExternalLinks != 0 {
		base.ExternalLinks = overlay.ExternalLinks
	}
	if overlay.InaccessibleLinks != 0 {
		base.InaccessibleLinks = overlay.InaccessibleLinks
	}
	if overlay.HasLoginForm {
		base.HasLoginForm = overlay.HasLoginForm
	}
	return base
}
