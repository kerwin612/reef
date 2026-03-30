package api

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/kerwin612/reef/internal/modules/observer/enhancement"
	"github.com/kerwin612/reef/internal/modules/observer/fusion"
	"github.com/kerwin612/reef/internal/modules/observer/gateway"
	"github.com/kerwin612/reef/internal/modules/observer/pricing"
	"github.com/kerwin612/reef/internal/modules/observer/reader"
)

// Store decouples API handlers from the data access layer.
type Store struct {
	Sessions      func() []fusion.Session
	Detail        func(key string, resetTimestamp string) (*fusion.SessionDetail, error)
	Archives      func(key string) ([]reader.ArchiveEpoch, error)
	ToolStats     func() (*ToolStatsResult, error)
	GatewayHealth func() (*gateway.HealthResult, error)
	RecentLogs    func(limit int) ([]gateway.LogEntry, error)
	PricingDB            func() *pricing.Database
	GetConfig            func() any
	UpdateConfig         func(updates map[string]any) error
	KillSession          func(key string) error
	EnhancementEvents    func(eventType string, limit int) []enhancement.Event
	EnhancementStatus    func() map[string]any
	EnhancementInstall   func() error
	EnhancementUninstall func() error
}

// ToolStatsResult holds aggregated tool call statistics across all sessions.
type ToolStatsResult struct {
	Tools       []ToolStat `json:"tools"`
	TotalCalls  int        `json:"totalCalls"`
	TotalErrors int        `json:"totalErrors"`
}

// ToolStat holds statistics for a single tool.
type ToolStat struct {
	Name        string  `json:"name"`
	Calls       int     `json:"calls"`
	Errors      int     `json:"errors"`
	SuccessRate float64 `json:"successRate"`
}

// UsageMetrics holds aggregated token/cost metrics across all sessions.
type UsageMetrics struct {
	TotalSessions int          `json:"totalSessions"`
	TotalMessages int          `json:"totalMessages"`
	TotalTokens   UsageTokens  `json:"totalTokens"`
	TotalCost     reader.Cost  `json:"totalCost"`
	Models        []ModelUsage `json:"models"`
}

// UsageTokens holds aggregated token counts.
type UsageTokens struct {
	Input  int `json:"input"`
	Output int `json:"output"`
	Total  int `json:"total"`
}

// ModelUsage holds per-model usage aggregates.
type ModelUsage struct {
	Model    string  `json:"model"`
	Sessions int     `json:"sessions"`
	Tokens   int     `json:"tokens"`
	Cost     float64 `json:"cost"`
}

func (rt *Router) handleGetConfiguredModels(w http.ResponseWriter, _ *http.Request) {
	sessions := rt.store.Sessions()
	modelSet := make(map[string]bool)
	for _, s := range sessions {
		if s.Model != "" {
			modelSet[s.Model] = true
		}
	}
	models := make([]string, 0, len(modelSet))
	for m := range modelSet {
		models = append(models, m)
	}
	sort.Strings(models)
	writeJSON(w, http.StatusOK, map[string]any{
		"models": models,
		"source": "sessions",
	})
}

func (rt *Router) handleListSessions(w http.ResponseWriter, r *http.Request) {
	sessions := rt.store.Sessions()
	if sessions == nil {
		sessions = []fusion.Session{}
	}

	// Filter
	filter := r.URL.Query().Get("filter")
	if filter != "" && filter != "all" {
		var filtered []fusion.Session
		for _, s := range sessions {
			if strings.EqualFold(s.Status, filter) {
				filtered = append(filtered, s)
			}
		}
		sessions = filtered
	}

	// Sort
	sortField := r.URL.Query().Get("sort")
	if sortField == "" {
		sortField = "lastActiveAt"
	}
	order := r.URL.Query().Get("order")
	desc := true
	if strings.EqualFold(order, "asc") {
		desc = false
	}
	sortSessions(sessions, sortField, desc)

	total := len(sessions)

	// Paginate
	page := queryInt(r, "page", 1)
	pageSize := queryInt(r, "pageSize", 20)
	if pageSize > 200 {
		pageSize = 200
	}
	if pageSize < 1 {
		pageSize = 1
	}
	if page < 1 {
		page = 1
	}

	start := (page - 1) * pageSize
	end := start + pageSize
	if start > len(sessions) {
		start = len(sessions)
	}
	if end > len(sessions) {
		end = len(sessions)
	}
	paged := sessions[start:end]

	resp := map[string]any{
		"sessions": paged,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}
	if rt.store.EnhancementStatus != nil {
		status := rt.store.EnhancementStatus()
		if installed, ok := status["installed"].(bool); ok {
			resp["enhancementInstalled"] = installed
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (rt *Router) handleGetSession(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if key == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing session key"})
		return
	}

	resetTimestamp := r.URL.Query().Get("resetTimestamp")
	detail, err := rt.store.Detail(key, resetTimestamp)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if detail == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "session not found"})
		return
	}

	writeJSON(w, http.StatusOK, detail)
}

func (rt *Router) handleGetArchives(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if key == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing session key"})
		return
	}

	archives, err := rt.store.Archives(key)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if archives == nil {
		archives = []reader.ArchiveEpoch{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"sessionKey": key,
		"archives":   archives,
	})
}

func (rt *Router) handleKillSession(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if key == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing session key"})
		return
	}
	if rt.store.KillSession == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "kill not available"})
		return
	}
	if err := rt.store.KillSession(key); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// sortSessions sorts the slice in-place by the given field.
func sortSessions(sessions []fusion.Session, field string, desc bool) {
	sort.SliceStable(sessions, func(i, j int) bool {
		var less bool
		switch field {
		case "startedAt":
			less = sessions[i].StartedAt < sessions[j].StartedAt
		case "messageCount":
			less = sessions[i].MessageCount < sessions[j].MessageCount
		case "tokens", "totalTokens":
			less = sessions[i].TokenUsage.Total < sessions[j].TokenUsage.Total
		case "cost":
			less = sessions[i].Cost.Total < sessions[j].Cost.Total
		case "duration":
			less = sessions[i].Duration < sessions[j].Duration
		case "status":
			less = sessions[i].Status < sessions[j].Status
		case "model":
			less = sessions[i].Model < sessions[j].Model
		case "fileSize":
			less = sessions[i].FileSize < sessions[j].FileSize
		default: // lastActiveAt
			less = sessions[i].LastActiveAt < sessions[j].LastActiveAt
		}
		if desc {
			return !less
		}
		return less
	})
}

// queryInt reads an integer query parameter with a fallback default.
func queryInt(r *http.Request, key string, fallback int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
