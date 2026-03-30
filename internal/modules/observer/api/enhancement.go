package api

import "net/http"

func (rt *Router) handleEnhancementStatus(w http.ResponseWriter, _ *http.Request) {
	if rt.store.EnhancementStatus == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"installed": false,
			"active":    false,
			"message":   "Reef Probe not installed",
		})
		return
	}
	writeJSON(w, http.StatusOK, rt.store.EnhancementStatus())
}

func (rt *Router) handleEnhancementInstall(w http.ResponseWriter, _ *http.Request) {
	if rt.store.EnhancementInstall == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "enhancement install not available"})
		return
	}
	if err := rt.store.EnhancementInstall(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (rt *Router) handleEnhancementUninstall(w http.ResponseWriter, _ *http.Request) {
	if rt.store.EnhancementUninstall == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "enhancement uninstall not available"})
		return
	}
	if err := rt.store.EnhancementUninstall(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
