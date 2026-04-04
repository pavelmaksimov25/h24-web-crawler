package http_test

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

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

func newTestHandler(fetcher *stubFetcher, analyzer *stubAnalyzer, opts ...func(*stubLinkAnalyzer, *stubLinkChecker)) (*infrahttp.Handler, *http.ServeMux) {
	la := &stubLinkAnalyzer{}
	lc := &stubLinkChecker{}
	for _, opt := range opts {
		opt(la, lc)
	}
	tmpl := template.Must(template.ParseFS(templates.Files, "*.html"))
	svc := application.NewAnalyzerService(fetcher, analyzer, la, lc)
	h := infrahttp.NewHandler(svc, tmpl)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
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
			// Check the value appears in the table cell after the header
			want := "Has Login Form</th><td>" + tt.wantText + "</td>"
			if !strings.Contains(body, want) {
				t.Errorf("response does not contain %q", want)
			}
		})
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
	analyzer := &stubAnalyzer{info: domain.PageInfo{Title: "T", HTMLVersion: "HTML5"}}
	_, mux := newTestHandler(fetcher, analyzer, func(la *stubLinkAnalyzer, lc *stubLinkChecker) {
		lc.err = domain.ErrLinkCheckFailed
	})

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
