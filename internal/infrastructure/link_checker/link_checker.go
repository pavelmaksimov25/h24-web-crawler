package link_checker

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/httpheaders"
)

// HTTPLinkChecker checks URL accessibility using concurrent HTTP HEAD requests.
type HTTPLinkChecker struct {
	client     *http.Client
	maxWorkers int
}

// NewHTTPLinkChecker creates a link checker with bounded concurrency.
func NewHTTPLinkChecker(client *http.Client, maxWorkers int) *HTTPLinkChecker {
	return &HTTPLinkChecker{client: client, maxWorkers: maxWorkers}
}

// CheckLinks tests each URL for accessibility and returns the count of inaccessible ones.
func (c *HTTPLinkChecker) CheckLinks(ctx context.Context, urls []string) (int, error) {
	if ctx.Err() != nil {
		return 0, fmt.Errorf("%w: %v", domain.ErrLinkCheckFailed, ctx.Err())
	}

	if len(urls) == 0 {
		return 0, nil
	}

	var inaccessible atomic.Int32
	var wg sync.WaitGroup
	sem := make(chan struct{}, c.maxWorkers)

	for _, u := range urls {
		wg.Add(1)
		go func(target string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if !c.isAccessible(ctx, target) {
				inaccessible.Add(1)
			}
		}(u)
	}

	wg.Wait()
	return int(inaccessible.Load()), nil
}

func (c *HTTPLinkChecker) isAccessible(ctx context.Context, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return false
	}
	httpheaders.SetBrowserHeaders(req)

	resp, err := c.client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()

	// Fallback to GET if HEAD is not allowed.
	if resp.StatusCode == http.StatusMethodNotAllowed {
		return c.isAccessibleGET(ctx, url)
	}

	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func (c *HTTPLinkChecker) isAccessibleGET(ctx context.Context, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	httpheaders.SetBrowserHeaders(req)

	resp, err := c.client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()

	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
