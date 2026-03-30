package reader_test

import (
	"path/filepath"
	"testing"

	"github.com/kerwin612/reef/internal/modules/observer/reader"
)

func TestScanArchives(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "..", "testdata", "openclaw", "agents", "default", "sessions")
	archives, err := reader.ScanArchives(dir, "sess-001")
	if err != nil {
		t.Fatalf("ScanArchives: %v", err)
	}
	if len(archives) != 1 {
		t.Fatalf("expected 1 archive, got %d", len(archives))
	}
	a := archives[0]
	if a.ResetTimestamp != "2026-03-28T10-00-00Z" {
		t.Errorf("resetTimestamp: got %q", a.ResetTimestamp)
	}
	if a.TotalTokens != 300 {
		t.Errorf("totalTokens: got %d, want 300", a.TotalTokens)
	}
}
