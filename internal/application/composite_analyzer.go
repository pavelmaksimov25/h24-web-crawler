package application

import (
	"context"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// CompositeAnalyzer runs multiple Analyzer implementations and merges their partial results.
type CompositeAnalyzer struct {
	analyzers []domain.Analyzer
}

// NewCompositeAnalyzer creates a CompositeAnalyzer from the given analyzers.
func NewCompositeAnalyzer(analyzers ...domain.Analyzer) *CompositeAnalyzer {
	return &CompositeAnalyzer{analyzers: analyzers}
}

// Analyze runs each child analyzer and merges the partial PageInfo results.
// Fails fast on the first error.
func (c *CompositeAnalyzer) Analyze(ctx context.Context, htmlBody string, pageURL string) (domain.PageInfo, error) {
	var merged domain.PageInfo
	for _, analyzer := range c.analyzers {
		partial, err := analyzer.Analyze(ctx, htmlBody, pageURL)
		if err != nil {
			return domain.PageInfo{}, err
		}
		merged = mergePageInfo(merged, partial)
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
