package api

import "net/http"

// Router registers all observer API routes on an http.ServeMux.
type Router struct {
	store Store
}

// NewRouter creates a Router backed by the given Store.
func NewRouter(store Store) *Router {
	return &Router{store: store}
}

// Register adds all observer routes to the given mux.
// Paths are relative (no /api/observer prefix; the server strips that).
func (rt *Router) Register(mux *http.ServeMux) {
	// Sessions
	mux.HandleFunc("GET /sessions/config/models", rt.handleGetConfiguredModels)
	mux.HandleFunc("GET /sessions/{key}/archives", rt.handleGetArchives)
	mux.HandleFunc("GET /sessions/{key}/system-prompt", rt.handleGetSystemPrompt)
	mux.HandleFunc("POST /sessions/{key}/kill", rt.handleKillSession)
	mux.HandleFunc("GET /sessions/{key}", rt.handleGetSession)
	mux.HandleFunc("GET /sessions", rt.handleListSessions)

	// Metrics
	mux.HandleFunc("GET /metrics/usage", rt.handleUsageMetrics)
	mux.HandleFunc("GET /metrics/tools", rt.handleToolMetrics)

	// Dashboard
	mux.HandleFunc("GET /dashboard/overview", rt.handleDashboardOverview)

	// Logs
	mux.HandleFunc("GET /logs", rt.handleGetLogs)
	mux.HandleFunc("GET /logs/stream", rt.handleLogsSSE)

	// Health
	mux.HandleFunc("GET /health", rt.handleHealth)

	// Events + Enhancement
	mux.HandleFunc("GET /events", rt.handleListEvents)
	mux.HandleFunc("GET /enhancement/status", rt.handleEnhancementStatus)
	mux.HandleFunc("POST /enhancement/install", rt.handleEnhancementInstall)
	mux.HandleFunc("POST /enhancement/uninstall", rt.handleEnhancementUninstall)

	// Pricing
	mux.HandleFunc("GET /pricing/config", rt.handleGetPricingConfig)
	mux.HandleFunc("GET /pricing", rt.handleGetPricing)
	mux.HandleFunc("POST /pricing/model/{name}", rt.handleSetModelPrice)
	mux.HandleFunc("DELETE /pricing/model/{name}", rt.handleDeleteModelPrice)
	mux.HandleFunc("POST /pricing/reset", rt.handleResetPricing)

	// Actions
	mux.HandleFunc("POST /actions/restart", rt.handleRestartGateway)

	// Setup
	mux.HandleFunc("GET /setup/generate-token", rt.handleGenerateToken)
	mux.HandleFunc("GET /setup/status", rt.handleSetupStatus)
	mux.HandleFunc("POST /setup/configure", rt.handleConfigure)
	mux.HandleFunc("POST /setup/test-connection", rt.handleTestConnection)
}
