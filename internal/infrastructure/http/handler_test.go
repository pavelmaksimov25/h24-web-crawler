package http_test

import (
	"bytes"
	"context"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/application"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	infrahttp "github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/http"
	"github.com/pavelmaksimov25/h24-web-crawler/templates"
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

func newTestHandler(fetcher *stubFetcher, analyzer *stubAnalyzer) (*infrahttp.Handler, *http.ServeMux) {
	tmpl := template.Must(template.ParseFS(templates.Files, "*.html"))
	svc := application.NewWebPageCrawler(fetcher, analyzer, 30*time.Second)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	h := infrahttp.NewHandler(svc, tmpl, logger)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux, templates.StaticFiles)
	return h, mux
}

func TestHandleIndex(t *testing.T) {
	_, mux := newTestHandler(&stubFetcher{}, &stubAnalyzer{})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET / status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "Web Page Analyzer") {
		t.Error("GET / response does not contain page title")
	}
	if !strings.Contains(rec.Body.String(), "hx-post") {
		t.Error("GET / response does not contain HTMX form")
	}
}

func TestHandleAnalyze_Success(t *testing.T) {
	fetcher := &stubFetcher{body: "<html></html>"}
	analyzer := &stubAnalyzer{info: domain.PageInfo{Title: "Example", HTMLVersion: "HTML5"}}
	_, mux := newTestHandler(fetcher, analyzer)

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("POST /analyze status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Example") {
		t.Error("response does not contain page title")
	}
	if !strings.Contains(body, "HTML5") {
		t.Error("response does not contain HTML version")
	}
}

func TestHandleAnalyze_LoginFormDisplay(t *testing.T) {
	tests := []struct {
		name         string
		hasLoginForm bool
		wantText     string
	}{
		{"login form detected", true, "Yes"},
		{"no login form", false, "No"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fetcher := &stubFetcher{body: "<html></html>"}
			analyzer := &stubAnalyzer{info: domain.PageInfo{Title: "Test", HTMLVersion: "HTML5", HasLoginForm: tt.hasLoginForm}}
			_, mux := newTestHandler(fetcher, analyzer)

			form := url.Values{"url": {"https://example.com"}}
			req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "Has Login Form") {
				t.Error("response does not contain 'Has Login Form' label")
			}
			want := "Has Login Form</th><td>" + tt.wantText + "</td>"
			if !strings.Contains(body, want) {
				t.Errorf("response does not contain %q", want)
			}
		})
	}
}

func TestHandleAnalyze_HeadingsDisplay(t *testing.T) {
	fetcher := &stubFetcher{body: "<html></html>"}
	stubInfo := domain.PageInfo{
		Title:       "Test",
		HTMLVersion: "HTML5",
		HeadingH1:   2,
		HeadingH3:   5,
	}
	_, mux := newTestHandler(fetcher, &stubAnalyzer{info: stubInfo})

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "H1 Headings</th><td>2</td>") {
		t.Error("response does not contain correct H1 heading count")
	}
	if !strings.Contains(body, "H3 Headings</th><td>5</td>") {
		t.Error("response does not contain correct H3 heading count")
	}
	if !strings.Contains(body, "H2 Headings</th><td>0</td>") {
		t.Error("response does not show zero for H2 headings")
	}
}

func TestHandleAnalyze_InvalidURL(t *testing.T) {
	_, mux := newTestHandler(&stubFetcher{}, &stubAnalyzer{})

	form := url.Values{"url": {"not-a-url"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("POST /analyze status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if !strings.Contains(rec.Body.String(), "valid") {
		t.Error("response does not contain validation error message")
	}
}

func TestHandleAnalyze_FetchFails(t *testing.T) {
	fetcher := &stubFetcher{err: domain.ErrFetchFailed}
	_, mux := newTestHandler(fetcher, &stubAnalyzer{})

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("POST /analyze status = %d, want %d", rec.Code, http.StatusBadGateway)
	}
}

func TestHandleAnalyze_AccessDenied(t *testing.T) {
	fetcher := &stubFetcher{err: domain.ErrAccessDenied}
	_, mux := newTestHandler(fetcher, &stubAnalyzer{})

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("POST /analyze status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	if !strings.Contains(rec.Body.String(), "blocking automated requests") {
		t.Error("response does not contain access denied message")
	}
}

func TestHandleAnalyze_ParseFails(t *testing.T) {
	fetcher := &stubFetcher{body: "<html></html>"}
	analyzer := &stubAnalyzer{err: domain.ErrParseFailed}
	_, mux := newTestHandler(fetcher, analyzer)

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("POST /analyze status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
}

func TestHandleAnalyze_LinkCheckFails(t *testing.T) {
	fetcher := &stubFetcher{body: "<html></html>"}
	analyzer := &stubAnalyzer{err: domain.ErrLinkCheckFailed}
	_, mux := newTestHandler(fetcher, analyzer)

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Errorf("POST /analyze status = %d, want %d", rec.Code, http.StatusBadGateway)
	}
	if !strings.Contains(rec.Body.String(), "link accessibility") {
		t.Error("response does not contain link check error message")
	}
}

func TestHandleIndex_ContainsCSS(t *testing.T) {
	_, mux := newTestHandler(&stubFetcher{}, &stubAnalyzer{})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "<style>") {
		t.Error("GET / response does not contain embedded CSS")
	}
}

func TestHandleIndex_ContainsLoadingIndicator(t *testing.T) {
	_, mux := newTestHandler(&stubFetcher{}, &stubAnalyzer{})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "hx-indicator") {
		t.Error("GET / response does not contain hx-indicator attribute")
	}
	if !strings.Contains(body, "htmx-indicator") {
		t.Error("GET / response does not contain spinner element with htmx-indicator class")
	}
}

func TestHandleIndex_ContainsErrorSwapHandler(t *testing.T) {
	_, mux := newTestHandler(&stubFetcher{}, &stubAnalyzer{})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "htmx:beforeSwap") {
		t.Error("GET / response does not contain htmx:beforeSwap event handler")
	}
	if !strings.Contains(body, "shouldSwap") {
		t.Error("GET / response does not contain shouldSwap assignment for error handling")
	}
}

func TestHandleAnalyze_CrawlTimeout(t *testing.T) {
	fetcher := &stubFetcher{body: "<html></html>"}
	analyzer := &stubAnalyzer{err: domain.ErrCrawlTimeout}
	_, mux := newTestHandler(fetcher, analyzer)

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Errorf("POST /analyze status = %d, want %d", rec.Code, http.StatusGatewayTimeout)
	}
	if !strings.Contains(rec.Body.String(), "timed out") {
		t.Error("response does not contain timeout error message")
	}
}

func TestHandleIndex_HTMXSelfHosted(t *testing.T) {
	_, mux := newTestHandler(&stubFetcher{}, &stubAnalyzer{})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, `src="/static/htmx.min.js"`) {
		t.Error("HTMX script tag should reference self-hosted /static/htmx.min.js")
	}
	if strings.Contains(body, "unpkg.com") {
		t.Error("HTMX should not be loaded from external CDN")
	}
}

func TestStaticHTMXServed(t *testing.T) {
	_, mux := newTestHandler(&stubFetcher{}, &stubAnalyzer{})

	req := httptest.NewRequest(http.MethodGet, "/static/htmx.min.js", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /static/htmx.min.js status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "htmx") {
		t.Error("response body does not contain htmx code")
	}
}

func TestHandleIndex_SetsHTMLContentType(t *testing.T) {
	_, mux := newTestHandler(&stubFetcher{}, &stubAnalyzer{})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	got := rec.Header().Get("Content-Type")
	want := "text/html; charset=utf-8"
	if got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
}

func TestHandleAnalyze_SetsHTMLContentType(t *testing.T) {
	fetcher := &stubFetcher{body: "<html></html>"}
	analyzer := &stubAnalyzer{info: domain.PageInfo{Title: "Test", HTMLVersion: "HTML5"}}
	_, mux := newTestHandler(fetcher, analyzer)

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	got := rec.Header().Get("Content-Type")
	want := "text/html; charset=utf-8"
	if got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
}

func TestHandleAnalyze_LogsErrorOnFailure(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	tmpl := template.Must(template.ParseFS(templates.Files, "*.html"))
	f := &stubFetcher{err: domain.ErrFetchFailed}
	svc := application.NewWebPageCrawler(f, &stubAnalyzer{}, 30*time.Second)
	handler := infrahttp.NewHandler(svc, tmpl, logger)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, templates.StaticFiles)

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	logOutput := buf.String()
	if !strings.Contains(logOutput, "crawl failed") {
		t.Error("expected error log entry for failed crawl")
	}
	if !strings.Contains(logOutput, "example.com") {
		t.Error("expected URL in log entry")
	}
}

func TestHandleAnalyze_LogsSuccessOnCrawl(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	tmpl := template.Must(template.ParseFS(templates.Files, "*.html"))
	f := &stubFetcher{body: "<html></html>"}
	a := &stubAnalyzer{info: domain.PageInfo{Title: "Test", HTMLVersion: "HTML5"}}
	svc := application.NewWebPageCrawler(f, a, 30*time.Second)
	handler := infrahttp.NewHandler(svc, tmpl, logger)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux, templates.StaticFiles)

	form := url.Values{"url": {"https://example.com"}}
	req := httptest.NewRequest(http.MethodPost, "/analyze", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	logOutput := buf.String()
	if !strings.Contains(logOutput, "crawl succeeded") {
		t.Error("expected success log entry for completed crawl")
	}
	if !strings.Contains(logOutput, "example.com") {
		t.Error("expected URL in log entry")
	}
}
