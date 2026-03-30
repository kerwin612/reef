package reader

import "strings"

// SessionTypeInfo describes the inferred type and chat kind for a session.
type SessionTypeInfo struct {
	TypeLabel string `json:"typeLabel"`
	ChatKind  string `json:"chatKind,omitempty"`
}

// InferSessionType determines the session type from the session key and ID.
func InferSessionType(sessionKey, sessionID string) SessionTypeInfo {
	switch {
	case sessionKey == "main" || strings.HasSuffix(sessionKey, ":main"):
		return SessionTypeInfo{TypeLabel: "main"}

	case strings.Contains(sessionKey, ":cron:") || strings.HasSuffix(sessionKey, ":cron"):
		return SessionTypeInfo{TypeLabel: "cron"}

	case strings.HasPrefix(sessionID, "boot-") || strings.Contains(sessionKey, ":boot"):
		return SessionTypeInfo{TypeLabel: "boot"}

	case strings.Contains(sessionKey, ":wave:"):
		return SessionTypeInfo{TypeLabel: "wave"}

	case strings.Contains(sessionKey, "slack:"):
		return SessionTypeInfo{TypeLabel: "slack", ChatKind: inferChatKindFromKey(sessionKey)}

	case strings.Contains(sessionKey, "telegram:"):
		return SessionTypeInfo{TypeLabel: "telegram", ChatKind: inferChatKindFromKey(sessionKey)}

	case strings.Contains(sessionKey, "discord:"):
		return SessionTypeInfo{TypeLabel: "discord", ChatKind: inferChatKindFromKey(sessionKey)}

	case strings.Contains(sessionKey, "feishu:"):
		return SessionTypeInfo{TypeLabel: "feishu", ChatKind: inferChatKindFromKey(sessionKey)}

	default:
		return SessionTypeInfo{TypeLabel: "user"}
	}
}

// inferChatKindFromKey extracts the chat kind from a session key based on
// known marker segments.
func inferChatKindFromKey(key string) string {
	switch {
	case strings.Contains(key, ":grp:") || strings.Contains(key, ":group:"):
		return "group"
	case strings.Contains(key, ":dm:") || strings.Contains(key, ":direct:"):
		return "direct"
	case strings.Contains(key, ":channel:"):
		return "channel"
	default:
		return ""
	}
}
