package http

import (
	"io/fs"
	"net/http"
)

// RegisterRoutes wires handler methods to the HTTP mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux, staticFiles fs.FS) {
	mux.HandleFunc("GET /", h.HandleIndex)
	mux.HandleFunc("POST /analyze", h.HandleAnalyze)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticFiles)))
}
