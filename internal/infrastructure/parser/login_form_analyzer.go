package parser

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
func (a *LoginFormAnalyzer) Analyze(_ context.Context, htmlBody string, _ string) (domain.PageInfo, error) {
	doc, err := html.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return domain.PageInfo{}, domain.ErrParseFailed
	}
	return domain.PageInfo{
		HasLoginForm: detectLoginForm(doc),
	}, nil
}
