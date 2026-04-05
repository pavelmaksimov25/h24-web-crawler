package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/application"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

type stubFetcher struct {
	body string
	err  error
}

func (f *stubFetcher) Fetch(_ context.Context, _ string) (string, error) {
	return f.body, f.err
}

type stubAnalyzer struct {
	info domain.PageInfo
	err  error
}

func (a *stubAnalyzer) Analyze(_ context.Context, _ string, _ string) (domain.PageInfo, error) {
	return a.info, a.err
}

func TestWebPageCrawler_Crawl(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		fetcher  *stubFetcher
		analyzer *stubAnalyzer
		wantInfo domain.PageInfo
		wantErr  error
	}{
		{
			name:     "success",
			url:      "https://example.com",
			fetcher:  &stubFetcher{body: "<html></html>"},
			analyzer: &stubAnalyzer{info: domain.PageInfo{Title: "Example", HTMLVersion: "HTML5"}},
			wantInfo: domain.PageInfo{URL: "https://example.com", Title: "Example", HTMLVersion: "HTML5"},
		},
		{
			name:     "valid URL with path",
			url:      "https://example.com/page",
			fetcher:  &stubFetcher{body: "<html></html>"},
			analyzer: &stubAnalyzer{info: domain.PageInfo{Title: "Page", HTMLVersion: "HTML5"}},
			wantInfo: domain.PageInfo{URL: "https://example.com/page", Title: "Page", HTMLVersion: "HTML5"},
		},
		{
			name:     "valid URL with query string",
			url:      "https://example.com/search?q=go",
			fetcher:  &stubFetcher{body: "<html></html>"},
			analyzer: &stubAnalyzer{info: domain.PageInfo{Title: "Search", HTMLVersion: "HTML5"}},
			wantInfo: domain.PageInfo{URL: "https://example.com/search?q=go", Title: "Search", HTMLVersion: "HTML5"},
		},
		{
			name:     "valid http URL",
			url:      "http://example.com",
			fetcher:  &stubFetcher{body: "<html></html>"},
			analyzer: &stubAnalyzer{info: domain.PageInfo{Title: "HTTP", HTMLVersion: "HTML5"}},
			wantInfo: domain.PageInfo{URL: "http://example.com", Title: "HTTP", HTMLVersion: "HTML5"},
		},
		{
			name:    "success with link analysis",
			url:     "https://example.com",
			fetcher: &stubFetcher{body: "<html></html>"},
			analyzer: &stubAnalyzer{info: domain.PageInfo{
				Title: "Example", HTMLVersion: "HTML5",
				InternalLinks: 2, ExternalLinks: 1, InaccessibleLinks: 1,
			}},
			wantInfo: domain.PageInfo{
				URL: "https://example.com", Title: "Example", HTMLVersion: "HTML5",
				InternalLinks: 2, ExternalLinks: 1, InaccessibleLinks: 1,
			},
		},
		{
			name:     "success with login form detected",
			url:      "https://example.com/login",
			fetcher:  &stubFetcher{body: "<html></html>"},
			analyzer: &stubAnalyzer{info: domain.PageInfo{Title: "Login", HTMLVersion: "HTML5", HasLoginForm: true}},
			wantInfo: domain.PageInfo{URL: "https://example.com/login", Title: "Login", HTMLVersion: "HTML5", HasLoginForm: true},
		},
		{
			name:     "invalid URL",
			url:      "not-a-url",
			fetcher:  &stubFetcher{},
			analyzer: &stubAnalyzer{},
			wantErr:  domain.ErrInvalidURL,
		},
		{
			name:     "empty URL",
			url:      "",
			fetcher:  &stubFetcher{},
			analyzer: &stubAnalyzer{},
			wantErr:  domain.ErrInvalidURL,
		},
		{
			name:     "missing scheme",
			url:      "example.com",
			fetcher:  &stubFetcher{},
			analyzer: &stubAnalyzer{},
			wantErr:  domain.ErrInvalidURL,
		},
		{
			name:     "ftp scheme",
			url:      "ftp://example.com",
			fetcher:  &stubFetcher{},
			analyzer: &stubAnalyzer{},
			wantErr:  domain.ErrInvalidURL,
		},
		{
			name:     "relative URL",
			url:      "/page/about",
			fetcher:  &stubFetcher{},
			analyzer: &stubAnalyzer{},
			wantErr:  domain.ErrInvalidURL,
		},
		{
			name:     "no host",
			url:      "http://",
			fetcher:  &stubFetcher{},
			analyzer: &stubAnalyzer{},
			wantErr:  domain.ErrInvalidURL,
		},
		{
			name:     "fetch fails",
			url:      "https://example.com",
			fetcher:  &stubFetcher{err: domain.ErrFetchFailed},
			analyzer: &stubAnalyzer{},
			wantErr:  domain.ErrFetchFailed,
		},
		{
			name:     "parse fails",
			url:      "https://example.com",
			fetcher:  &stubFetcher{body: "<html></html>"},
			analyzer: &stubAnalyzer{err: domain.ErrParseFailed},
			wantErr:  domain.ErrParseFailed,
		},
		{
			name:     "link analysis fails",
			url:      "https://example.com",
			fetcher:  &stubFetcher{body: "<html></html>"},
			analyzer: &stubAnalyzer{err: domain.ErrParseFailed},
			wantErr:  domain.ErrParseFailed,
		},
		{
			name:     "link check fails",
			url:      "https://example.com",
			fetcher:  &stubFetcher{body: "<html></html>"},
			analyzer: &stubAnalyzer{err: domain.ErrLinkCheckFailed},
			wantErr:  domain.ErrLinkCheckFailed,
		},
		{
			name:     "access denied",
			url:      "https://example.com",
			fetcher:  &stubFetcher{err: domain.ErrAccessDenied},
			analyzer: &stubAnalyzer{},
			wantErr:  domain.ErrAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := application.NewWebPageCrawler(tt.fetcher, tt.analyzer, 30*time.Second)
			got, err := svc.Crawl(context.Background(), tt.url)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Crawl(%q) error = %v, want %v", tt.url, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Crawl(%q) unexpected error: %v", tt.url, err)
			}
			if got != tt.wantInfo {
				t.Errorf("Crawl(%q) = %+v, want %+v", tt.url, got, tt.wantInfo)
			}
		})
	}
}

type slowFetcher struct {
	delay time.Duration
	body  string
}

func (f *slowFetcher) Fetch(ctx context.Context, _ string) (string, error) {
	select {
	case <-time.After(f.delay):
		return f.body, nil
	case <-ctx.Done():
		return "", domain.ErrFetchFailed
	}
}

func TestWebPageCrawler_Crawl_Timeout(t *testing.T) {
	fetcher := &slowFetcher{delay: 500 * time.Millisecond, body: "<html></html>"}
	analyzer := &stubAnalyzer{info: domain.PageInfo{Title: "T"}}
	crawler := application.NewWebPageCrawler(fetcher, analyzer, 50*time.Millisecond)

	_, err := crawler.Crawl(context.Background(), "https://example.com")

	if !errors.Is(err, domain.ErrCrawlTimeout) {
		t.Fatalf("Crawl() with timeout: error = %v, want %v", err, domain.ErrCrawlTimeout)
	}
}

func TestWebPageCrawler_Crawl_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fetcher := &stubFetcher{body: "<html></html>"}
	analyzer := &stubAnalyzer{info: domain.PageInfo{Title: "T"}}
	svc := application.NewWebPageCrawler(fetcher, analyzer, 30*time.Second)

	_, err := svc.Crawl(ctx, "https://example.com")

	if !errors.Is(err, domain.ErrCrawlTimeout) {
		t.Fatalf("Crawl() with canceled context: error = %v, want %v", err, domain.ErrCrawlTimeout)
	}
}
