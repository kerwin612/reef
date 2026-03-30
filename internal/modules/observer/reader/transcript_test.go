package reader_test

import (
	"path/filepath"
	"testing"

	"github.com/kerwin612/reef/internal/modules/observer/reader"
)

func TestParseTranscript(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "testdata", "openclaw", "agents", "default", "sessions", "sess-001.jsonl")

	result, err := reader.ParseTranscript(path)
	if err != nil {
		t.Fatalf("ParseTranscript: %v", err)
	}

	if result.SessionID != "sess-001" {
		t.Errorf("sessionId: got %q, want %q", result.SessionID, "sess-001")
	}

	// The .jsonl has 7 lines:
	// 1: session header (skipped, not a message)
	// 2: user "帮我查下本月考勤" → message
	// 3: assistant with tool_use → message
	// 4: tool_result pseudo-user → NOT a message (extracted as tool result)
	// 5: assistant text reply → message
	// 6: user "3月15号那天是什么假？" → message
	// 7: assistant text reply → message
	// Total real messages: 5
	if len(result.Messages) != 5 {
		t.Errorf("messages count: got %d, want 5", len(result.Messages))
		for i, m := range result.Messages {
			t.Logf("  msg[%d]: role=%s content=%.30s", i, m.Role, m.Content)
		}
	}

	// First message: user
	msg0 := result.Messages[0]
	if msg0.Role != "user" {
		t.Errorf("msg[0].role: got %q, want user", msg0.Role)
	}
	if msg0.Sender != "ou_abc123" {
		t.Errorf("msg[0].sender: got %q, want ou_abc123", msg0.Sender)
	}
	if msg0.SenderLabel != "张三" {
		t.Errorf("msg[0].senderLabel: got %q, want 张三", msg0.SenderLabel)
	}

	// Second message: assistant with tool_use
	msg1 := result.Messages[1]
	if msg1.Role != "assistant" {
		t.Errorf("msg[1].role: got %q, want assistant", msg1.Role)
	}
	if len(msg1.ToolCalls) != 1 {
		t.Fatalf("msg[1].toolCalls count: got %d, want 1", len(msg1.ToolCalls))
	}
	if msg1.ToolCalls[0].Name != "feishu_get_attendance" {
		t.Errorf("toolCall name: got %q", msg1.ToolCalls[0].Name)
	}
	// The tool result from line 4 should be attached here
	if msg1.ToolCalls[0].Result == "" {
		t.Error("toolCall result: expected non-empty (should be attached from tool_result line)")
	}

	// Token usage on assistant messages
	if msg1.Usage == nil {
		t.Fatal("msg[1].usage: nil")
	}
	if msg1.Usage.TotalTokens != 390 {
		t.Errorf("msg[1].usage.totalTokens: got %d, want 390", msg1.Usage.TotalTokens)
	}

	// Total cost
	if result.TotalCost.Total < 0.005 {
		t.Errorf("totalCost: got %f, want >= 0.005", result.TotalCost.Total)
	}
}
