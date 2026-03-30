package api

import (
	"net/http"
	"strings"
)

func (rt *Router) handleGetSystemPrompt(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if key == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing session key"})
		return
	}

	detail, err := rt.store.Detail(key, "")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if detail == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "session not found"})
		return
	}

	// Find system prompt: first "system" role message, or empty
	var systemPrompt string
	for _, msg := range detail.Messages {
		if msg.Role == "system" {
			systemPrompt = msg.Content
			break
		}
	}

	// Break into sections by markdown headers (# or ##)
	sections := breakdownSystemPrompt(systemPrompt)

	writeJSON(w, http.StatusOK, map[string]any{
		"sessionKey": key,
		"content":    systemPrompt,
		"totalChars": len(systemPrompt),
		"sections":   sections,
	})
}

type promptSection struct {
	Title string `json:"title"`
	Chars int    `json:"chars"`
	Level int    `json:"level"` // 1 for #, 2 for ##, etc.
}

func breakdownSystemPrompt(content string) []promptSection {
	if content == "" {
		return []promptSection{}
	}

	lines := strings.Split(content, "\n")
	var sections []promptSection
	currentTitle := "(preamble)"
	currentLevel := 0
	currentChars := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			// Save previous section
			if currentChars > 0 || currentTitle != "(preamble)" {
				sections = append(sections, promptSection{
					Title: currentTitle,
					Chars: currentChars,
					Level: currentLevel,
				})
			}
			// Parse new header
			level := 0
			for _, c := range trimmed {
				if c == '#' {
					level++
				} else {
					break
				}
			}
			currentTitle = strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			currentLevel = level
			currentChars = 0
		} else {
			currentChars += len(line) + 1 // +1 for newline
		}
	}
	// Save last section
	if currentChars > 0 || len(sections) > 0 {
		sections = append(sections, promptSection{
			Title: currentTitle,
			Chars: currentChars,
			Level: currentLevel,
		})
	}

	return sections
}
