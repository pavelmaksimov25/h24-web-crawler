package parser

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// HTMLAnalyzer extracts structured information from raw HTML.
type HTMLAnalyzer struct{}

// NewHTMLAnalyzer creates a new analyzer.
func NewHTMLAnalyzer() *HTMLAnalyzer {
	return &HTMLAnalyzer{}
}

// Analyze parses the HTML body and returns a PageInfo with title and HTML version.
func (a *HTMLAnalyzer) Analyze(_ context.Context, htmlBody string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return domain.PageInfo{
		HTMLVersion: detectHTMLVersion(doc),
		Title:       extractTitle(doc),
	}, nil
}

// detectHTMLVersion inspects the DOCTYPE node to determine the HTML version.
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
