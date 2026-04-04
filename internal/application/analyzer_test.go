package application_test

import (
	"context"
	"errors"
	"testing"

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

type stubLinkAnalyzer struct {
	analysis domain.LinkAnalysis
	err      error
}

func (la *stubLinkAnalyzer) AnalyzeLinks(_ context.Context, _ string, _ string) (domain.LinkAnalysis, error) {
	return la.analysis, la.err
}

type stubLinkChecker struct {
	inaccessible int
	err          error
}

func (lc *stubLinkChecker) CheckLinks(_ context.Context, _ []string) (int, error) {
	return lc.inaccessible, lc.err
}

func TestAnalyzerService_Analyze(t *testing.T) {
	tests := []struct {
		name         string
		url          string
		fetcher      *stubFetcher
		analyzer     *stubAnalyzer
		linkAnalyzer *stubLinkAnalyzer
		linkChecker  *stubLinkChecker
		wantInfo     domain.PageInfo
		wantErr      error
	}{
		{
			name:         "success",
			url:          "https://example.com",
			fetcher:      &stubFetcher{body: "<html></html>"},
			analyzer:     &stubAnalyzer{info: domain.PageInfo{Title: "Example", HTMLVersion: "HTML5"}},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantInfo:     domain.PageInfo{URL: "https://example.com", Title: "Example", HTMLVersion: "HTML5"},
		},
		{
			name:         "valid URL with path",
			url:          "https://example.com/page",
			fetcher:      &stubFetcher{body: "<html></html>"},
			analyzer:     &stubAnalyzer{info: domain.PageInfo{Title: "Page", HTMLVersion: "HTML5"}},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantInfo:     domain.PageInfo{URL: "https://example.com/page", Title: "Page", HTMLVersion: "HTML5"},
		},
		{
			name:         "valid URL with query string",
			url:          "https://example.com/search?q=go",
			fetcher:      &stubFetcher{body: "<html></html>"},
			analyzer:     &stubAnalyzer{info: domain.PageInfo{Title: "Search", HTMLVersion: "HTML5"}},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantInfo:     domain.PageInfo{URL: "https://example.com/search?q=go", Title: "Search", HTMLVersion: "HTML5"},
		},
		{
			name:         "valid http URL",
			url:          "http://example.com",
			fetcher:      &stubFetcher{body: "<html></html>"},
			analyzer:     &stubAnalyzer{info: domain.PageInfo{Title: "HTTP", HTMLVersion: "HTML5"}},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantInfo:     domain.PageInfo{URL: "http://example.com", Title: "HTTP", HTMLVersion: "HTML5"},
		},
		{
			name:         "success with link analysis",
			url:          "https://example.com",
			fetcher:      &stubFetcher{body: "<html></html>"},
			analyzer:     &stubAnalyzer{info: domain.PageInfo{Title: "Example", HTMLVersion: "HTML5"}},
			linkAnalyzer: &stubLinkAnalyzer{analysis: domain.LinkAnalysis{InternalLinks: 2, ExternalLinks: 1, Links: []string{"https://example.com/about", "https://example.com/contact", "https://other.com"}}},
			linkChecker:  &stubLinkChecker{inaccessible: 1},
			wantInfo:     domain.PageInfo{URL: "https://example.com", Title: "Example", HTMLVersion: "HTML5", InternalLinks: 2, ExternalLinks: 1, InaccessibleLinks: 1},
		},
		{
			name:         "success with login form detected",
			url:          "https://example.com/login",
			fetcher:      &stubFetcher{body: "<html></html>"},
			analyzer:     &stubAnalyzer{info: domain.PageInfo{Title: "Login", HTMLVersion: "HTML5", HasLoginForm: true}},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantInfo:     domain.PageInfo{URL: "https://example.com/login", Title: "Login", HTMLVersion: "HTML5", HasLoginForm: true},
		},
		{
			name:         "invalid URL",
			url:          "not-a-url",
			fetcher:      &stubFetcher{},
			analyzer:     &stubAnalyzer{},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantErr:      domain.ErrInvalidURL,
		},
		{
			name:         "empty URL",
			url:          "",
			fetcher:      &stubFetcher{},
			analyzer:     &stubAnalyzer{},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantErr:      domain.ErrInvalidURL,
		},
		{
			name:         "missing scheme",
			url:          "example.com",
			fetcher:      &stubFetcher{},
			analyzer:     &stubAnalyzer{},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantErr:      domain.ErrInvalidURL,
		},
		{
			name:         "ftp scheme",
			url:          "ftp://example.com",
			fetcher:      &stubFetcher{},
			analyzer:     &stubAnalyzer{},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantErr:      domain.ErrInvalidURL,
		},
		{
			name:         "relative URL",
			url:          "/page/about",
			fetcher:      &stubFetcher{},
			analyzer:     &stubAnalyzer{},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantErr:      domain.ErrInvalidURL,
		},
		{
			name:         "no host",
			url:          "http://",
			fetcher:      &stubFetcher{},
			analyzer:     &stubAnalyzer{},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantErr:      domain.ErrInvalidURL,
		},
		{
			name:         "fetch fails",
			url:          "https://example.com",
			fetcher:      &stubFetcher{err: domain.ErrFetchFailed},
			analyzer:     &stubAnalyzer{},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantErr:      domain.ErrFetchFailed,
		},
		{
			name:         "parse fails",
			url:          "https://example.com",
			fetcher:      &stubFetcher{body: "<html></html>"},
			analyzer:     &stubAnalyzer{err: domain.ErrParseFailed},
			linkAnalyzer: &stubLinkAnalyzer{},
			linkChecker:  &stubLinkChecker{},
			wantErr:      domain.ErrParseFailed,
		},
		{
			name:         "link analysis fails",
			url:          "https://example.com",
			fetcher:      &stubFetcher{body: "<html></html>"},
			analyzer:     &stubAnalyzer{info: domain.PageInfo{Title: "T", HTMLVersion: "HTML5"}},
			linkAnalyzer: &stubLinkAnalyzer{err: domain.ErrParseFailed},
			linkChecker:  &stubLinkChecker{},
			wantErr:      domain.ErrParseFailed,
		},
		{
			name:         "link check fails",
			url:          "https://example.com",
			fetcher:      &stubFetcher{body: "<html></html>"},
			analyzer:     &stubAnalyzer{info: domain.PageInfo{Title: "T", HTMLVersion: "HTML5"}},
			linkAnalyzer: &stubLinkAnalyzer{analysis: domain.LinkAnalysis{Links: []string{"https://example.com"}}},
			linkChecker:  &stubLinkChecker{err: domain.ErrLinkCheckFailed},
			wantErr:      domain.ErrLinkCheckFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := application.NewAnalyzerService(tt.fetcher, tt.analyzer, tt.linkAnalyzer, tt.linkChecker)
			got, err := svc.Analyze(context.Background(), tt.url)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Analyze(%q) error = %v, want %v", tt.url, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Analyze(%q) unexpected error: %v", tt.url, err)
			}
			if got != tt.wantInfo {
				t.Errorf("Analyze(%q) = %+v, want %+v", tt.url, got, tt.wantInfo)
			}
		})
	}
}

func TestAnalyzerService_Analyze_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Use a slow fetcher stub that respects context
	fetcher := &stubFetcher{body: "<html></html>"}
	analyzer := &stubAnalyzer{info: domain.PageInfo{Title: "T"}}
	svc := application.NewAnalyzerService(fetcher, analyzer, &stubLinkAnalyzer{}, &stubLinkChecker{})

	_, err := svc.Analyze(ctx, "https://example.com")

	if !errors.Is(err, domain.ErrFetchFailed) {
		t.Fatalf("Analyze() with canceled context: error = %v, want %v", err, domain.ErrFetchFailed)
	}
}
