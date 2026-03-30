package api

import "net/http"

func (rt *Router) handleUsageMetrics(w http.ResponseWriter, _ *http.Request) {
	sessions := rt.store.Sessions()
	metrics := buildUsageMetrics(sessions)
	writeJSON(w, http.StatusOK, metrics)
}

func (rt *Router) handleToolMetrics(w http.ResponseWriter, _ *http.Request) {
	stats, err := rt.store.ToolStats()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if stats == nil {
		stats = &ToolStatsResult{
			Tools:       []ToolStat{},
			TotalCalls:  0,
			TotalErrors: 0,
		}
	}

	writeJSON(w, http.StatusOK, stats)
}
