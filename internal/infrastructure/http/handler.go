package http

import (
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// Handler holds HTTP handlers for the web crawler application.
type Handler struct {
	crawler   domain.Crawler
	templates *template.Template
	logger    *slog.Logger
}

// NewHandler creates a handler with the given crawler, templates, and logger.
func NewHandler(crawler domain.Crawler, tmpl *template.Template, logger *slog.Logger) *Handler {
	return &Handler{crawler: crawler, templates: tmpl, logger: logger}
}

// HandleIndex renders the main page with the URL submission form.
func (h *Handler) HandleIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.ExecuteTemplate(w, "index.html", nil); err != nil {
		h.logger.Error("template execution failed", "template", "index.html", "error", err)
	}
}

// HandleAnalyze processes the form submission, runs analysis, returns results partial.
func (h *Handler) HandleAnalyze(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	rawURL := r.FormValue("url")
	start := time.Now()
	result, err := h.crawler.Crawl(r.Context(), rawURL)
	duration := time.Since(start)
	if err != nil {
		h.logger.Error("crawl failed", "url", rawURL, "error", err, "duration_ms", duration.Milliseconds())

		statusCode := http.StatusInternalServerError
		errMsg := "An unexpected error occurred."

		switch {
		case errors.Is(err, domain.ErrInvalidURL):
			statusCode = http.StatusUnprocessableEntity
			errMsg = "Please enter a valid HTTP or HTTPS URL."
		case errors.Is(err, domain.ErrAccessDenied):
			statusCode = http.StatusForbidden
			errMsg = "Access denied — the website appears to be blocking automated requests."
		case errors.Is(err, domain.ErrFetchFailed):
			statusCode = http.StatusBadGateway
			errMsg = "Could not reach the URL. Please check it and try again."
		case errors.Is(err, domain.ErrParseFailed):
			statusCode = http.StatusUnprocessableEntity
			errMsg = "Could not parse the page content."
		case errors.Is(err, domain.ErrCrawlTimeout):
			statusCode = http.StatusGatewayTimeout
			errMsg = "The page analysis timed out. The webpage may be too slow or unresponsive."
		case errors.Is(err, domain.ErrLinkCheckFailed):
			statusCode = http.StatusBadGateway
			errMsg = "Could not check link accessibility. Please try again."
		}

		w.WriteHeader(statusCode)
		if err := h.templates.ExecuteTemplate(w, "error.html", map[string]string{"Error": errMsg}); err != nil {
			h.logger.Error("template execution failed", "template", "error.html", "error", err)
		}
		return
	}
	h.logger.Info("crawl succeeded", "url", rawURL, "duration_ms", duration.Milliseconds())
	if err := h.templates.ExecuteTemplate(w, "result.html", result); err != nil {
		h.logger.Error("template execution failed", "template", "result.html", "error", err)
	}
}
