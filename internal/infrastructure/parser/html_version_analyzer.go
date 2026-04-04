package parser

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// HtmlVersionAnalyzer detects the HTML version from a document's DOCTYPE.
type HtmlVersionAnalyzer struct{}

// NewHtmlVersionAnalyzer creates a new HtmlVersionAnalyzer.
func NewHtmlVersionAnalyzer() *HtmlVersionAnalyzer {
	return &HtmlVersionAnalyzer{}
}

// Analyze parses the HTML and returns a partial PageInfo with HTMLVersion populated.
func (a *HtmlVersionAnalyzer) Analyze(_ context.Context, htmlBody string, _ string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return domain.PageInfo{
		HTMLVersion: detectHTMLVersion(doc),
	}, nil
}
