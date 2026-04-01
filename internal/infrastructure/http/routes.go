package http

import "net/http"

// RegisterRoutes wires handler methods to the HTTP mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.HandleIndex)
	mux.HandleFunc("POST /analyze", h.HandleAnalyze)
}
