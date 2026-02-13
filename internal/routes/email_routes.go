// Package routes provides email-related route registration.
package routes

import (
	"net/http"

	emailhandlers "MrRSS/internal/handlers/email"
	"MrRSS/internal/handlers/core"
)

// registerEmailRoutes registers all email-related routes
func registerEmailRoutes(mux *http.ServeMux, h *core.Handler) {
	// Email configuration
	mux.HandleFunc("/api/email/config", func(w http.ResponseWriter, r *http.Request) {
		emailhandlers.HandleEmailConfig(h, w, r)
	})

	// Test email
	mux.HandleFunc("/api/email/test", func(w http.ResponseWriter, r *http.Request) {
		emailhandlers.HandleTestEmail(h, w, r)
	})
}
