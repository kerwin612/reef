package reader

import (
	"encoding/json"
	"fmt"
	"os"
)

type SessionIndexEntry struct {
	SessionID        string `json:"sessionId"`
	TotalTokens      int    `json:"totalTokens"`
	InputTokens      int    `json:"inputTokens"`
	OutputTokens     int    `json:"outputTokens"`
	ContextTokens    int    `json:"contextTokens"`
	Model            string `json:"model"`
	TotalTokensFresh bool   `json:"totalTokensFresh"`
	UpdatedAt        int64  `json:"updatedAt"`
}

func ReadSessionsIndex(path string) (map[string]SessionIndexEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read sessions index %s: %w", path, err)
	}

	var entries map[string]SessionIndexEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parse sessions index %s: %w", path, err)
	}

	return entries, nil
}
