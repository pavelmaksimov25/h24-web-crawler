package application

import (
	"context"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// NodeAnalyzer extracts structured information from a pre-parsed HTML node tree.
// It lives in the application layer because it is an optimization detail
// for CompositeAnalyzer's parse-once strategy, not a domain concept.
type NodeAnalyzer interface {
	AnalyzeNode(ctx context.Context, doc *html.Node, pageURL string) (domain.PageInfo, error)
}
