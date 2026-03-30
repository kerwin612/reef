package api

import (
	"encoding/json"
	"net/http"
)

func (rt *Router) handleHealth(w http.ResponseWriter, _ *http.Request) {
	resp := map[string]any{
		"module": "observer",
		"status": "ok",
	}

	if rt.store.GatewayHealth != nil {
		gw, err := rt.store.GatewayHealth()
		if err != nil {
			resp["gateway"] = map[string]any{
				"running": false,
				"error":   err.Error(),
			}
		} else {
			resp["gateway"] = gw
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
