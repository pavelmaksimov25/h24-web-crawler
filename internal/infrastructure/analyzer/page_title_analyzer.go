package analyzer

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
func (a *PageTitleAnalyzer) Analyze(ctx context.Context, htmlBody string, pageURL string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return a.AnalyzeNode(ctx, doc, pageURL)
}

// AnalyzeNode extracts the page title from a pre-parsed document.
func (a *PageTitleAnalyzer) AnalyzeNode(_ context.Context, doc *html.Node, _ string) (domain.PageInfo, error) {
	return domain.PageInfo{
		Title: extractTitle(doc),
	}, nil
}

func extractTitle(n *html.Node) string {
	if n.Type == html.ElementNode && n.Data == "title" {
		return strings.TrimSpace(textContent(n))
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if t := extractTitle(c); t != "" {
			return t
		}
	}
	return ""
}

func textContent(n *html.Node) string {
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			sb.WriteString(c.Data)
		}
	}
	return sb.String()
}
