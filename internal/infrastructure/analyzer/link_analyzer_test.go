package analyzer_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/application"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/analyzer"
)

var _ application.NodeAnalyzer = (*analyzer.LinkAnalyzer)(nil)

type stubLinkChecker struct {
	inaccessible int
	err          error
}

func (c *stubLinkChecker) CheckLinks(_ context.Context, _ []string) (int, error) {
	return c.inaccessible, c.err
}

func TestLinkAnalyzer_Analyze(t *testing.T) {
	tests := []struct {
		name             string
		html             string
		pageURL          string
		checker          *stubLinkChecker
		wantInternal     int
		wantExternal     int
		wantInaccessible int
		wantErr          error
	}{
		{
			name:         "single internal link",
			html:         `<html><body><a href="https://example.com/about">About</a></body></html>`,
			pageURL:      "https://example.com",
			checker:      &stubLinkChecker{},
			wantInternal: 1,
		},
		{
			name:         "single external link",
			html:         `<html><body><a href="https://other.com">Other</a></body></html>`,
			pageURL:      "https://example.com",
			checker:      &stubLinkChecker{},
			wantExternal: 1,
		},
		{
			name:         "mixed internal and external",
			html:         `<html><body><a href="/page">Page</a><a href="https://other.com">Other</a></body></html>`,
			pageURL:      "https://example.com",
			checker:      &stubLinkChecker{},
			wantInternal: 1,
			wantExternal: 1,
		},
		{
			name:         "relative URL resolved as internal",
			html:         `<html><body><a href="/about">About</a></body></html>`,
			pageURL:      "https://example.com",
			checker:      &stubLinkChecker{},
			wantInternal: 1,
		},
		{
			name:    "fragment-only link filtered",
			html:    `<html><body><a href="#section">Section</a></body></html>`,
			pageURL: "https://example.com",
			checker: &stubLinkChecker{},
		},
		{
			name:    "mailto link filtered",
			html:    `<html><body><a href="mailto:user@example.com">Email</a></body></html>`,
			pageURL: "https://example.com",
			checker: &stubLinkChecker{},
		},
		{
			name:         "case-insensitive host comparison",
			html:         `<html><body><a href="https://EXAMPLE.COM/page">Page</a></body></html>`,
			pageURL:      "https://example.com",
			checker:      &stubLinkChecker{},
			wantInternal: 1,
		},
		{
			name:         "subdomain is external",
			html:         `<html><body><a href="https://blog.example.com">Blog</a></body></html>`,
			pageURL:      "https://example.com",
			checker:      &stubLinkChecker{},
			wantExternal: 1,
		},
		{
			name: "duplicates counted but deduplicated for checking",
			html: `<html><body>
				<a href="/about">About 1</a>
				<a href="/about">About 2</a>
				<a href="https://other.com">Other</a>
			</body></html>`,
			pageURL:      "https://example.com",
			checker:      &stubLinkChecker{},
			wantInternal: 2,
			wantExternal: 1,
		},
		{
			name:             "inaccessible links counted",
			html:             `<html><body><a href="https://example.com/broken">Broken</a></body></html>`,
			pageURL:          "https://example.com",
			checker:          &stubLinkChecker{inaccessible: 1},
			wantInternal:     1,
			wantInaccessible: 1,
		},
		{
			name:    "link checker error propagated",
			html:    `<html><body><a href="https://example.com/page">Page</a></body></html>`,
			pageURL: "https://example.com",
			checker: &stubLinkChecker{err: domain.ErrLinkCheckFailed},
			wantErr: domain.ErrLinkCheckFailed,
		},
		{
			name:    "invalid page URL returns error",
			html:    `<html><body><a href="/about">About</a></body></html>`,
			pageURL: "://invalid",
			checker: &stubLinkChecker{},
			wantErr: domain.ErrParseFailed,
		},
		{
			name:    "no links at all",
			html:    `<html><body><p>No links here</p></body></html>`,
			pageURL: "https://example.com",
			checker: &stubLinkChecker{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analyzer := analyzer.NewLinkAnalyzer(tt.checker)
			info, err := analyzer.Analyze(context.Background(), tt.html, tt.pageURL)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Analyze() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Analyze() unexpected error: %v", err)
			}
			if info.InternalLinks != tt.wantInternal {
				t.Errorf("InternalLinks = %d, want %d", info.InternalLinks, tt.wantInternal)
			}
			if info.ExternalLinks != tt.wantExternal {
				t.Errorf("ExternalLinks = %d, want %d", info.ExternalLinks, tt.wantExternal)
			}
			if info.InaccessibleLinks != tt.wantInaccessible {
				t.Errorf("InaccessibleLinks = %d, want %d", info.InaccessibleLinks, tt.wantInaccessible)
			}
		})
	}
}

func TestLinkAnalyzer_AnalyzeNode(t *testing.T) {
	checker := &stubLinkChecker{inaccessible: 1}
	linkAnalyzer := analyzer.NewLinkAnalyzer(checker)

	htmlStr := `<html><body><a href="/about">About</a><a href="https://other.com">Other</a></body></html>`
	doc, _ := html.Parse(strings.NewReader(htmlStr))

	info, err := linkAnalyzer.AnalyzeNode(context.Background(), doc, "https://example.com")
	if err != nil {
		t.Fatalf("AnalyzeNode() unexpected error: %v", err)
	}
	if info.InternalLinks != 1 {
		t.Errorf("InternalLinks = %d, want 1", info.InternalLinks)
	}
	if info.ExternalLinks != 1 {
		t.Errorf("ExternalLinks = %d, want 1", info.ExternalLinks)
	}
	if info.InaccessibleLinks != 1 {
		t.Errorf("InaccessibleLinks = %d, want 1", info.InaccessibleLinks)
	}
}
