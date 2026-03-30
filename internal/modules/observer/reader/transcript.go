package reader

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TranscriptResult holds the parsed content of a .jsonl transcript file.
type TranscriptResult struct {
	SessionID string
	Messages  []Message
	TotalCost Cost
	HasFinal  bool           // true if an agent:final line was found (session completed)
	Events    []TranscriptEvent // model_change, thinking_level_change, custom events
}

// TranscriptEvent represents a non-message event in the transcript.
type TranscriptEvent struct {
	Type      string `json:"type"`                // model_change, thinking_level_change, custom
	Timestamp int64  `json:"timestamp"`
	// model_change fields
	Provider string `json:"provider,omitempty"`
	ModelID  string `json:"modelId,omitempty"`
	// thinking_level_change fields
	ThinkingLevel string `json:"thinkingLevel,omitempty"`
	// custom event fields
	CustomType string `json:"customType,omitempty"`
	Payload    string `json:"payload,omitempty"` // raw JSON string for custom events
}

// Message represents a single conversation message.
type Message struct {
	Role        string     `json:"role"`
	Content     string     `json:"content"`
	Sender      string     `json:"sender,omitempty"`
	SenderLabel string     `json:"senderLabel,omitempty"`
	Timestamp   int64      `json:"timestamp"`
	Usage       *Usage     `json:"usage,omitempty"`
	ToolCalls   []ToolCall `json:"toolCalls,omitempty"`
	MessageKind string     `json:"messageKind,omitempty"` // heartbeat, cron, boot, greeting, or ""
}

// ToolCall represents a tool invocation within an assistant message.
type ToolCall struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Input      json.RawMessage `json:"input,omitempty"`
	Result     string          `json:"result,omitempty"`
	IsError    bool            `json:"isError"`
	DurationMs int             `json:"durationMs,omitempty"`
}

// Usage holds token usage and cost for a single message.
type Usage struct {
	Input       int  `json:"input"`
	Output      int  `json:"output"`
	TotalTokens int  `json:"totalTokens"`
	Cost        Cost `json:"cost"`
}

// Cost holds monetary cost breakdown.
type Cost struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead"`
	CacheWrite float64 `json:"cacheWrite"`
	Total      float64 `json:"total"`
}

// rawLine is the top-level JSON structure for each line in the .jsonl file.
type rawLine struct {
	Type          string          `json:"type"`
	ID            string          `json:"id"`
	User          string          `json:"user"`          // top-level user field (sender fallback)
	TokenUsage    *Usage          `json:"tokenUsage"`     // legacy top-level token usage
	// Event fields (model_change, thinking_level_change, custom)
	Provider      string          `json:"provider"`
	ModelID       string          `json:"modelId"`
	ThinkingLevel string          `json:"thinkingLevel"`
	CustomType    string          `json:"customType"`
	Message       *rawMessage     `json:"message"`
}

// rawMessage is the message object within a line.
type rawMessage struct {
	Role        string          `json:"role"`
	Content     json.RawMessage `json:"content"`
	Sender      string          `json:"sender"`
	SenderLabel string          `json:"senderLabel"`
	Usage       *Usage          `json:"usage"`
	// Top-level toolResult fields (role=toolResult messages).
	ToolCallId string      `json:"toolCallId"`
	ToolName   string      `json:"toolName"`
	IsError    bool        `json:"isError"`
	Details    *msgDetails `json:"details"`
}

// msgDetails holds execution details for tool result messages.
type msgDetails struct {
	DurationMs int    `json:"durationMs"`
	Status     string `json:"status"`
}

// contentBlock represents a typed block within an array content field.
type contentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   string          `json:"content"`
	IsError   bool            `json:"is_error"`
}

// ParseTranscript reads a .jsonl transcript file and returns structured data.
// It derives the SessionID from the session header line or from the filename.
func ParseTranscript(path string) (*TranscriptResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open transcript %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	result := &TranscriptResult{}
	// pendingToolCalls maps tool_use ID to the ToolCall pointer so we can
	// attach results when the tool_result pseudo-user message arrives.
	pendingToolCalls := make(map[string]*ToolCall)

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024) // up to 1MB per line

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var raw rawLine
		if err := json.Unmarshal(line, &raw); err != nil {
			return nil, fmt.Errorf("parse line %d in %s: %w", lineNum, path, err)
		}

		// Session header line
		if raw.Type == "session" {
			result.SessionID = raw.ID
			continue
		}

		// Detect agent:final for completed status.
		if raw.Type == "agent:final" {
			result.HasFinal = true
			continue
		}

		// Parse event types: model_change, thinking_level_change, custom.
		switch raw.Type {
		case "model_change":
			result.Events = append(result.Events, TranscriptEvent{
				Type: "model_change", Timestamp: extractTimestamp(line),
				Provider: raw.Provider, ModelID: raw.ModelID,
			})
			continue
		case "thinking_level_change":
			result.Events = append(result.Events, TranscriptEvent{
				Type: "thinking_level_change", Timestamp: extractTimestamp(line),
				ThinkingLevel: raw.ThinkingLevel,
			})
			continue
		case "custom":
			result.Events = append(result.Events, TranscriptEvent{
				Type: "custom", Timestamp: extractTimestamp(line),
				CustomType: raw.CustomType,
			})
			continue
		}

		// Skip lines without a message
		if raw.Message == nil {
			continue
		}

		msg := raw.Message
		timestamp := extractTimestamp(line)

		// Top-level user field as sender fallback.
		entryUser := raw.User

		switch msg.Role {
		case "user":
			if isToolResultContent(msg.Content) {
				attachToolResults(msg.Content, pendingToolCalls)
				continue
			}
			sender := msg.Sender
			if sender == "" {
				sender = entryUser
			}
			m := Message{
				Role:        "user",
				Content:     extractTextContent(msg.Content),
				Sender:      sender,
				SenderLabel: msg.SenderLabel,
				Timestamp:   timestamp,
			}
			m.MessageKind = InferMessageKind(m.Role, m.Content)
			result.Messages = append(result.Messages, m)

		case "assistant":
			m := Message{
				Role:      "assistant",
				Timestamp: timestamp,
			}
			// Token usage: prefer message.usage, fallback to top-level tokenUsage.
			usage := msg.Usage
			if usage == nil {
				usage = raw.TokenUsage
			}
			if usage != nil {
				u := *usage
				m.Usage = &u
				result.TotalCost.Input += u.Cost.Input
				result.TotalCost.Output += u.Cost.Output
				result.TotalCost.CacheRead += u.Cost.CacheRead
				result.TotalCost.CacheWrite += u.Cost.CacheWrite
				result.TotalCost.Total += u.Cost.Total
			}
			m.Content, m.ToolCalls = extractAssistantContent(msg.Content)
			for i := range m.ToolCalls {
				pendingToolCalls[m.ToolCalls[i].ID] = &m.ToolCalls[i]
			}
			result.Messages = append(result.Messages, m)

		case "toolResult":
			if tc, ok := pendingToolCalls[msg.ToolCallId]; ok {
				tc.Result = extractTextContent(msg.Content)
				tc.IsError = msg.IsError
				if msg.Details != nil {
					tc.DurationMs = msg.Details.DurationMs
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan transcript %s: %w", path, err)
	}

	// Fallback: derive SessionID from filename if not found in header.
	if result.SessionID == "" {
		base := filepath.Base(path)
		result.SessionID = strings.TrimSuffix(base, filepath.Ext(base))
	}

	return result, nil
}

// extractTimestamp pulls the top-level "timestamp" field from a raw line.
func extractTimestamp(line []byte) int64 {
	var ts struct {
		Timestamp int64 `json:"timestamp"`
	}
	_ = json.Unmarshal(line, &ts)
	return ts.Timestamp
}

// isToolResultContent returns true if content is an array where ALL blocks
// are of type "tool_result".
func isToolResultContent(raw json.RawMessage) bool {
	if len(raw) == 0 || raw[0] != '[' {
		return false
	}
	var blocks []contentBlock
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return false
	}
	if len(blocks) == 0 {
		return false
	}
	for _, b := range blocks {
		if b.Type != "tool_result" {
			return false
		}
	}
	return true
}

// attachToolResults parses tool_result blocks and attaches them to pending
// tool calls by ID.
func attachToolResults(raw json.RawMessage, pending map[string]*ToolCall) {
	var blocks []contentBlock
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return
	}
	for _, b := range blocks {
		if b.Type != "tool_result" {
			continue
		}
		if tc, ok := pending[b.ToolUseID]; ok {
			tc.Result = b.Content
			tc.IsError = b.IsError
		}
	}
}

// extractTextContent handles content that is either a plain string or an
// array of content blocks, returning the concatenated text.
func extractTextContent(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	// Try string first.
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s
		}
	}
	// Try array of blocks.
	if raw[0] == '[' {
		var blocks []contentBlock
		if err := json.Unmarshal(raw, &blocks); err == nil {
			var parts []string
			for _, b := range blocks {
				if b.Type == "text" && b.Text != "" {
					parts = append(parts, b.Text)
				}
			}
			return strings.Join(parts, "\n")
		}
	}
	return string(raw)
}

// extractAssistantContent parses assistant content, returning text and tool
// calls separately.
func extractAssistantContent(raw json.RawMessage) (string, []ToolCall) {
	if len(raw) == 0 {
		return "", nil
	}
	// String content — no tool calls.
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s, nil
		}
	}
	// Array content.
	if raw[0] == '[' {
		var blocks []contentBlock
		if err := json.Unmarshal(raw, &blocks); err == nil {
			var textParts []string
			var toolCalls []ToolCall
			for _, b := range blocks {
				switch b.Type {
				case "text":
					if b.Text != "" {
						textParts = append(textParts, b.Text)
					}
				case "tool_use":
					toolCalls = append(toolCalls, ToolCall{
						ID:    b.ID,
						Name:  b.Name,
						Input: b.Input,
					})
				}
			}
			return strings.Join(textParts, "\n"), toolCalls
		}
	}
	return string(raw), nil
}
