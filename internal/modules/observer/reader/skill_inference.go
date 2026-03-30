package reader

import (
	"encoding/json"
	"regexp"
	"sort"
)

// InvokedSkill records a skill that was invoked during a session, along with
// the number of times its SKILL.md file was read.
type InvokedSkill struct {
	Name      string `json:"name"`
	ReadCount int    `json:"readCount"`
}

// skillPathRe matches a path containing /skills/<name>/SKILL.md (case-insensitive).
var skillPathRe = regexp.MustCompile(`(?i)/skills/([^/]+)/SKILL\.md`)

// InferSkillFromPath extracts a skill name from a file path that matches the
// pattern /skills/<name>/SKILL.md. Returns empty string when no match.
func InferSkillFromPath(filePath string) string {
	m := skillPathRe.FindStringSubmatch(filePath)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

// InferInvokedSkills scans tool calls for Read/read operations that reference
// a SKILL.md file, counts occurrences per skill, and returns them sorted by
// ReadCount descending.
func InferInvokedSkills(toolCalls []ToolCall) []InvokedSkill {
	counts := make(map[string]int)

	for _, tc := range toolCalls {
		// Only look at read-like tool calls.
		switch tc.Name {
		case "Read", "read":
		default:
			continue
		}

		path := extractPathFromInput(tc.Input)
		if path == "" {
			continue
		}
		skill := InferSkillFromPath(path)
		if skill != "" {
			counts[skill]++
		}
	}

	if len(counts) == 0 {
		return nil
	}

	skills := make([]InvokedSkill, 0, len(counts))
	for name, count := range counts {
		skills = append(skills, InvokedSkill{Name: name, ReadCount: count})
	}
	sort.Slice(skills, func(i, j int) bool {
		return skills[i].ReadCount > skills[j].ReadCount
	})
	return skills
}

// SkillAttribution maps a skill name to the tools it used and their call counts.
type SkillAttribution struct {
	Name  string            `json:"name"`
	Tools map[string]int    `json:"tools"` // tool name → call count
}

// AttributeToolCallsToSkills tracks which tool calls belong to which skill
// by maintaining a "current skill" state. When a read(SKILL.md) is detected,
// that becomes the current skill. All subsequent tool calls are attributed to
// the current skill until another SKILL.md is read.
func AttributeToolCallsToSkills(toolCalls []ToolCall) []SkillAttribution {
	attrMap := make(map[string]map[string]int) // skill → tool → count
	var current string

	for _, tc := range toolCalls {
		name := tc.Name
		if name == "" {
			name = "unknown"
		}

		if name == "Read" || name == "read" {
			path := extractPathFromInput(tc.Input)
			skill := InferSkillFromPath(path)
			if skill != "" {
				current = skill
				if attrMap[current] == nil {
					attrMap[current] = make(map[string]int)
				}
				attrMap[current]["read"]++
				continue
			}
		}

		if current != "" {
			if attrMap[current] == nil {
				attrMap[current] = make(map[string]int)
			}
			attrMap[current][name]++
		}
	}

	if len(attrMap) == 0 {
		return nil
	}

	result := make([]SkillAttribution, 0, len(attrMap))
	for name, tools := range attrMap {
		result = append(result, SkillAttribution{Name: name, Tools: tools})
	}
	sort.Slice(result, func(i, j int) bool {
		// Sort by total tool calls descending.
		var ci, cj int
		for _, v := range result[i].Tools { ci += v }
		for _, v := range result[j].Tools { cj += v }
		return ci > cj
	})
	return result
}

// extractPathFromInput attempts to extract a file path from a tool call's
// JSON input. Checks "path" and "file_path" first, then scans all string values.
func extractPathFromInput(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return ""
	}
	// Priority: explicit path keys.
	for _, key := range []string{"path", "file_path"} {
		if v, ok := obj[key]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	// Fallback: scan all string values for a skill path match.
	for _, v := range obj {
		if s, ok := v.(string); ok && skillPathRe.MatchString(s) {
			return s
		}
	}
	return ""
}
