package config_test

import (
	"testing"
	"time"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/infrastructure/config"
)

func TestLoadConfig_Defaults(t *testing.T) {
	cfg := config.LoadConfig()

	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want %q", cfg.Port, "8080")
	}
	if cfg.CrawlTimeout != 30*time.Second {
		t.Errorf("CrawlTimeout = %v, want %v", cfg.CrawlTimeout, 30*time.Second)
	}
	if cfg.FetchTimeout != 10*time.Second {
		t.Errorf("FetchTimeout = %v, want %v", cfg.FetchTimeout, 10*time.Second)
	}
	if cfg.LinkCheckTimeout != 5*time.Second {
		t.Errorf("LinkCheckTimeout = %v, want %v", cfg.LinkCheckTimeout, 5*time.Second)
	}
	if cfg.MaxResponseBody != 10*1024*1024 {
		t.Errorf("MaxResponseBody = %d, want %d", cfg.MaxResponseBody, 10*1024*1024)
	}
}

func TestLoadConfig_FromEnv(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("CRAWL_TIMEOUT", "60")
	t.Setenv("FETCH_TIMEOUT", "20")
	t.Setenv("LINK_CHECK_TIMEOUT", "10")
	t.Setenv("MAX_RESPONSE_BODY_MB", "5")

	cfg := config.LoadConfig()

	if cfg.Port != "9090" {
		t.Errorf("Port = %q, want %q", cfg.Port, "9090")
	}
	if cfg.CrawlTimeout != 60*time.Second {
		t.Errorf("CrawlTimeout = %v, want %v", cfg.CrawlTimeout, 60*time.Second)
	}
	if cfg.FetchTimeout != 20*time.Second {
		t.Errorf("FetchTimeout = %v, want %v", cfg.FetchTimeout, 20*time.Second)
	}
	if cfg.LinkCheckTimeout != 10*time.Second {
		t.Errorf("LinkCheckTimeout = %v, want %v", cfg.LinkCheckTimeout, 10*time.Second)
	}
	if cfg.MaxResponseBody != 5*1024*1024 {
		t.Errorf("MaxResponseBody = %d, want %d", cfg.MaxResponseBody, 5*1024*1024)
	}
}

func TestLoadConfig_InvalidEnvUsesDefaults(t *testing.T) {
	t.Setenv("CRAWL_TIMEOUT", "not-a-number")
	t.Setenv("FETCH_TIMEOUT", "-5")
	t.Setenv("LINK_CHECK_TIMEOUT", "0")
	t.Setenv("MAX_RESPONSE_BODY_MB", "abc")

	cfg := config.LoadConfig()

	if cfg.CrawlTimeout != 30*time.Second {
		t.Errorf("CrawlTimeout = %v, want default %v", cfg.CrawlTimeout, 30*time.Second)
	}
	if cfg.FetchTimeout != 10*time.Second {
		t.Errorf("FetchTimeout = %v, want default %v", cfg.FetchTimeout, 10*time.Second)
	}
	if cfg.LinkCheckTimeout != 5*time.Second {
		t.Errorf("LinkCheckTimeout = %v, want default %v", cfg.LinkCheckTimeout, 5*time.Second)
	}
	if cfg.MaxResponseBody != 10*1024*1024 {
		t.Errorf("MaxResponseBody = %d, want default %d", cfg.MaxResponseBody, 10*1024*1024)
	}
}

func TestLoadConfig_BackwardsCompatHTTPClientTimeout(t *testing.T) {
	t.Setenv("HTTP_CLIENT_TIMEOUT", "45")

	cfg := config.LoadConfig()

	if cfg.CrawlTimeout != 45*time.Second {
		t.Errorf("CrawlTimeout = %v, want %v (from HTTP_CLIENT_TIMEOUT)", cfg.CrawlTimeout, 45*time.Second)
	}
}
