package parser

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

	hrefs := extractHrefs(doc)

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
