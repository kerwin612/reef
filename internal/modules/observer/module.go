package observer

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/kerwin612/reef/internal/modules/observer/api"
	"github.com/kerwin612/reef/internal/modules/observer/enhancement"
	"github.com/kerwin612/reef/internal/modules/observer/fusion"
	"github.com/kerwin612/reef/internal/modules/observer/gateway"
	"github.com/kerwin612/reef/internal/modules/observer/pricing"
	"github.com/kerwin612/reef/internal/modules/observer/reader"
	"github.com/kerwin612/reef/probe"
)

// Observer implements the core.Module interface for session observation.
type Observer struct {
	cfg            Config
	scanner        *reader.TranscriptScanner
	router         *api.Router
	gw             *gateway.Client
	pricingDB      *pricing.Database
	runtimeCfg     *RuntimeConfig
	runtimeCfgPath string
	enhStore       *enhancement.Store
	enhReceiver    *enhancement.Receiver
	enhInstaller   *enhancement.Installer

	mu        sync.RWMutex
	sessions  map[string]fusion.Session // keyed by sessionKey
	toolStats *api.ToolStatsResult

	stopCh chan struct{}
	done   chan struct{}
}

// New creates a new Observer module with the given config.
func New(cfg Config) *Observer {
	if cfg.OpenClaw.StateDir == "" {
		home, _ := os.UserHomeDir()
		cfg.OpenClaw.StateDir = filepath.Join(home, ".openclaw")
	}
	if cfg.Scan.IntervalSeconds <= 0 {
		cfg.Scan.IntervalSeconds = 30
	}

	gwClient := gateway.NewClient(
		cfg.OpenClaw.Gateway.URL,
		cfg.OpenClaw.Gateway.Token,
		cfg.OpenClaw.Gateway.Password,
	)

	runtimeCfgPath := filepath.Join(cfg.OpenClaw.StateDir, "reef-runtime.json")
	runtimeCfg, _ := loadRuntimeConfig(runtimeCfgPath)
	// Apply runtime config to gateway client if set.
	if runtimeCfg.GatewayURL != "" {
		gwClient.UpdateConfig(runtimeCfg.GatewayURL, runtimeCfg.GatewayToken, runtimeCfg.GatewayPassword)
	}
	if runtimeCfg.StateDir != "" {
		cfg.OpenClaw.StateDir = runtimeCfg.StateDir
	}
	// Apply persisted access control on startup.
	if cfg.SetServerToken != nil && runtimeCfg.AccessMode == "token" && runtimeCfg.AccessToken != "" {
		cfg.SetServerToken(runtimeCfg.AccessToken)
	}

	enhStore := enhancement.NewStore(10000)
	enhInstaller := enhancement.NewInstaller(cfg.OpenClaw.StateDir, probe.DistFS)

	pricingPath := cfg.Pricing.ConfigPath
	if pricingPath == "" {
		pricingPath = "configs/model-pricing.json"
	}
	pricingDB := pricing.NewDatabase(pricingPath)

	o := &Observer{
		cfg:            cfg,
		scanner:        reader.NewTranscriptScanner(cfg.Scan.HeadTailThreshold),
		gw:             gwClient,
		pricingDB:      pricingDB,
		runtimeCfg:     runtimeCfg,
		runtimeCfgPath: runtimeCfgPath,
		enhStore:       enhStore,
		enhReceiver:    enhancement.NewReceiver(enhStore),
		enhInstaller:   enhInstaller,
		sessions:       make(map[string]fusion.Session),
		stopCh:         make(chan struct{}),
		done:           make(chan struct{}),
	}

	o.router = api.NewRouter(api.Store{
		Sessions:      o.listSessions,
		Detail:        o.getSessionDetail,
		Archives:      o.getSessionArchives,
		ToolStats:     o.getToolStats,
		GatewayHealth: o.getGatewayHealth,
		RecentLogs:    o.getRecentLogs,
		PricingDB:     o.getPricingDB,
		GetConfig:     o.getConfig,
		UpdateConfig:  o.updateConfig,
		KillSession:   o.killSession,
		EnhancementEvents: func(t string, l int) []enhancement.Event {
			return o.enhStore.ListEvents(t, l)
		},
		EnhancementStatus: func() map[string]any {
			result := map[string]any{
				"installed":    o.enhInstaller.IsInstalled(),
				"active":       o.enhStore.IsActive(),
				"eventCount":   o.enhStore.Count(),
				"lastReceived": o.enhStore.LastReceivedAt(),
			}
			// If installed, query OC CLI for real load status.
			if o.enhInstaller.IsInstalled() {
				isLoaded, ocStatus, ocErr := o.enhInstaller.CheckOCStatus()
				result["ocStatus"] = ocStatus
				result["isLoaded"] = isLoaded
				if ocErr != "" {
					result["ocError"] = ocErr
				}
			} else {
				if err := o.enhInstaller.CheckOCStateDir(); err != nil {
					result["ocWarning"] = err.Error()
				}
			}
			return result
		},
		EnhancementInstall:   func() error { return o.enhInstaller.Install() },
		EnhancementUninstall: func() error { return o.enhInstaller.Uninstall() },
	})

	return o
}

func (o *Observer) Name() string { return "observer" }

func (o *Observer) RegisterRoutes(mux *http.ServeMux) {
	o.router.Register(mux)
}

func (o *Observer) Start() error {
	enhPort := o.cfg.Enhancement.ListenPort
	if enhPort <= 0 {
		enhPort = 9521
	}
	if err := o.enhReceiver.Start(enhPort); err != nil {
		slog.Warn("enhancement receiver failed to start", "err", err)
	}

	o.refresh()

	go o.pollLoop()
	return nil
}

func (o *Observer) Stop() error {
	close(o.stopCh)
	<-o.done
	o.enhReceiver.Stop()
	o.gw.Close()
	return nil
}

func (o *Observer) pollLoop() {
	defer close(o.done)
	ticker := time.NewTicker(time.Duration(o.cfg.Scan.IntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-o.stopCh:
			return
		case <-ticker.C:
			o.refresh()
		}
	}
}

// refresh scans all agent sessions directories and rebuilds the in-memory cache.
func (o *Observer) refresh() {
	agentDirs, err := o.findAgentSessionDirs()
	if err != nil {
		slog.Warn("observer: failed to find agent dirs", "err", err)
		return
	}

	newSessions := make(map[string]fusion.Session)
	toolAgg := make(map[string]*toolAggEntry)

	for _, sessDir := range agentDirs {
		indexPath := filepath.Join(sessDir, "sessions.json")
		index, err := reader.ReadSessionsIndex(indexPath)
		if err != nil {
			slog.Debug("observer: skip sessions.json", "path", indexPath, "err", err)
			continue
		}

		transcripts, err := o.scanner.Scan(sessDir)
		if err != nil {
			slog.Warn("observer: transcript scan failed", "dir", sessDir, "err", err)
		}

		for key, entry := range index {
			var transcript *reader.TranscriptResult
			if transcripts != nil {
				transcript = transcripts[entry.SessionID]
			}
			opts := &fusion.BuildSessionOpts{PricingDB: o.pricingDB}
			transcriptPath := filepath.Join(sessDir, entry.SessionID+".jsonl")
			if fi, err := os.Stat(transcriptPath); err == nil {
				opts.FileMtimeMs = fi.ModTime().UnixMilli()
				opts.FileSize = fi.Size()
			}
			session := fusion.BuildSession(key, entry, transcript, opts)

			// Merge enhancement data if available.
			if o.enhStore != nil {
				enhEvents := o.enhStore.EventsForSession(key)
				if len(enhEvents) > 0 {
					anomalyCount := 0
					for _, ev := range enhEvents {
						// Extract sender/isGroup/channelId from message.received hooks.
						if ev.Type == "message.received" && ev.Payload != nil {
							if from, ok := ev.Payload["from"].(string); ok && from != "" {
								// Enhancement sender is more reliable — override.
								senderName, _ := ev.Payload["senderName"].(string)
								if senderName == "" {
									senderName = from
								}
								if len(session.Participants) > 0 {
									session.Participants[0] = fusion.Participant{ID: from, Name: senderName, Source: "enhancement"}
								} else {
									session.Participants = []fusion.Participant{{ID: from, Name: senderName, Source: "enhancement"}}
								}
							}
							if ch, ok := ev.Payload["channelId"].(string); ok {
								session.ChannelId = ch
							}
							if ig, ok := ev.Payload["isGroup"].(bool); ok {
								session.IsGroup = &ig
							}
						}
						// message.sent also carries isGroup.
						if ev.Type == "message.sent" && ev.Payload != nil {
							if ig, ok := ev.Payload["isGroup"].(bool); ok {
								session.IsGroup = &ig
							}
							if ch, ok := ev.Payload["channelId"].(string); ok && session.ChannelId == "" {
								session.ChannelId = ch
							}
						}
						// Count anomaly events.
						if ev.Type == "tool.loop" || ev.Type == "session.stuck" || ev.Type == "high_token" || ev.Type == "high_duration" {
							anomalyCount++
						}
					}
					session.EnhancementData = &fusion.EnhancementData{
						Available:    true,
						AnomalyCount: anomalyCount,
					}
				}
			}

			newSessions[key] = session

			// Aggregate tool calls from transcript messages.
			if transcript != nil {
				for _, msg := range transcript.Messages {
					for _, tc := range msg.ToolCalls {
						if tc.Name == "" {
							continue
						}
						entry, ok := toolAgg[tc.Name]
						if !ok {
							entry = &toolAggEntry{}
							toolAgg[tc.Name] = entry
						}
						entry.calls++
						if tc.IsError {
							entry.errors++
						}
					}
				}
			}
		}
	}

	// Build tool stats result.
	newToolStats := buildToolStats(toolAgg)

	o.mu.Lock()
	o.sessions = newSessions
	o.toolStats = newToolStats
	o.mu.Unlock()

	slog.Info("observer: refresh complete", "sessions", len(newSessions))
}

// toolAggEntry tracks per-tool call/error counts during refresh.
type toolAggEntry struct {
	calls  int
	errors int
}

// buildToolStats converts the aggregation map into a ToolStatsResult.
func buildToolStats(agg map[string]*toolAggEntry) *api.ToolStatsResult {
	result := &api.ToolStatsResult{
		Tools: make([]api.ToolStat, 0, len(agg)),
	}
	for name, entry := range agg {
		successRate := 1.0
		if entry.calls > 0 {
			successRate = float64(entry.calls-entry.errors) / float64(entry.calls)
		}
		result.Tools = append(result.Tools, api.ToolStat{
			Name:        name,
			Calls:       entry.calls,
			Errors:      entry.errors,
			SuccessRate: successRate,
		})
		result.TotalCalls += entry.calls
		result.TotalErrors += entry.errors
	}

	sort.Slice(result.Tools, func(i, j int) bool {
		return result.Tools[i].Calls > result.Tools[j].Calls
	})

	return result
}

// findAgentSessionDirs globs for agent sessions directories.
func (o *Observer) findAgentSessionDirs() ([]string, error) {
	pattern := filepath.Join(o.cfg.OpenClaw.StateDir, "agents", "*", "sessions")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("glob agent dirs: %w", err)
	}
	return matches, nil
}

// listSessions returns all sessions sorted by lastActiveAt descending.
func (o *Observer) listSessions() []fusion.Session {
	o.mu.RLock()
	defer o.mu.RUnlock()

	sessions := make([]fusion.Session, 0, len(o.sessions))
	for _, s := range o.sessions {
		sessions = append(sessions, s)
	}

	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].LastActiveAt > sessions[j].LastActiveAt
	})

	return sessions
}

// getSessionDetail returns full session detail including messages and archives.
// If resetTimestamp is non-empty, it loads the archive file instead of the current transcript.
func (o *Observer) getSessionDetail(key string, resetTimestamp string) (*fusion.SessionDetail, error) {
	o.mu.RLock()
	session, ok := o.sessions[key]
	o.mu.RUnlock()

	if !ok {
		return nil, nil
	}

	// Find the transcript file and do a full parse.
	agentDirs, err := o.findAgentSessionDirs()
	if err != nil {
		return nil, fmt.Errorf("find agent dirs: %w", err)
	}

	for _, sessDir := range agentDirs {
		// Determine which file to parse.
		var transcriptPath string
		if resetTimestamp != "" {
			transcriptPath = filepath.Join(sessDir, session.SessionID+".jsonl.reset."+resetTimestamp)
		} else {
			transcriptPath = filepath.Join(sessDir, session.SessionID+".jsonl")
		}
		if _, err := os.Stat(transcriptPath); err != nil {
			continue
		}

		transcript, err := reader.ParseTranscript(transcriptPath)
		if err != nil {
			return nil, fmt.Errorf("parse transcript: %w", err)
		}

		archives, err := reader.ScanArchives(sessDir, session.SessionID)
		if err != nil {
			slog.Warn("observer: scan archives failed", "sessionID", session.SessionID, "err", err)
		}

		// Collect flat tool call list.
		var allToolCalls []reader.ToolCall
		for _, msg := range transcript.Messages {
			allToolCalls = append(allToolCalls, msg.ToolCalls...)
		}

		detail := &fusion.SessionDetail{
			Session:             session,
			Messages:            transcript.Messages,
			ToolCalls:           allToolCalls,
			Events:              transcript.Events,
			SkillAttribution:    reader.AttributeToolCallsToSkills(allToolCalls),
			Archives:            archives,
			TranscriptParseMode: "full",
		}

		// Attach enhancement events for this session.
		if o.enhStore != nil {
			enhEvents := o.enhStore.EventsForSession(key)
			if len(enhEvents) > 0 {
				evList := make([]any, len(enhEvents))
				for i, ev := range enhEvents {
					evList[i] = ev
				}
				detail.EnhancementEvents = evList
			}
		}

		return detail, nil
	}

	// No transcript file found; return session without messages.
	detail := &fusion.SessionDetail{Session: session}
	return detail, nil
}

// getSessionArchives returns archive epochs for a session identified by key.
func (o *Observer) getSessionArchives(key string) ([]reader.ArchiveEpoch, error) {
	o.mu.RLock()
	session, ok := o.sessions[key]
	o.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("session not found: %s", key)
	}

	agentDirs, err := o.findAgentSessionDirs()
	if err != nil {
		return nil, fmt.Errorf("find agent dirs: %w", err)
	}

	for _, sessDir := range agentDirs {
		archives, err := reader.ScanArchives(sessDir, session.SessionID)
		if err != nil {
			continue
		}
		if len(archives) > 0 {
			return archives, nil
		}
	}

	return nil, nil
}

// getToolStats returns the cached tool call statistics.
func (o *Observer) getToolStats() (*api.ToolStatsResult, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.toolStats, nil
}

// getGatewayHealth checks the Gateway health via WebSocket.
func (o *Observer) getGatewayHealth() (*gateway.HealthResult, error) {
	return o.gw.CheckHealth()
}

// getRecentLogs fetches recent logs from the Gateway.
func (o *Observer) getRecentLogs(limit int) ([]gateway.LogEntry, error) {
	result, err := o.gw.TailLogs(limit)
	if err != nil {
		return nil, err
	}
	return result.Entries, nil
}

// getPricingDB returns the pricing database.
func (o *Observer) getPricingDB() *pricing.Database {
	return o.pricingDB
}

// getConfig returns the current observer config for the setup API.
func (o *Observer) getConfig() any {
	return map[string]any{
		"openclaw": map[string]any{
			"stateDir": o.cfg.OpenClaw.StateDir,
			"gateway": map[string]any{
				"url": o.runtimeCfg.GatewayURL,
			},
		},
		"accessMode": o.runtimeCfg.AccessMode,
		"scan": map[string]any{
			"intervalSeconds": o.cfg.Scan.IntervalSeconds,
		},
	}
}

// updateConfig applies configuration updates at runtime.
func (o *Observer) updateConfig(updates map[string]any) error {
	if gwURL, ok := updates["gatewayUrl"].(string); ok {
		token, _ := updates["gatewayToken"].(string)
		password, _ := updates["gatewayPassword"].(string)
		o.gw.UpdateConfig(gwURL, token, password)
		o.runtimeCfg.GatewayURL = gwURL
		o.runtimeCfg.GatewayToken = token
		o.runtimeCfg.GatewayPassword = password
	}
	if dir, ok := updates["stateDir"].(string); ok && dir != "" {
		o.cfg.OpenClaw.StateDir = dir
		o.runtimeCfg.StateDir = dir
		// Reinstantiate installer so it targets the new extensions directory.
		o.enhInstaller = enhancement.NewInstaller(dir, probe.DistFS)
	}
	if mode, ok := updates["accessMode"].(string); ok {
		o.runtimeCfg.AccessMode = mode
	}
	if token, ok := updates["accessToken"].(string); ok {
		o.runtimeCfg.AccessToken = token
	}
	// Apply access control to server.
	if o.cfg.SetServerToken != nil {
		switch o.runtimeCfg.AccessMode {
		case "token":
			o.cfg.SetServerToken(o.runtimeCfg.AccessToken)
		default: // "none" or "local-only"
			o.cfg.SetServerToken("")
		}
	}
	return saveRuntimeConfig(o.runtimeCfgPath, o.runtimeCfg)
}

// killSession terminates a session via the Gateway RPC.
func (o *Observer) killSession(key string) error {
	return o.gw.KillSession(key)
}
