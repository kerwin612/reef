package api

import "net/http"

func (rt *Router) handleListEvents(w http.ResponseWriter, r *http.Request) {
	if rt.store.EnhancementEvents == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"events":              []any{},
			"total":               0,
			"enhancementRequired": true,
		})
		return
	}

	limit := queryInt(r, "limit", 100)
	eventType := r.URL.Query().Get("type")
	events := rt.store.EnhancementEvents(eventType, limit)

	writeJSON(w, http.StatusOK, map[string]any{
		"events": events,
		"total":  len(events),
	})
}
