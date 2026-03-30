package reader_test

import (
	"path/filepath"
	"testing"

	"github.com/kerwin612/reef/internal/modules/observer/reader"
)

func TestTranscriptScanner(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "..", "testdata", "openclaw", "agents", "default", "sessions")
	scanner := reader.NewTranscriptScanner(0)

	results, err := scanner.Scan(dir)
	if err != nil {
		t.Fatalf("first scan: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least 1 result")
	}
	r, ok := results["sess-001"]
	if !ok {
		t.Fatal("missing sess-001")
	}
	if r.SessionID != "sess-001" {
		t.Errorf("sessionId: got %q", r.SessionID)
	}

	// Second scan: should use cache (fingerprints unchanged)
	results2, err := scanner.Scan(dir)
	if err != nil {
		t.Fatalf("second scan: %v", err)
	}
	if len(results2) != len(results) {
		t.Errorf("second scan: got %d results, want %d", len(results2), len(results))
	}
}
