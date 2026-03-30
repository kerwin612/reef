package api

import "net/http"

func (rt *Router) handleRestartGateway(w http.ResponseWriter, _ *http.Request) {
	// Gateway restart is not directly supported via RPC.
	// Return a meaningful response.
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "not_supported",
		"message": "Gateway restart requires manual intervention or process manager",
	})
}
