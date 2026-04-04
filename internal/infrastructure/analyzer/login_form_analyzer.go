package analyzer

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// LoginFormAnalyzer detects login forms in an HTML document.
type LoginFormAnalyzer struct{}

// NewLoginFormAnalyzer creates a new LoginFormAnalyzer.
func NewLoginFormAnalyzer() *LoginFormAnalyzer {
	return &LoginFormAnalyzer{}
}

// Analyze parses the HTML and returns a partial PageInfo with HasLoginForm populated.
func (a *LoginFormAnalyzer) Analyze(ctx context.Context, htmlBody string, pageURL string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return a.AnalyzeNode(ctx, domain.NewParsedDocument(doc), pageURL)
}

// AnalyzeNode detects login forms in a pre-parsed document.
func (a *LoginFormAnalyzer) AnalyzeNode(_ context.Context, doc domain.ParsedDocument, _ string) (domain.PageInfo, error) {
	node := doc.Root().(*html.Node)
	return domain.PageInfo{
		HasLoginForm: detectLoginForm(node),
	}, nil
}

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
	loginKeywords := []string{"login", "log-in", "log_in", "signin", "sign-in", "sign_in", "authenticate"}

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
