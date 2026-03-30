package fusion

import "github.com/kerwin612/reef/internal/modules/observer/reader"

// Session is the unified session representation exposed by the API.
type Session struct {
	SessionKey   string        `json:"sessionKey"`
	SessionID    string        `json:"sessionId"`
	Status       string        `json:"status"`
	Model        string        `json:"model,omitempty"`
	Participants []Participant `json:"participants"`
	MessageCount int           `json:"messageCount"`
	TokenUsage   TokenUsage    `json:"tokenUsage"`
	Cost         reader.Cost   `json:"cost"`
	StartedAt          int64                 `json:"startedAt"`
	LastActiveAt       int64                 `json:"lastActiveAt"`
	TypeLabel          string                `json:"typeLabel,omitempty"`
	ChatKind           string                `json:"chatKind,omitempty"`
	ParticipantSummary string                `json:"participantSummary,omitempty"`
	Duration           int64                 `json:"duration"`
	FileSize           int64                 `json:"fileSize,omitempty"`
	EstimatedTokens    int                   `json:"estimatedTokens,omitempty"`
	ContextTokens      int                   `json:"contextTokens,omitempty"`
	ContextUtilization         float64 `json:"contextUtilization,omitempty"`
	ContextUtilizationReliable bool    `json:"contextUtilizationReliable"`
	TotalTokensFresh           bool    `json:"totalTokensFresh"`
	InvokedSkills      []reader.InvokedSkill `json:"invokedSkills,omitempty"`
	// Enhancement data (from Probe, if installed).
	ChannelId       string           `json:"channelId,omitempty"`
	IsGroup         *bool            `json:"isGroup,omitempty"`      // nil when unknown (no probe)
	EnhancementData *EnhancementData `json:"enhancementData,omitempty"`
}

// EnhancementData holds probe-derived metadata for a session.
type EnhancementData struct {
	Available    bool `json:"available"`
	AnomalyCount int  `json:"anomalyCount"`
}

// Participant represents a user participant extracted from transcript data.
type Participant struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Source string `json:"source"` // jsonl_field, content_parse, probe
}

// TokenUsage holds aggregated token counts and their provenance.
type TokenUsage struct {
	Input  int    `json:"input"`
	Output int    `json:"output"`
	Total  int    `json:"total"`
	Source string `json:"source"` // transcript, sessions_json
}

// SessionDetail extends Session with full message list.
type SessionDetail struct {
	Session
	Messages            []reader.Message          `json:"messages"`
	ToolCalls           []reader.ToolCall         `json:"toolCalls,omitempty"`
	Events              []reader.TranscriptEvent  `json:"events,omitempty"`
	SkillAttribution    []reader.SkillAttribution `json:"skillAttribution,omitempty"`
	EnhancementEvents   []any                     `json:"enhancementEvents,omitempty"`
	Archives            []reader.ArchiveEpoch     `json:"archives,omitempty"`
	TranscriptParseMode string                    `json:"transcriptParseMode,omitempty"`
}
