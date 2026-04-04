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
func (a *HTMLAnalyzer) Analyze(_ context.Context, htmlBody string, _ string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return domain.PageInfo{
		HTMLVersion:  detectHTMLVersion(doc),
		Title:        extractTitle(doc),
		HasLoginForm: detectLoginForm(doc),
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

// detectLoginForm returns true if the HTML document contains a login form.
func detectLoginForm(doc *html.Node) bool {
	var walk func(*html.Node) bool
	walk = func(n *html.Node) bool {
		if n.Type == html.ElementNode && n.Data == "form" {
			if hasPasswordInput(n) {
				return true
			}
			if hasLoginKeyword(n) && hasAnyInput(n) {
				return true
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if walk(c) {
				return true
			}
		}
		return false
	}
	if walk(doc) {
		return true
	}
	// Fallback: standalone password input outside any form.
	return hasPasswordInput(doc)
}

func hasPasswordInput(n *html.Node) bool {
	if n.Type == html.ElementNode && n.Data == "input" {
		for _, a := range n.Attr {
			if a.Key == "type" && strings.EqualFold(a.Val, "password") {
				return true
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if hasPasswordInput(c) {
			return true
		}
	}
	return false
}

func hasAnyInput(n *html.Node) bool {
	if n.Type == html.ElementNode && n.Data == "input" {
		return true
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if hasAnyInput(c) {
			return true
		}
	}
	return false
}

func hasLoginKeyword(n *html.Node) bool {
	var loginKeywords = []string{"login", "log-in", "log_in", "signin", "sign-in", "sign_in", "authenticate"}

	for _, a := range n.Attr {
		switch a.Key {
		case "action", "id", "class", "name":
			lower := strings.ToLower(a.Val)
			for _, kw := range loginKeywords {
				if strings.Contains(lower, kw) {
					return true
				}
			}
		}
	}
	return false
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
