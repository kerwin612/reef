package reader_test

import (
	"testing"

	"github.com/kerwin612/reef/internal/modules/observer/reader"
)

func TestExtractSenderFromContent(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantID  string
	}{
		{
			name:    "conversation info block",
			content: "Conversation info (untrusted metadata):\n```json\n{\"sender\": \"user123\", \"name\": \"张三\"}\n```\n实际消息内容",
			wantID:  "user123",
		},
		{
			name:    "sender block",
			content: "Sender (untrusted metadata):\n```json\n{\"name\": \"李四\"}\n```\n问题内容",
			wantID:  "李四",
		},
		{
			name:    "no metadata",
			content: "普通消息，没有元数据",
			wantID:  "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := reader.ExtractSenderFromContent(tt.content)
			if got != tt.wantID {
				t.Errorf("got %q, want %q", got, tt.wantID)
			}
		})
	}
}
