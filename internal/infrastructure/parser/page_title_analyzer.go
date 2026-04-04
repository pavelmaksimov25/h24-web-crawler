package parser

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// PageTitleAnalyzer extracts the page title from an HTML document.
type PageTitleAnalyzer struct{}

// NewPageTitleAnalyzer creates a new PageTitleAnalyzer.
func NewPageTitleAnalyzer() *PageTitleAnalyzer {
	return &PageTitleAnalyzer{}
}

// Analyze parses the HTML and returns a partial PageInfo with Title populated.
func (a *PageTitleAnalyzer) Analyze(_ context.Context, htmlBody string, _ string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return domain.PageInfo{
		Title: extractTitle(doc),
	}, nil
}
