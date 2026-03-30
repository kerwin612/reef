package reader

import "time"

// InferSessionStatus determines session status from file mtime and transcript state.
// Completed sessions have a final agent event; otherwise recent files are active and older files are idle.
func InferSessionStatus(mtimeMs int64, hasFinal bool) string {
	if hasFinal {
		return "completed"
	}
	if mtimeMs <= 0 {
		return "idle"
	}
	if time.Since(time.UnixMilli(mtimeMs)) < 5*time.Minute {
		return "active"
	}
	return "idle"
}
