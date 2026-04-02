package http

import (
	"errors"
	"html/template"
	"net/http"

	"github.com/pavelmaksimov25/h24-web-crawler/internal/application"
	"github.com/pavelmaksimov25/h24-web-crawler/internal/domain"
)

// Handler holds HTTP handlers for the web crawler application.
type Handler struct {
	analyzer  *application.AnalyzerService
	templates *template.Template
}

// NewHandler creates a handler with the given analyzer service and templates.
func NewHandler(analyzer *application.AnalyzerService, tmpl *template.Template) *Handler {
	return &Handler{analyzer: analyzer, templates: tmpl}
}

// HandleIndex renders the main page with the URL submission form.
func (h *Handler) HandleIndex(w http.ResponseWriter, _ *http.Request) {
	_ = h.templates.ExecuteTemplate(w, "index.html", nil)
}

// HandleAnalyze processes the form submission, runs analysis, returns results partial.
func (h *Handler) HandleAnalyze(w http.ResponseWriter, r *http.Request) {
	rawURL := r.FormValue("url")
	result, err := h.analyzer.Analyze(r.Context(), rawURL)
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
		case errors.Is(err, domain.ErrLinkCheckFailed):
			statusCode = http.StatusBadGateway
			errMsg = "Could not check link accessibility. Please try again."
		}

		w.WriteHeader(statusCode)
		_ = h.templates.ExecuteTemplate(w, "error.html", map[string]string{"Error": errMsg})
		return
	}
	_ = h.templates.ExecuteTemplate(w, "result.html", result)
}
