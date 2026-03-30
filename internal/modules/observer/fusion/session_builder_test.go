package fusion_test

import (
	"testing"

	"github.com/kerwin612/reef/internal/modules/observer/fusion"
	"github.com/kerwin612/reef/internal/modules/observer/reader"
)

func TestBuildSession(t *testing.T) {
	index := reader.SessionIndexEntry{
		SessionID:   "sess-001",
		TotalTokens: 3600,
		Model:       "claude-sonnet-4-20250514",
		UpdatedAt:   1743235250000,
	}

	transcript := &reader.TranscriptResult{
		SessionID: "sess-001",
		Messages: []reader.Message{
			{Role: "user", Sender: "ou_abc123", SenderLabel: "张三", Timestamp: 1743235321000},
			{Role: "assistant", Timestamp: 1743235322000, Usage: &reader.Usage{Input: 340, Output: 50, TotalTokens: 390}},
			{Role: "assistant", Timestamp: 1743235324000, Usage: &reader.Usage{Input: 540, Output: 186, TotalTokens: 726}},
		},
		TotalCost: reader.Cost{Total: 0.006},
	}

	session := fusion.BuildSession("feishu:dm:ou_abc123", index, transcript, nil)

	if session.SessionKey != "feishu:dm:ou_abc123" {
		t.Errorf("sessionKey: got %q", session.SessionKey)
	}
	if session.Model != "claude-sonnet-4-20250514" {
		t.Errorf("model: got %q", session.Model)
	}
	if session.MessageCount != 3 {
		t.Errorf("messageCount: got %d, want 3", session.MessageCount)
	}
	if len(session.Participants) == 0 {
		t.Fatal("expected at least 1 participant")
	}
	if session.Participants[0].Name != "张三" {
		t.Errorf("participant name: got %q, want 张三", session.Participants[0].Name)
	}
	// Token usage from transcript: 340+540=880 input, 50+186=236 output
	if session.TokenUsage.Total != 1116 {
		t.Errorf("tokenUsage.total: got %d, want 1116", session.TokenUsage.Total)
	}
	if session.TokenUsage.Source != "transcript" {
		t.Errorf("tokenUsage.source: got %q, want transcript", session.TokenUsage.Source)
	}
	if session.Cost.Total < 0.005 {
		t.Errorf("cost.total: got %f", session.Cost.Total)
	}
}

func TestBuildSession_FallbackToIndex(t *testing.T) {
	index := reader.SessionIndexEntry{
		SessionID:    "sess-002",
		TotalTokens:  1500,
		InputTokens:  1000,
		OutputTokens: 500,
		Model:        "gpt-4o",
		UpdatedAt:    1743235100000,
	}

	// No transcript available
	session := fusion.BuildSession("feishu:grp:chat_xyz", index, nil, nil)

	if session.TokenUsage.Total != 1500 {
		t.Errorf("tokenUsage.total: got %d, want 1500", session.TokenUsage.Total)
	}
	if session.TokenUsage.Source != "sessions_json" {
		t.Errorf("tokenUsage.source: got %q, want sessions_json", session.TokenUsage.Source)
	}
}
