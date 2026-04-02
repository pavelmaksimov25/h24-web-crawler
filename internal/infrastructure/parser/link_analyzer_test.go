package parser_test

import (
	"context"
	"errors"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/parser"
)

func TestHTMLAnalyzer_AnalyzeLinks(t *testing.T) {
	tests := []struct {
		name          string
		html          string
		pageURL       string
		wantInternal  int
		wantExternal  int
		wantLinkCount int // deduplicated Links slice length
		wantErr       error
	}{
		{
			name:          "single internal link",
			html:          `<html><body><a href="https://example.com/about">About</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  1,
			wantExternal:  0,
			wantLinkCount: 1,
		},
		{
			name:          "single external link",
			html:          `<html><body><a href="https://other.com">Other</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  1,
			wantLinkCount: 1,
		},
		{
			name:          "mixed internal and external",
			html:          `<html><body><a href="/page">Page</a><a href="https://other.com">Other</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  1,
			wantExternal:  1,
			wantLinkCount: 2,
		},
		{
			name:          "relative URL resolved as internal",
			html:          `<html><body><a href="/about">About</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  1,
			wantExternal:  0,
			wantLinkCount: 1,
		},
		{
			name:          "relative path without leading slash",
			html:          `<html><body><a href="subpage">Sub</a></body></html>`,
			pageURL:       "https://example.com/dir/",
			wantInternal:  1,
			wantExternal:  0,
			wantLinkCount: 1,
		},
		{
			name:          "protocol-relative URL classified by host",
			html:          `<html><body><a href="//cdn.other.com/file">CDN</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  1,
			wantLinkCount: 1,
		},
		{
			name:          "fragment-only link filtered",
			html:          `<html><body><a href="#section">Section</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  0,
			wantLinkCount: 0,
		},
		{
			name:          "empty href filtered",
			html:          `<html><body><a href="">Empty</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  0,
			wantLinkCount: 0,
		},
		{
			name:          "mailto link filtered",
			html:          `<html><body><a href="mailto:user@example.com">Email</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  0,
			wantLinkCount: 0,
		},
		{
			name:          "javascript link filtered",
			html:          `<html><body><a href="javascript:void(0)">Click</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  0,
			wantLinkCount: 0,
		},
		{
			name:          "tel link filtered",
			html:          `<html><body><a href="tel:+1234567890">Call</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  0,
			wantLinkCount: 0,
		},
		{
			name:          "ftp link filtered",
			html:          `<html><body><a href="ftp://files.example.com/f">FTP</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  0,
			wantLinkCount: 0,
		},
		{
			name:          "anchor without href attribute skipped",
			html:          `<html><body><a name="anchor">Text</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  0,
			wantLinkCount: 0,
		},
		{
			name:          "case-insensitive host comparison",
			html:          `<html><body><a href="https://EXAMPLE.COM/page">Page</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  1,
			wantExternal:  0,
			wantLinkCount: 1,
		},
		{
			name:          "subdomain is external",
			html:          `<html><body><a href="https://blog.example.com">Blog</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  1,
			wantLinkCount: 1,
		},
		{
			name: "duplicates counted but deduplicated in Links",
			html: `<html><body>
				<a href="/about">About 1</a>
				<a href="/about">About 2</a>
				<a href="https://other.com">Other</a>
			</body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  2,
			wantExternal:  1,
			wantLinkCount: 2, // /about and other.com
		},
		{
			name:          "malformed href skipped gracefully",
			html:          `<html><body><a href="://broken">Broken</a></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  0,
			wantLinkCount: 0,
		},
		{
			name:          "no links at all",
			html:          `<html><body><p>No links here</p></body></html>`,
			pageURL:       "https://example.com",
			wantInternal:  0,
			wantExternal:  0,
			wantLinkCount: 0,
		},
		{
			name:    "invalid page URL returns error",
			html:    `<html><body><a href="/about">About</a></body></html>`,
			pageURL: "://invalid",
			wantErr: domain.ErrParseFailed,
		},
	}

	a := parser.NewHTMLAnalyzer()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := a.AnalyzeLinks(context.Background(), tt.html, tt.pageURL)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("AnalyzeLinks() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("AnalyzeLinks() unexpected error: %v", err)
			}
			if result.InternalLinks != tt.wantInternal {
				t.Errorf("InternalLinks = %d, want %d", result.InternalLinks, tt.wantInternal)
			}
			if result.ExternalLinks != tt.wantExternal {
				t.Errorf("ExternalLinks = %d, want %d", result.ExternalLinks, tt.wantExternal)
			}
			if len(result.Links) != tt.wantLinkCount {
				t.Errorf("len(Links) = %d, want %d; Links = %v", len(result.Links), tt.wantLinkCount, result.Links)
			}
		})
	}
}
