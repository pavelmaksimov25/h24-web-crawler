package http

import (
	"errors"
	"html/template"
	"log"
	"net/http"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// Handler holds HTTP handlers for the web crawler application.
type Handler struct {
	crawler   domain.Crawler
	templates *template.Template
}

// NewHandler creates a handler with the given crawler and templates.
func NewHandler(crawler domain.Crawler, tmpl *template.Template) *Handler {
	return &Handler{crawler: crawler, templates: tmpl}
}

// HandleIndex renders the main page with the URL submission form.
func (h *Handler) HandleIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.ExecuteTemplate(w, "index.html", nil); err != nil {
		log.Printf("template error: %v", err)
	}
}

// HandleAnalyze processes the form submission, runs analysis, returns results partial.
func (h *Handler) HandleAnalyze(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	rawURL := r.FormValue("url")
	result, err := h.crawler.Crawl(r.Context(), rawURL)
	if err != nil {
		statusCode := http.StatusInternalServerError
		errMsg := "An unexpected error occurred."

		switch {
		case errors.Is(err, domain.ErrInvalidURL):
			statusCode = http.StatusUnprocessableEntity
			errMsg = "Please enter a valid HTTP or HTTPS URL."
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
			log.Printf("template error: %v", err)
		}
		return
	}
	if err := h.templates.ExecuteTemplate(w, "result.html", result); err != nil {
		log.Printf("template error: %v", err)
	}
}
