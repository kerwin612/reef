package reader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultHeadBytes = 128 * 1024 // 128KB
	defaultTailBytes = 128 * 1024 // 128KB
)

// HeadTailResult holds the result of a head/tail JSONL parse.
type HeadTailResult struct {
	SessionID  string
	Messages   []Message
	Events     []TranscriptEvent
	TotalCost  Cost
	TotalLines int   // estimated total line count
	IsPartial  bool  // true if middle was skipped
	HasFinal   bool  // true if agent:final was found
	FileSize   int64
}

// ParseTranscriptHeadTail reads the head and tail of a .jsonl transcript file
// and returns structured data. If the file is small enough, it delegates to
// ParseTranscript for a full parse. Otherwise it reads headBytes from the
// beginning and tailBytes from the end, skipping the middle.
func ParseTranscriptHeadTail(path string, headBytes, tailBytes int) (*HeadTailResult, error) {
	if headBytes <= 0 {
		headBytes = defaultHeadBytes
	}
	if tailBytes <= 0 {
		tailBytes = defaultTailBytes
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open transcript %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat transcript %s: %w", path, err)
	}
	fileSize := info.Size()

	// If file is small enough, do a full parse.
	if fileSize <= int64(headBytes+tailBytes) {
		full, err := ParseTranscript(path)
		if err != nil {
			return nil, err
		}
		return &HeadTailResult{
			SessionID:  full.SessionID,
			Messages:   full.Messages,
			TotalCost:  full.TotalCost,
			TotalLines: len(full.Messages),
			IsPartial:  false,
			FileSize:   fileSize,
		}, nil
	}

	// Read head portion.
	headBuf := make([]byte, headBytes)
	n, err := f.Read(headBuf)
	if err != nil {
		return nil, fmt.Errorf("read head of %s: %w", path, err)
	}
	headBuf = headBuf[:n]

	// Parse head lines (only complete lines).
	headLines := extractCompleteLines(headBuf)

	// Estimate total lines from average line size in head.
	avgLineSize := int64(len(headBuf)) / int64(max(len(headLines), 1))
	estimatedTotalLines := int(fileSize / max(avgLineSize, 1))

	// Read tail portion.
	tailStart := fileSize - int64(tailBytes)
	tailBuf := make([]byte, tailBytes)
	n, err = f.ReadAt(tailBuf, tailStart)
	if err != nil {
		return nil, fmt.Errorf("read tail of %s: %w", path, err)
	}
	tailBuf = tailBuf[:n]

	// Skip first partial line in tail.
	tailLines := skipFirstPartialLine(tailBuf)

	result := &HeadTailResult{
		TotalLines: estimatedTotalLines,
		IsPartial:  true,
		FileSize:   fileSize,
	}

	pendingToolCalls := make(map[string]*ToolCall)

	// Parse head lines.
	for i, line := range headLines {
		if len(line) == 0 {
			continue
		}
		parseLineInto(line, i+1, path, result, pendingToolCalls)
	}

	// Parse tail lines.
	for i, line := range tailLines {
		if len(line) == 0 {
			continue
		}
		parseLineInto(line, estimatedTotalLines-len(tailLines)+i+1, path, result, pendingToolCalls)
	}

	// Fallback: derive SessionID from filename if not found in header.
	if result.SessionID == "" {
		base := filepath.Base(path)
		result.SessionID = strings.TrimSuffix(base, filepath.Ext(base))
	}

	return result, nil
}

// parseLineInto parses a single JSONL line and appends messages/costs to the result.
func parseLineInto(line []byte, _ int, _ string, result *HeadTailResult, pendingToolCalls map[string]*ToolCall) {
	var raw rawLine
	if err := json.Unmarshal(line, &raw); err != nil {
		return // skip unparseable lines in head/tail mode
	}

	if raw.Type == "session" {
		result.SessionID = raw.ID
		return
	}
	if raw.Type == "agent:final" {
		result.HasFinal = true
		return
	}

	// Parse event types.
	switch raw.Type {
	case "model_change":
		result.Events = append(result.Events, TranscriptEvent{
			Type: "model_change", Timestamp: extractTimestamp(line),
			Provider: raw.Provider, ModelID: raw.ModelID,
		})
		return
	case "thinking_level_change":
		result.Events = append(result.Events, TranscriptEvent{
			Type: "thinking_level_change", Timestamp: extractTimestamp(line),
			ThinkingLevel: raw.ThinkingLevel,
		})
		return
	case "custom":
		result.Events = append(result.Events, TranscriptEvent{
			Type: "custom", Timestamp: extractTimestamp(line),
			CustomType: raw.CustomType,
		})
		return
	}

	if raw.Message == nil {
		return
	}

	msg := raw.Message
	timestamp := extractTimestamp(line)
	entryUser := raw.User

	switch msg.Role {
	case "user":
		if isToolResultContent(msg.Content) {
			attachToolResults(msg.Content, pendingToolCalls)
			return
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

// extractCompleteLines splits buf into complete lines (dropping any trailing partial line).
func extractCompleteLines(buf []byte) [][]byte {
	lines := bytes.Split(buf, []byte("\n"))
	// Drop last element if it's a partial line (no trailing newline).
	if len(lines) > 0 && !bytes.HasSuffix(buf, []byte("\n")) {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// skipFirstPartialLine drops the first (possibly partial) line from buf and
// returns the remaining complete lines.
func skipFirstPartialLine(buf []byte) [][]byte {
	idx := bytes.IndexByte(buf, '\n')
	if idx < 0 {
		return nil
	}
	remaining := buf[idx+1:]
	lines := bytes.Split(remaining, []byte("\n"))
	// Drop last element if partial.
	if len(lines) > 0 && !bytes.HasSuffix(remaining, []byte("\n")) {
		lines = lines[:len(lines)-1]
	}
	return lines
}
