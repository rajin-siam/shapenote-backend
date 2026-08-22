package router

import (
	"net/http"

	"shapenote-backend/internal/handler"
)

// New builds the full URL routing table and returns it as an http.Handler,
// ready to be passed to http.ListenAndServe in main.go
func New(h *handler.PageHandler) http.Handler {
	mux := http.NewServeMux()

	// Go 1.22+ lets you write "METHOD /path" directly — no third-party
	// router needed for a handful of routes like this.
	mux.HandleFunc("GET /pages", h.ListPages)
	mux.HandleFunc("POST /pages", h.CreatePage)
	mux.HandleFunc("GET /pages/{id}", h.GetPage)
	mux.HandleFunc("PUT /pages/{id}", h.SaveBlocks)
	mux.HandleFunc("DELETE /pages/{id}", h.DeletePage)

	return corsMiddleware(mux)
}

// corsMiddleware allows the frontend (running on a different port,
// localhost:5173) to actually call this backend during development.
// Without this, the browser blocks the request for security reasons.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
