package analyzer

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
func (a *HtmlVersionAnalyzer) Analyze(ctx context.Context, htmlBody string, pageURL string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return a.AnalyzeNode(ctx, doc, pageURL)
}

// AnalyzeNode extracts the HTML version from a pre-parsed document.
func (a *HtmlVersionAnalyzer) AnalyzeNode(_ context.Context, doc *html.Node, _ string) (domain.PageInfo, error) {
	return domain.PageInfo{
		HTMLVersion: detectHTMLVersion(doc),
	}, nil
}

func detectHTMLVersion(doc *html.Node) string {
	for c := doc.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.DoctypeNode {
			return classifyDoctype(c)
		}
	}
	return "Unknown"
}

func classifyDoctype(n *html.Node) string {
	publicID := ""
	for _, a := range n.Attr {
		if a.Key == "public" {
			publicID = a.Val
			break
		}
	}

	if publicID == "" {
		return "HTML5"
	}

	upper := strings.ToUpper(publicID)
	switch {
	case strings.Contains(upper, "DTD HTML 4.01"):
		return classifyVariant("HTML 4.01", upper)
	case strings.Contains(upper, "DTD XHTML 1.0"):
		return classifyVariant("XHTML 1.0", upper)
	case strings.Contains(upper, "DTD XHTML 1.1"):
		return "XHTML 1.1"
	default:
		return "Unknown"
	}
}

func classifyVariant(base, upperPublicID string) string {
	switch {
	case strings.Contains(upperPublicID, "TRANSITIONAL"):
		return base + " Transitional"
	case strings.Contains(upperPublicID, "FRAMESET"):
		return base + " Frameset"
	default:
		return base + " Strict"
	}
}
