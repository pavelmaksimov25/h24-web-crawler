package crawler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/crawler"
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

			f := crawler.NewHTTPFetcher(srv.Client())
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

func TestHTTPFetcher_Fetch_SetsUserAgent(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	f := crawler.NewHTTPFetcher(srv.Client())
	_, err := f.Fetch(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Fetch() unexpected error: %v", err)
	}
	if gotUA != "h24-web-crawler/1.0" {
		t.Errorf("User-Agent = %q, want %q", gotUA, "h24-web-crawler/1.0")
	}
}

func TestHTTPFetcher_Fetch_ConnectionRefused(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close() // close immediately to simulate connection refused

	f := crawler.NewHTTPFetcher(srv.Client())
	_, err := f.Fetch(context.Background(), srv.URL)

	if !errors.Is(err, domain.ErrFetchFailed) {
		t.Fatalf("Fetch() error = %v, want %v", err, domain.ErrFetchFailed)
	}
}

func TestHTTPFetcher_Fetch_CanceledContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	f := crawler.NewHTTPFetcher(srv.Client())
	_, err := f.Fetch(ctx, srv.URL)

	if !errors.Is(err, domain.ErrFetchFailed) {
		t.Fatalf("Fetch() error = %v, want %v", err, domain.ErrFetchFailed)
	}
}
