package reader

import "strings"

// InferMessageKind determines if a message is a special type based on content.
// Returns "" for normal messages, or one of: "heartbeat", "cron", "boot", "greeting".
func InferMessageKind(role, content string) string {
	if role != "user" {
		return ""
	}
	lower := strings.ToLower(content)

	// Heartbeat detection
	if strings.Contains(lower, "heartbeat") || strings.Contains(lower, "health check") || strings.Contains(lower, "ping") {
		return "heartbeat"
	}

	// Cron detection
	if strings.Contains(lower, "cron") || strings.Contains(lower, "scheduled task") || strings.Contains(lower, "定时任务") {
		return "cron"
	}

	// Boot detection
	if strings.Contains(lower, "boot") || strings.Contains(lower, "startup") || strings.Contains(lower, "initialization") {
		return "boot"
	}

	// Greeting detection
	if strings.Contains(lower, "greeting") || content == "" {
		return "greeting"
	}

	return ""
}
