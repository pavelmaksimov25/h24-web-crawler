package parser

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// AnalyzeLinks extracts all <a href> links from the HTML, resolves them against
// pageURL, and classifies them as internal (same host) or external (different host).
// Internal/external counts include duplicates; the Links slice is deduplicated.
func (a *HTMLAnalyzer) AnalyzeLinks(_ context.Context, htmlBody string, pageURL string) (domain.LinkAnalysis, error) {
	base, err := url.Parse(pageURL)
	if err != nil || base.Host == "" {
		return domain.LinkAnalysis{}, fmt.Errorf("%w: invalid page URL", domain.ErrParseFailed)
	}

	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.LinkAnalysis{}, fmt.Errorf("%w: %v", domain.ErrParseFailed, err)
	}

	hrefs := extractHrefs(doc)

	var result domain.LinkAnalysis
	seen := make(map[string]struct{})

	for _, href := range hrefs {
		resolved, internal, ok := resolveAndClassify(href, base)
		if !ok {
			continue
		}

		if internal {
			result.InternalLinks++
		} else {
			result.ExternalLinks++
		}

		if _, dup := seen[resolved]; !dup {
			seen[resolved] = struct{}{}
			result.Links = append(result.Links, resolved)
		}
	}

	return result, nil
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

	// Filter non-HTTP(S) absolute schemes before resolution.
	if ref.Scheme != "" && ref.Scheme != "http" && ref.Scheme != "https" {
		return "", false, false
	}

	abs := base.ResolveReference(ref)

	// After resolution, verify the scheme is HTTP(S).
	if abs.Scheme != "http" && abs.Scheme != "https" {
		return "", false, false
	}

	resolved = abs.String()
	internal = strings.EqualFold(abs.Host, base.Host)
	return resolved, internal, true
}
