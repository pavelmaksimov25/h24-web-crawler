package analyzer

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// LinkAnalyzer extracts, classifies, and checks accessibility of links in an HTML document.
type LinkAnalyzer struct {
	checker domain.LinkChecker
}

// NewLinkAnalyzer creates a new LinkAnalyzer with the given link checker.
func NewLinkAnalyzer(checker domain.LinkChecker) *LinkAnalyzer {
	return &LinkAnalyzer{checker: checker}
}

// Analyze parses the HTML, classifies links as internal or external,
// checks their accessibility, and returns a partial PageInfo with link counts.
func (a *LinkAnalyzer) Analyze(ctx context.Context, htmlBody string, pageURL string) (domain.PageInfo, error) {
	base, err := url.Parse(pageURL)
	if err != nil || base.Host == "" {
		return domain.PageInfo{}, fmt.Errorf("%w: invalid page URL", domain.ErrParseFailed)
	}

	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, fmt.Errorf("%w: %v", domain.ErrParseFailed, err)
	}

	return a.AnalyzeNode(ctx, domain.NewParsedDocument(doc), pageURL)
}

// AnalyzeNode classifies and checks links from a pre-parsed document.
func (a *LinkAnalyzer) AnalyzeNode(ctx context.Context, doc domain.ParsedDocument, pageURL string) (domain.PageInfo, error) {
	node := doc.Root().(*html.Node)
	base, err := url.Parse(pageURL)
	if err != nil || base.Host == "" {
		return domain.PageInfo{}, fmt.Errorf("%w: invalid page URL", domain.ErrParseFailed)
	}

	hrefs := extractHrefs(node)

	var info domain.PageInfo
	seen := make(map[string]struct{})
	var links []string

	for _, href := range hrefs {
		resolved, internal, ok := resolveAndClassify(href, base)
		if !ok {
			continue
		}

		if internal {
			info.InternalLinks++
		} else {
			info.ExternalLinks++
		}

		if _, dup := seen[resolved]; !dup {
			seen[resolved] = struct{}{}
			links = append(links, resolved)
		}
	}

	inaccessible, err := a.checker.CheckLinks(ctx, links)
	if err != nil {
		return domain.PageInfo{}, err
	}
	info.InaccessibleLinks = inaccessible

	return info, nil
}

func extractHrefs(n *html.Node) []string {
	var hrefs []string
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, attr := range n.Attr {
			if attr.Key == "href" {
				hrefs = append(hrefs, attr.Val)
				break
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		hrefs = append(hrefs, extractHrefs(c)...)
	}
	return hrefs
}

func resolveAndClassify(href string, base *url.URL) (resolved string, internal bool, valid bool) {
	href = strings.TrimSpace(href)
	if href == "" || strings.HasPrefix(href, "#") {
		return "", false, false
	}

	ref, err := url.Parse(href)
	if err != nil {
		return "", false, false
	}

	if ref.Scheme != "" && ref.Scheme != "http" && ref.Scheme != "https" {
		return "", false, false
	}

	abs := base.ResolveReference(ref)

	if abs.Scheme != "http" && abs.Scheme != "https" {
		return "", false, false
	}

	resolved = abs.String()
	internal = strings.EqualFold(abs.Host, base.Host)
	return resolved, internal, true
}
