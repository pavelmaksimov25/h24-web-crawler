package fetcher_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/fetcher"
)

func TestHTTPFetcher_Fetch(t *testing.T) {
	tests := []struct {
		name     string
		handler  http.HandlerFunc
		wantBody string
		wantErr  error
	}{
		{
			name: "200 OK with body",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte("<html><body>hello</body></html>"))
			},
			wantBody: "<html><body>hello</body></html>",
		},
		{
			name: "403 forbidden",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
			},
			wantErr: domain.ErrAccessDenied,
		},
		{
			name: "404 not found",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			wantErr: domain.ErrFetchFailed,
		},
		{
			name: "500 internal server error",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantErr: domain.ErrFetchFailed,
		},
		{
			name: "200 OK with empty body",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			},
			wantBody: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(tt.handler)
			defer srv.Close()

			f := fetcher.NewHTTPFetcher(srv.Client())
			body, err := f.Fetch(context.Background(), srv.URL)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Fetch() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Fetch() unexpected error: %v", err)
			}
			if body != tt.wantBody {
				t.Errorf("Fetch() body = %q, want %q", body, tt.wantBody)
			}
		})
	}
}

func TestHTTPFetcher_Fetch_SetsBrowserHeaders(t *testing.T) {
	var gotHeaders http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeaders = r.Header
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	f := fetcher.NewHTTPFetcher(srv.Client())
	_, err := f.Fetch(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Fetch() unexpected error: %v", err)
	}

	userAgent := gotHeaders.Get("User-Agent")
	if !strings.Contains(userAgent, "Chrome") {
		t.Errorf("User-Agent = %q, want Chrome-like browser string", userAgent)
	}
	if gotHeaders.Get("Sec-Fetch-Mode") == "" {
		t.Error("Sec-Fetch-Mode header not set, expected browser-like headers")
	}
}

func TestHTTPFetcher_Fetch_ConnectionRefused(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close() // close immediately to simulate connection refused

	f := fetcher.NewHTTPFetcher(srv.Client())
	_, err := f.Fetch(context.Background(), srv.URL)

	if !errors.Is(err, domain.ErrFetchFailed) {
		t.Fatalf("Fetch() error = %v, want %v", err, domain.ErrFetchFailed)
	}
}

func TestHTTPFetcher_Fetch_ExceedsMaxBodySize(t *testing.T) {
	bigBody := strings.Repeat("x", 1024+1) // 1 byte over the limit
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(bigBody))
	}))
	defer srv.Close()

	f := fetcher.NewHTTPFetcher(srv.Client(), fetcher.WithMaxBodySize(1024))
	_, err := f.Fetch(context.Background(), srv.URL)

	if !errors.Is(err, domain.ErrFetchFailed) {
		t.Fatalf("Fetch() error = %v, want %v", err, domain.ErrFetchFailed)
	}
	if !strings.Contains(err.Error(), "size limit") {
		t.Errorf("error message = %q, want mention of size limit", err.Error())
	}
}

func TestHTTPFetcher_Fetch_WithinMaxBodySize(t *testing.T) {
	body := strings.Repeat("x", 1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	f := fetcher.NewHTTPFetcher(srv.Client(), fetcher.WithMaxBodySize(1024))
	got, err := f.Fetch(context.Background(), srv.URL)

	if err != nil {
		t.Fatalf("Fetch() unexpected error: %v", err)
	}
	if got != body {
		t.Errorf("Fetch() body length = %d, want %d", len(got), len(body))
	}
}

func TestHTTPFetcher_Fetch_DefaultMaxBodySize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("small"))
	}))
	defer srv.Close()

	f := fetcher.NewHTTPFetcher(srv.Client()) // no option — uses default
	got, err := f.Fetch(context.Background(), srv.URL)

	if err != nil {
		t.Fatalf("Fetch() unexpected error: %v", err)
	}
	if got != "small" {
		t.Errorf("Fetch() body = %q, want %q", got, "small")
	}
}

func TestHTTPFetcher_Fetch_CanceledContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	f := fetcher.NewHTTPFetcher(srv.Client())
	_, err := f.Fetch(ctx, srv.URL)

	if !errors.Is(err, domain.ErrFetchFailed) {
		t.Fatalf("Fetch() error = %v, want %v", err, domain.ErrFetchFailed)
	}
}
