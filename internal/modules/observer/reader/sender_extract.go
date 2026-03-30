package reader

import (
	"encoding/json"
	"regexp"
	"strings"
)

// jsonFenceRe matches a fenced JSON code block and captures the JSON body.
var jsonFenceRe = regexp.MustCompile("(?s)```json\\s*\n(.*?)\n```")

// senderKeys lists the JSON keys to check, in priority order, when
// extracting a sender identity from a metadata block.
var senderKeys = []string{"sender", "sender_id", "name", "label", "username", "id"}

// ExtractSenderFromContent attempts to extract a user identity string from
// embedded metadata blocks in the message content. OpenClaw channels may
// embed sender information as JSON inside fenced code blocks with specific
// header lines. The function checks:
//  1. "Conversation info (untrusted metadata):" blocks
//  2. "Sender (untrusted metadata):" blocks
//  3. Any remaining JSON fenced blocks
//
// Within each block it looks for keys in priority order: sender, sender_id,
// name, label, username, id.
func ExtractSenderFromContent(content string) string {
	// Try labeled blocks first, in priority order.
	labels := []string{
		"Conversation info (untrusted metadata):",
		"Sender (untrusted metadata):",
	}
	for _, label := range labels {
		idx := strings.Index(content, label)
		if idx < 0 {
			continue
		}
		// Search for a JSON fence starting from the label position.
		sub := content[idx:]
		if id := extractFromFences(sub); id != "" {
			return id
		}
	}

	// Fallback: try any JSON fence in the whole content.
	if id := extractFromFences(content); id != "" {
		return id
	}

	// Try a simple "Name: message" colon prefix pattern.
	if idx := strings.Index(content, ":"); idx > 0 && idx < 200 {
		prefix := strings.TrimSpace(content[:idx])
		if !strings.ContainsAny(prefix, "\n\r\t") && len(prefix) > 0 && len(prefix) < 200 {
			return prefix
		}
	}

	return ""
}

// extractFromFences finds the first JSON fence in s that yields a sender id.
func extractFromFences(s string) string {
	matches := jsonFenceRe.FindAllStringSubmatch(s, -1)
	for _, m := range matches {
		body := strings.TrimSpace(m[1])
		var obj map[string]any
		if err := json.Unmarshal([]byte(body), &obj); err != nil {
			continue
		}
		for _, key := range senderKeys {
			if v, ok := obj[key]; ok {
				if str, ok := v.(string); ok && str != "" {
					return str
				}
			}
		}
	}
	return ""
}
