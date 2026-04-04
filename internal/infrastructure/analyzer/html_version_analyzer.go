package analyzer

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// HTMLVersionAnalyzer detects the HTML version from a document's DOCTYPE.
type HTMLVersionAnalyzer struct{}

// NewHTMLVersionAnalyzer creates a new HTMLVersionAnalyzer.
func NewHTMLVersionAnalyzer() *HTMLVersionAnalyzer {
	return &HTMLVersionAnalyzer{}
}

// Analyze parses the HTML and returns a partial PageInfo with HTMLVersion populated.
func (a *HTMLVersionAnalyzer) Analyze(ctx context.Context, htmlBody string, pageURL string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return a.AnalyzeNode(ctx, domain.NewParsedDocument(doc), pageURL)
}

// AnalyzeNode extracts the HTML version from a pre-parsed document.
func (a *HTMLVersionAnalyzer) AnalyzeNode(_ context.Context, doc domain.ParsedDocument, _ string) (domain.PageInfo, error) {
	node := doc.Root().(*html.Node)
	return domain.PageInfo{
		HTMLVersion: detectHTMLVersion(node),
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
