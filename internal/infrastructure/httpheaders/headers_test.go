package httpheaders_test

import (
	"net/http"
	"testing"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/httpheaders"
)

func TestSetBrowserHeaders(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatalf("NewRequest() error: %v", err)
	}

	httpheaders.SetBrowserHeaders(req)

	tests := []struct {
		header string
		want   string
	}{
		{
			header: "User-Agent",
			want:   "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
		},
		{
			header: "Accept",
			want:   "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8",
		},
		{
			header: "Accept-Language",
			want:   "en-US,en;q=0.9",
		},
		{
			header: "Sec-Ch-Ua",
			want:   `"Chromium";v="131", "Not_A Brand";v="24"`,
		},
		{
			header: "Sec-Ch-Ua-Mobile",
			want:   "?0",
		},
		{
			header: "Sec-Ch-Ua-Platform",
			want:   `"macOS"`,
		},
		{
			header: "Sec-Fetch-Dest",
			want:   "document",
		},
		{
			header: "Sec-Fetch-Mode",
			want:   "navigate",
		},
		{
			header: "Sec-Fetch-Site",
			want:   "none",
		},
		{
			header: "Sec-Fetch-User",
			want:   "?1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.header, func(t *testing.T) {
			got := req.Header.Get(tt.header)
			if got != tt.want {
				t.Errorf("%s = %q, want %q", tt.header, got, tt.want)
			}
		})
	}
}

func TestSetBrowserHeaders_DoesNotSetAcceptEncoding(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatalf("NewRequest() error: %v", err)
	}

	httpheaders.SetBrowserHeaders(req)

	if got := req.Header.Get("Accept-Encoding"); got != "" {
		t.Errorf("Accept-Encoding should not be set (let Go handle it), got %q", got)
	}
}
