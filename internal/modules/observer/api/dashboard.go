package api

import (
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/kerwin612/reef/internal/modules/observer/fusion"
	"github.com/kerwin612/reef/internal/modules/observer/gateway"
)

var startTime = time.Now()

func (rt *Router) handleDashboardOverview(w http.ResponseWriter, _ *http.Request) {
	// Reef process health
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	reefHealth := map[string]any{
		"running":   true,
		"pid":       os.Getpid(),
		"memoryMb":  float64(mem.Alloc) / (1024 * 1024),
		"uptimeSec": time.Since(startTime).Seconds(),
	}

	resp := map[string]any{
		"health": map[string]any{
			"reef": reefHealth,
		},
	}

	// Gateway health (optional)
	if rt.store.GatewayHealth != nil {
		gw, err := rt.store.GatewayHealth()
		if err != nil {
			resp["health"].(map[string]any)["gateway"] = map[string]any{
				"running": false,
				"error":   err.Error(),
			}
			resp["gatewayConnected"] = false
		} else {
			resp["health"].(map[string]any)["gateway"] = gw
			resp["gatewayConnected"] = gw != nil && gw.Running
		}
	} else {
		resp["gatewayConnected"] = false
	}

	// Sessions
	sessions := rt.store.Sessions()
	if sessions == nil {
		sessions = []fusion.Session{}
	}
	resp["sessions"] = sessions

	// Recent logs (optional)
	if rt.store.RecentLogs != nil {
		logs, err := rt.store.RecentLogs(10)
		if err != nil {
			resp["recentLogs"] = []gateway.LogEntry{}
		} else if logs == nil {
			resp["recentLogs"] = []gateway.LogEntry{}
		} else {
			resp["recentLogs"] = logs
		}
	} else {
		resp["recentLogs"] = []gateway.LogEntry{}
	}

	// Usage metrics
	resp["metrics"] = buildUsageMetrics(sessions)

	// Tool stats (optional)
	if rt.store.ToolStats != nil {
		stats, err := rt.store.ToolStats()
		if err == nil && stats != nil {
			resp["toolStats"] = stats
		} else {
			resp["toolStats"] = &ToolStatsResult{
				Tools:       []ToolStat{},
				TotalCalls:  0,
				TotalErrors: 0,
			}
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

// buildUsageMetrics aggregates token/cost metrics from a list of sessions.
// Shared by dashboard and metrics handlers.
func buildUsageMetrics(sessions []fusion.Session) UsageMetrics {
	metrics := UsageMetrics{}
	metrics.TotalSessions = len(sessions)

	modelAgg := make(map[string]*ModelUsage)

	for _, s := range sessions {
		metrics.TotalMessages += s.MessageCount
		metrics.TotalTokens.Input += s.TokenUsage.Input
		metrics.TotalTokens.Output += s.TokenUsage.Output
		metrics.TotalTokens.Total += s.TokenUsage.Total
		metrics.TotalCost.Input += s.Cost.Input
		metrics.TotalCost.Output += s.Cost.Output
		metrics.TotalCost.CacheRead += s.Cost.CacheRead
		metrics.TotalCost.CacheWrite += s.Cost.CacheWrite
		metrics.TotalCost.Total += s.Cost.Total

		model := s.Model
		if model == "" {
			model = "unknown"
		}
		ma, ok := modelAgg[model]
		if !ok {
			ma = &ModelUsage{Model: model}
			modelAgg[model] = ma
		}
		ma.Sessions++
		ma.Tokens += s.TokenUsage.Total
		ma.Cost += s.Cost.Total
	}

	for _, ma := range modelAgg {
		metrics.Models = append(metrics.Models, *ma)
	}
	if metrics.Models == nil {
		metrics.Models = []ModelUsage{}
	}

	return metrics
}
