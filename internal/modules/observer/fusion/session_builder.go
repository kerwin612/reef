package fusion

import (
	"fmt"
	"strings"

	"github.com/kerwin612/reef/internal/modules/observer/pricing"
	"github.com/kerwin612/reef/internal/modules/observer/reader"
)

// BuildSessionOpts holds optional metadata about the transcript file.
type BuildSessionOpts struct {
	FileMtimeMs int64
	FileSize    int64
	PricingDB   *pricing.Database
}

// BuildSession fuses a sessions.json index entry with optional transcript
// data into a unified Session struct.
func BuildSession(sessionKey string, index reader.SessionIndexEntry, transcript *reader.TranscriptResult, opts *BuildSessionOpts) Session {
	s := Session{
		SessionKey: sessionKey,
		SessionID:  index.SessionID,
		Model:      index.Model,
		Status:     "idle",
	}

	// Infer session type.
	typeInfo := reader.InferSessionType(sessionKey, index.SessionID)
	s.TypeLabel = typeInfo.TypeLabel
	s.ChatKind = typeInfo.ChatKind

	// Infer status from file mtime + transcript completion state.
	hasFinal := transcript != nil && transcript.HasFinal
	if opts != nil && opts.FileMtimeMs > 0 {
		s.Status = reader.InferSessionStatus(opts.FileMtimeMs, hasFinal)
		s.FileSize = opts.FileSize
	} else if hasFinal {
		s.Status = "completed"
	}

	if transcript != nil {
		s.MessageCount = len(transcript.Messages)
		s.Cost = transcript.TotalCost

		// Accumulate token usage from per-message Usage fields.
		var inputTotal, outputTotal int
		for _, msg := range transcript.Messages {
			if msg.Usage != nil {
				inputTotal += msg.Usage.Input
				outputTotal += msg.Usage.Output
			}
		}
		totalFromTranscript := inputTotal + outputTotal

		if totalFromTranscript > 0 {
			s.TokenUsage = TokenUsage{
				Input:  inputTotal,
				Output: outputTotal,
				Total:  totalFromTranscript,
				Source: "transcript",
			}
		} else {
			// Transcript exists but has no per-message token data; fall back.
			s.TokenUsage = tokenUsageFromIndex(index)
		}

		// If transcript had no cost data, compute from pricing database.
		if s.Cost.Total == 0 && s.TokenUsage.Total > 0 && opts != nil && opts.PricingDB != nil {
			s.Cost.Total = pricing.CalculateCost(
				opts.PricingDB, s.Model,
				s.TokenUsage.Input, s.TokenUsage.Output, 0, 0,
			)
		}

		// Extract participants and timestamps from messages.
		s.Participants = extractParticipants(transcript.Messages)
		s.StartedAt, s.LastActiveAt = extractTimestamps(transcript.Messages)
	} else {
		// No transcript: use index data only.
		s.TokenUsage = tokenUsageFromIndex(index)
		if index.UpdatedAt > 0 {
			s.LastActiveAt = index.UpdatedAt
		}
	}

	// Resolve display names for participants with unknown/empty names.
	for i := range s.Participants {
		if s.Participants[i].Name == "" || s.Participants[i].Name == "unknown" {
			s.Participants[i].Name = resolveDisplayUser(s.Participants[i].ID, s.TypeLabel)
		}
	}

	// Compute participant summary.
	s.ParticipantSummary = formatParticipantSummary(s.Participants)

	// Compute duration.
	if s.StartedAt > 0 && s.LastActiveAt > 0 {
		s.Duration = s.LastActiveAt - s.StartedAt
	}

	// Infer invoked skills from all tool calls.
	if transcript != nil {
		var allToolCalls []reader.ToolCall
		for _, msg := range transcript.Messages {
			allToolCalls = append(allToolCalls, msg.ToolCalls...)
		}
		s.InvokedSkills = reader.InferInvokedSkills(allToolCalls)
	}

	// If no token data from transcript or index, estimate from file size.
	if s.TokenUsage.Total == 0 && opts != nil && opts.FileSize > 0 {
		s.EstimatedTokens = int(opts.FileSize / 4) // ~4 bytes per token heuristic
		s.TokenUsage = TokenUsage{
			Total:  s.EstimatedTokens,
			Source: "estimated",
		}
	}

	// Always compute EstimatedTokens for dual-track display even when we have real data.
	if opts != nil && opts.FileSize > 0 {
		s.EstimatedTokens = int(opts.FileSize / 4)
	}

	// totalTokensFresh flag from sessions.json.
	s.TotalTokensFresh = index.TotalTokensFresh

	// Context utilization from sessions.json contextTokens.
	// Reliable only if transcript has real data OR index totalTokensFresh is true.
	s.ContextTokens = index.ContextTokens
	transcriptHasRealData := s.TokenUsage.Source == "transcript" && s.TokenUsage.Total > 0
	indexTotalOk := index.TotalTokensFresh && index.TotalTokens > 0
	s.ContextUtilizationReliable = s.ContextTokens > 0 && (transcriptHasRealData || indexTotalOk)

	if s.ContextTokens > 0 && s.TokenUsage.Total > 0 {
		s.ContextUtilization = float64(s.TokenUsage.Total) / float64(s.ContextTokens) * 100
		if s.ContextUtilization > 100 {
			s.ContextUtilization = 100
		}
	}

	return s
}

// formatParticipantSummary returns a short summary like "Alice (+2)".
func formatParticipantSummary(participants []Participant) string {
	if len(participants) == 0 {
		return ""
	}
	name := participants[0].Name
	if len(participants) == 1 {
		return name
	}
	return fmt.Sprintf("%s (+%d)", name, len(participants)-1)
}

// tokenUsageFromIndex builds a TokenUsage from the sessions.json index entry.
func tokenUsageFromIndex(index reader.SessionIndexEntry) TokenUsage {
	return TokenUsage{
		Input:  index.InputTokens,
		Output: index.OutputTokens,
		Total:  index.TotalTokens,
		Source: "sessions_json",
	}
}

// placeholderIDs are sender identifiers that should not appear as real participants.
var placeholderIDs = map[string]bool{
	"heartbeat": true, "cron": true, "boot": true, "greeting": true,
	"unknown": true, "": true, "system": true,
}

// isPlaceholder checks if a sender ID is a placeholder that should be filtered out.
func isPlaceholder(id string) bool {
	return placeholderIDs[strings.ToLower(strings.TrimSpace(id))]
}

// resolveDisplayUser maps unknown or system senders to semantic labels.
func resolveDisplayUser(userID, typeLabel string) string {
	if userID != "" && userID != "unknown" {
		return userID
	}
	switch typeLabel {
	case "heartbeat", "cron", "boot":
		return typeLabel
	default:
		return "unknown"
	}
}

// extractParticipants deduplicates user participants from messages. It uses
// Sender/SenderLabel fields first, falling back to ExtractSenderFromContent.
// Filters out placeholder IDs (heartbeat, cron, boot, greeting, unknown, '').
func extractParticipants(messages []reader.Message) []Participant {
	seen := make(map[string]struct{})
	var participants []Participant

	for _, msg := range messages {
		if msg.Role != "user" {
			continue
		}

		id := msg.Sender
		name := msg.SenderLabel
		source := "jsonl_field"

		if id == "" && name == "" {
			extracted := reader.ExtractSenderFromContent(msg.Content)
			if extracted != "" {
				id = extracted
				name = extracted
				source = "content_parse"
			}
		}

		if id == "" && name == "" {
			continue
		}

		// Filter out placeholder senders.
		if isPlaceholder(id) && isPlaceholder(name) {
			continue
		}

		// Use id as dedup key; fall back to name if id is empty.
		key := id
		if key == "" {
			key = name
		}

		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		if name == "" {
			name = id
		}

		participants = append(participants, Participant{
			ID:     id,
			Name:   name,
			Source: source,
		})
	}

	return participants
}

// extractTimestamps returns the earliest and latest timestamps from messages.
func extractTimestamps(messages []reader.Message) (startedAt, lastActiveAt int64) {
	for _, msg := range messages {
		if msg.Timestamp == 0 {
			continue
		}
		if startedAt == 0 || msg.Timestamp < startedAt {
			startedAt = msg.Timestamp
		}
		if msg.Timestamp > lastActiveAt {
			lastActiveAt = msg.Timestamp
		}
	}
	return
}
