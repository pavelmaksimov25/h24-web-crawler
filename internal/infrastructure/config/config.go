package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration values.
type Config struct {
	Port             string
	CrawlTimeout     time.Duration
	FetchTimeout     time.Duration
	LinkCheckTimeout time.Duration
	MaxResponseBody  int64
}

// LoadConfig reads configuration from environment variables with sensible defaults.
// CRAWL_TIMEOUT (or legacy HTTP_CLIENT_TIMEOUT) controls the overall crawl deadline.
// FETCH_TIMEOUT and LINK_CHECK_TIMEOUT control individual HTTP client timeouts.
// MAX_RESPONSE_BODY_MB sets the maximum response body size in megabytes.
func LoadConfig() Config {
	cfg := Config{
		Port:             "8080",
		CrawlTimeout:     30 * time.Second,
		FetchTimeout:     10 * time.Second,
		LinkCheckTimeout: 5 * time.Second,
		MaxResponseBody:  10 * 1024 * 1024, // 10 MiB
	}

	if val := os.Getenv("PORT"); val != "" {
		cfg.Port = val
	}

	// CRAWL_TIMEOUT takes precedence; fall back to legacy HTTP_CLIENT_TIMEOUT.
	if dur := envSeconds("CRAWL_TIMEOUT"); dur > 0 {
		cfg.CrawlTimeout = dur
	} else if dur := envSeconds("HTTP_CLIENT_TIMEOUT"); dur > 0 {
		cfg.CrawlTimeout = dur
	}

	if dur := envSeconds("FETCH_TIMEOUT"); dur > 0 {
		cfg.FetchTimeout = dur
	}

	if dur := envSeconds("LINK_CHECK_TIMEOUT"); dur > 0 {
		cfg.LinkCheckTimeout = dur
	}

	if val := os.Getenv("MAX_RESPONSE_BODY_MB"); val != "" {
		if mb, err := strconv.Atoi(val); err == nil && mb > 0 {
			cfg.MaxResponseBody = int64(mb) * 1024 * 1024
		}
	}

	return cfg
}

// envSeconds parses an environment variable as a positive integer of seconds.
// Returns 0 if the variable is unset, empty, non-numeric, or non-positive.
func envSeconds(key string) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return 0
	}
	sec, err := strconv.Atoi(val)
	if err != nil || sec <= 0 {
		return 0
	}
	return time.Duration(sec) * time.Second
}
