package link_checker_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/link_checker"
)

func TestHTTPLinkChecker_CheckLinks(t *testing.T) {
	tests := []struct {
		name             string
		handler          http.HandlerFunc
		urlCount         int
		wantInaccessible int
	}{
		{
			name:             "all accessible",
			handler:          func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) },
			urlCount:         3,
			wantInaccessible: 0,
		},
		{
			name:             "all inaccessible 500",
			handler:          func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
			urlCount:         2,
			wantInaccessible: 2,
		},
		{
			name:             "404 is inaccessible",
			handler:          func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) },
			urlCount:         1,
			wantInaccessible: 1,
		},
		{
			name:             "empty URL list",
			handler:          func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) },
			urlCount:         0,
			wantInaccessible: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(tt.handler)
			defer srv.Close()

			var urls []string
			for i := range tt.urlCount {
				urls = append(urls, srv.URL+"/"+string(rune('a'+i)))
			}

			checker := link_checker.NewHTTPLinkChecker(srv.Client(), 5)
			got, err := checker.CheckLinks(context.Background(), urls)
			if err != nil {
				t.Fatalf("CheckLinks() unexpected error: %v", err)
			}
			if got != tt.wantInaccessible {
				t.Errorf("inaccessible = %d, want %d", got, tt.wantInaccessible)
			}
		})
	}
}

func TestHTTPLinkChecker_ConnectionRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	closedURL := srv.URL
	srv.Close()

	checker := link_checker.NewHTTPLinkChecker(&http.Client{}, 5)
	got, err := checker.CheckLinks(context.Background(), []string{closedURL})
	if err != nil {
		t.Fatalf("CheckLinks() unexpected error: %v", err)
	}
	if got != 1 {
		t.Errorf("inaccessible = %d, want 1", got)
	}
}

func TestHTTPLinkChecker_UsesHEAD(t *testing.T) {
	var gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	checker := link_checker.NewHTTPLinkChecker(srv.Client(), 5)
	_, _ = checker.CheckLinks(context.Background(), []string{srv.URL})

	if gotMethod != http.MethodHead {
		t.Errorf("method = %q, want %q", gotMethod, http.MethodHead)
	}
}

func TestHTTPLinkChecker_FallbackToGETOn405(t *testing.T) {
	var mu sync.Mutex
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		methods = append(methods, r.Method)
		mu.Unlock()
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	checker := link_checker.NewHTTPLinkChecker(srv.Client(), 5)
	got, err := checker.CheckLinks(context.Background(), []string{srv.URL})
	if err != nil {
		t.Fatalf("CheckLinks() unexpected error: %v", err)
	}
	if got != 0 {
		t.Errorf("inaccessible = %d, want 0 (GET fallback should succeed)", got)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(methods) != 2 || methods[0] != http.MethodHead || methods[1] != http.MethodGet {
		t.Errorf("methods = %v, want [HEAD GET]", methods)
	}
}

func TestHTTPLinkChecker_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checker := link_checker.NewHTTPLinkChecker(&http.Client{}, 5)
	_, err := checker.CheckLinks(ctx, []string{"https://example.com"})

	if !errors.Is(err, domain.ErrLinkCheckFailed) {
		t.Fatalf("CheckLinks() with canceled context: error = %v, want %v", err, domain.ErrLinkCheckFailed)
	}
}

func TestHTTPLinkChecker_SetsBrowserHeaders(t *testing.T) {
	var gotHeaders http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeaders = r.Header
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	checker := link_checker.NewHTTPLinkChecker(srv.Client(), 5)
	_, err := checker.CheckLinks(context.Background(), []string{srv.URL})
	if err != nil {
		t.Fatalf("CheckLinks() unexpected error: %v", err)
	}

	userAgent := gotHeaders.Get("User-Agent")
	if !strings.Contains(userAgent, "Chrome") {
		t.Errorf("User-Agent = %q, want Chrome-like browser string", userAgent)
	}
	if gotHeaders.Get("Sec-Fetch-Mode") == "" {
		t.Error("Sec-Fetch-Mode header not set, expected browser-like headers")
	}
}

func TestHTTPLinkChecker_BoundedConcurrency(t *testing.T) {
	const maxWorkers = 2
	var concurrent atomic.Int32
	var maxConcurrent atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		cur := concurrent.Add(1)
		for {
			old := maxConcurrent.Load()
			if cur <= old || maxConcurrent.CompareAndSwap(old, cur) {
				break
			}
		}
		concurrent.Add(-1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	var urls []string
	for i := range 10 {
		urls = append(urls, srv.URL+"/"+string(rune('a'+i)))
	}

	checker := link_checker.NewHTTPLinkChecker(srv.Client(), maxWorkers)
	_, err := checker.CheckLinks(context.Background(), urls)
	if err != nil {
		t.Fatalf("CheckLinks() unexpected error: %v", err)
	}

	if maxConcurrent.Load() > int32(maxWorkers) {
		t.Errorf("max concurrent = %d, exceeds maxWorkers = %d", maxConcurrent.Load(), maxWorkers)
	}
}
