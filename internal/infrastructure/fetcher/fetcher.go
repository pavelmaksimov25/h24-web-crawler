package fetcher

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/httpheaders"
)

const defaultMaxBodySize = 10 * 1024 * 1024 // 10 MiB

// HTTPFetcher fetches pages using a standard HTTP client.
type HTTPFetcher struct {
	client      *http.Client
	maxBodySize int64
}

// Option configures an HTTPFetcher.
type Option func(*HTTPFetcher)

// WithMaxBodySize sets the maximum response body size in bytes.
func WithMaxBodySize(size int64) Option {
	return func(f *HTTPFetcher) { f.maxBodySize = size }
}

// NewHTTPFetcher creates a fetcher with the given HTTP client.
func NewHTTPFetcher(client *http.Client, opts ...Option) *HTTPFetcher {
	f := &HTTPFetcher{client: client, maxBodySize: defaultMaxBodySize}
	for _, opt := range opts {
		opt(f)
	}
	return f
}

// Fetch performs an HTTP GET and returns the response body as a string.
func (f *HTTPFetcher) Fetch(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %v", domain.ErrFetchFailed, err)
	}
	httpheaders.SetBrowserHeaders(req)

	resp, err := f.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", domain.ErrFetchFailed, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusForbidden {
			return "", fmt.Errorf("%w: status %d", domain.ErrAccessDenied, resp.StatusCode)
		}
		return "", fmt.Errorf("%w: status %d", domain.ErrFetchFailed, resp.StatusCode)
	}

	limited := io.LimitReader(resp.Body, f.maxBodySize+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("%w: reading body: %v", domain.ErrFetchFailed, err)
	}
	if int64(len(body)) > f.maxBodySize {
		return "", fmt.Errorf("%w: response body exceeds size limit", domain.ErrFetchFailed)
	}
	return string(body), nil
}
