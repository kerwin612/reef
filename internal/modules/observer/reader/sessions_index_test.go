package reader_test

import (
	"path/filepath"
	"testing"

	"github.com/kerwin612/reef/internal/modules/observer/reader"
)

func TestReadSessionsIndex(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "testdata", "openclaw", "agents", "default", "sessions", "sessions.json")

	entries, err := reader.ReadSessionsIndex(path)
	if err != nil {
		t.Fatalf("ReadSessionsIndex: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	entry, ok := entries["feishu:dm:ou_abc123"]
	if !ok {
		t.Fatal("missing entry for feishu:dm:ou_abc123")
	}

	if entry.SessionID != "sess-001" {
		t.Errorf("sessionId: got %q, want %q", entry.SessionID, "sess-001")
	}
	if entry.TotalTokens != 3600 {
		t.Errorf("totalTokens: got %d, want %d", entry.TotalTokens, 3600)
	}
	if entry.Model != "claude-sonnet-4-20250514" {
		t.Errorf("model: got %q, want %q", entry.Model, "claude-sonnet-4-20250514")
	}
}
