package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/kerwin612/reef/internal/modules/observer/gateway"
)

func (rt *Router) handleGetLogs(w http.ResponseWriter, r *http.Request) {
	if rt.store.RecentLogs == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"entries": []gateway.LogEntry{},
		})
		return
	}

	limit := queryInt(r, "limit", 100)
	if limit > 500 {
		limit = 500
	}
	if limit < 1 {
		limit = 1
	}

	entries, err := rt.store.RecentLogs(limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if entries == nil {
		entries = []gateway.LogEntry{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"entries": entries,
	})
}

func (rt *Router) handleLogsSSE(w http.ResponseWriter, r *http.Request) {
	if rt.store.RecentLogs == nil {
		http.Error(w, "log streaming not available", http.StatusServiceUnavailable)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	ctx := r.Context()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			entries, err := rt.store.RecentLogs(50)
			if err != nil {
				// Send keepalive comment on error
				_, _ = fmt.Fprintf(w, ": keepalive\n\n")
				flusher.Flush()
				continue
			}
			if len(entries) == 0 {
				_, _ = fmt.Fprintf(w, ": keepalive\n\n")
				flusher.Flush()
				continue
			}
			data, err := json.Marshal(entries)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}
