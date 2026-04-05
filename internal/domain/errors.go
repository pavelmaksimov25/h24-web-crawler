package domain

import "errors"

var (
	ErrInvalidURL      = errors.New("invalid URL")
	ErrFetchFailed     = errors.New("failed to fetch page")
	ErrAccessDenied    = errors.New("access denied")
	ErrParseFailed     = errors.New("failed to parse page")
	ErrLinkCheckFailed = errors.New("link check failed")
	ErrCrawlTimeout    = errors.New("crawl timeout exceeded")
)
