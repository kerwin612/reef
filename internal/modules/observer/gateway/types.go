package gateway

// HealthResult describes the runtime state of the OpenClaw Gateway process.
type HealthResult struct {
	Running   bool    `json:"running"`
	Version   string  `json:"version,omitempty"`
	Pid       int     `json:"pid,omitempty"`
	MemoryMB  float64 `json:"memoryMb,omitempty"`
	CPUPct    float64 `json:"cpuPercent,omitempty"`
	UptimeSec float64 `json:"uptimeSec,omitempty"`
}

// LogEntry is a single log line returned by the Gateway.
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Content   string `json:"content"`
}

// TailResult is the response for a logs.tail RPC call.
type TailResult struct {
	Entries []LogEntry `json:"entries"`
	Cursor  string     `json:"cursor,omitempty"`
	HasMore bool       `json:"hasMore"`
}
