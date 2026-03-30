package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
)

func (rt *Router) handleSetupStatus(w http.ResponseWriter, _ *http.Request) {
	resp := map[string]any{
		"isSetup": true,
	}

	if rt.store.GetConfig != nil {
		resp["config"] = rt.store.GetConfig()
	}

	if rt.store.GatewayHealth != nil {
		gw, err := rt.store.GatewayHealth()
		if err != nil {
			resp["gatewayConnected"] = false
			resp["gatewayError"] = err.Error()
		} else {
			resp["gatewayConnected"] = gw != nil && gw.Running
		}
	} else {
		resp["gatewayConnected"] = false
	}

	writeJSON(w, http.StatusOK, resp)
}

func (rt *Router) handleConfigure(w http.ResponseWriter, r *http.Request) {
	if rt.store.UpdateConfig == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "configuration updates not supported"})
		return
	}

	var updates map[string]any
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	if err := rt.store.UpdateConfig(updates); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (rt *Router) handleGenerateToken(w http.ResponseWriter, _ *http.Request) {
	token := fmt.Sprintf("oc_%s_%s", randomHex(8), randomHex(8))
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
	})
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (rt *Router) handleTestConnection(w http.ResponseWriter, _ *http.Request) {
	if rt.store.GatewayHealth == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"connected": false,
			"error":     "gateway not configured",
		})
		return
	}

	health, err := rt.store.GatewayHealth()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"connected": false,
			"error":     err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"connected": true,
		"health":    health,
	})
}
