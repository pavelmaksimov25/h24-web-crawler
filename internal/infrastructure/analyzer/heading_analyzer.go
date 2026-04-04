package analyzer

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// HeadingAnalyzer counts headings by level (h1-h6) in an HTML document.
type HeadingAnalyzer struct{}

// NewHeadingAnalyzer creates a new HeadingAnalyzer.
func NewHeadingAnalyzer() *HeadingAnalyzer {
	return &HeadingAnalyzer{}
}

// Analyze parses the HTML and returns a partial PageInfo with heading counts populated.
func (a *HeadingAnalyzer) Analyze(ctx context.Context, htmlBody string, pageURL string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return a.AnalyzeNode(ctx, domain.NewParsedDocument(doc), pageURL)
}

// AnalyzeNode counts headings by level from a pre-parsed document.
func (a *HeadingAnalyzer) AnalyzeNode(_ context.Context, doc domain.ParsedDocument, _ string) (domain.PageInfo, error) {
	node := doc.Root().(*html.Node)
	return countHeadings(node), nil
}

func countHeadings(node *html.Node) domain.PageInfo {
	var info domain.PageInfo
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "h1":
				info.HeadingH1++
			case "h2":
				info.HeadingH2++
			case "h3":
				info.HeadingH3++
			case "h4":
				info.HeadingH4++
			case "h5":
				info.HeadingH5++
			case "h6":
				info.HeadingH6++
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(node)
	return info
}
