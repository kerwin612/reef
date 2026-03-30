package mock

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Generator manages mock OC data generation.
type Generator struct {
	dir      string
	sessions map[string]*MockSession
	mu       sync.Mutex
	rng      *rand.Rand
	toolSeq  int
}

// MockSession tracks state for one mock session.
type MockSession struct {
	Key       string
	ID        string
	Model     string
	Messages  int
	Tokens    int
	FilePath  string
	StartedAt int64
	UpdatedAt int64
}

// NewGenerator creates a generator that writes to the given directory.
func NewGenerator(dir string) *Generator {
	return &Generator{
		dir:      dir,
		sessions: make(map[string]*MockSession),
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())), //nolint:gosec
	}
}

// Dir returns the output directory.
func (g *Generator) Dir() string {
	return g.dir
}

// sessionsDir returns the path to agents/default/sessions.
func (g *Generator) sessionsDir() string {
	return filepath.Join(g.dir, "agents", "default", "sessions")
}

// Init creates the directory structure and initial sessions with conversations.
func (g *Generator) Init(numSessions int) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	dir := g.sessionsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create sessions dir: %w", err)
	}

	for i := 0; i < numSessions; i++ {
		if err := g.createSession(); err != nil {
			return fmt.Errorf("create session %d: %w", i, err)
		}
	}

	return g.writeSessionsIndex()
}

// GenerateActivity performs a random action: new message (70%), new session (15%), or session reset (15%).
func (g *Generator) GenerateActivity() error {
	g.mu.Lock()
	defer g.mu.Unlock()

	r := g.rng.Float64()
	var err error

	switch {
	case r < 0.70:
		err = g.addRandomMessage()
	case r < 0.85:
		err = g.createSession()
	default:
		err = g.resetRandomSession()
	}

	if err != nil {
		return err
	}

	return g.writeSessionsIndex()
}

// createSession adds a new session with an initial conversation.
func (g *Generator) createSession() error {
	user := mockUsers[g.rng.Intn(len(mockUsers))]
	channel := mockChannels[g.rng.Intn(len(mockChannels))]
	model := mockModels[g.rng.Intn(len(mockModels))]

	var sessionKey string
	if channel.IsGroup {
		sessionKey = fmt.Sprintf("%s:sender:%s", channel.KeyPrefix, user.ID)
	} else {
		sessionKey = fmt.Sprintf("%s:%s", channel.KeyPrefix, user.ID)
	}

	sessID := fmt.Sprintf("sess-%s", randomHex(g.rng, 8))
	filePath := filepath.Join(g.sessionsDir(), sessID+".jsonl")
	now := time.Now()

	sess := &MockSession{
		Key:       sessionKey,
		ID:        sessID,
		Model:     model,
		FilePath:  filePath,
		StartedAt: now.UnixMilli(),
		UpdatedAt: now.UnixMilli(),
	}

	// Write session header line.
	header := map[string]any{
		"type":      "session",
		"id":        sessID,
		"version":   1,
		"timestamp": now.Format(time.RFC3339),
	}
	if err := appendJSONLine(filePath, header); err != nil {
		return err
	}

	// Write 1-3 conversation exchanges from random scenarios.
	numExchanges := 1 + g.rng.Intn(3)
	ts := now
	for j := 0; j < numExchanges; j++ {
		scenario := scenarios[g.rng.Intn(len(scenarios))]
		ts = ts.Add(time.Duration(1+g.rng.Intn(5)) * time.Second)
		if err := g.writeExchange(filePath, sess, user.ID, user.Name, scenario, ts); err != nil {
			return err
		}
	}

	g.sessions[sessionKey] = sess
	return nil
}

// addRandomMessage appends a new exchange to a random existing session.
func (g *Generator) addRandomMessage() error {
	if len(g.sessions) == 0 {
		return g.createSession()
	}

	// Pick a random session.
	keys := make([]string, 0, len(g.sessions))
	for k := range g.sessions {
		keys = append(keys, k)
	}
	key := keys[g.rng.Intn(len(keys))]
	sess := g.sessions[key]

	// Determine user from session key.
	user := mockUsers[g.rng.Intn(len(mockUsers))]
	scenario := scenarios[g.rng.Intn(len(scenarios))]
	ts := time.Now()

	return g.writeExchange(sess.FilePath, sess, user.ID, user.Name, scenario, ts)
}

// resetRandomSession archives a random session and starts fresh.
func (g *Generator) resetRandomSession() error {
	if len(g.sessions) == 0 {
		return nil
	}

	keys := make([]string, 0, len(g.sessions))
	for k := range g.sessions {
		keys = append(keys, k)
	}
	key := keys[g.rng.Intn(len(keys))]
	sess := g.sessions[key]

	// Rename current file to archive format: {sessID}.jsonl.reset.{timestamp}
	now := time.Now()
	archiveName := fmt.Sprintf("%s.jsonl.reset.%s", sess.ID, now.Format("2006-01-02T15-04-05Z"))
	archivePath := filepath.Join(g.sessionsDir(), archiveName)

	if err := os.Rename(sess.FilePath, archivePath); err != nil {
		return fmt.Errorf("archive session %s: %w", sess.ID, err)
	}

	// Write a fresh session file with a new exchange.
	header := map[string]any{
		"type":      "session",
		"id":        sess.ID,
		"version":   1,
		"timestamp": now.Format(time.RFC3339),
	}
	if err := appendJSONLine(sess.FilePath, header); err != nil {
		return err
	}

	// Reset session counters.
	sess.Messages = 0
	sess.Tokens = 0
	sess.StartedAt = now.UnixMilli()
	sess.UpdatedAt = now.UnixMilli()

	// Add an initial exchange.
	user := mockUsers[g.rng.Intn(len(mockUsers))]
	scenario := scenarios[g.rng.Intn(len(scenarios))]
	return g.writeExchange(sess.FilePath, sess, user.ID, user.Name, scenario, now)
}

// writeExchange writes a full user-question + (optional tool call/result) + assistant-reply
// sequence to the JSONL file, matching the exact format Reef's reader expects.
func (g *Generator) writeExchange(filePath string, sess *MockSession, userID, userName string, scenario Scenario, ts time.Time) error {
	tsMilli := ts.UnixMilli()

	// 1. User message.
	userLine := map[string]any{
		"message": map[string]any{
			"role":        "user",
			"content":     scenario.User,
			"sender":      userID,
			"senderLabel": userName,
		},
		"timestamp": tsMilli,
	}
	if err := appendJSONLine(filePath, userLine); err != nil {
		return err
	}
	sess.Messages++
	tsMilli += 1000 + int64(g.rng.Intn(2000))

	// 2. If there are tool calls, write assistant tool_use + user tool_result pairs.
	if len(scenario.ToolCalls) > 0 {
		for _, tc := range scenario.ToolCalls {
			g.toolSeq++
			toolID := fmt.Sprintf("tu_%06d", g.toolSeq)

			inputTokens := 200 + g.rng.Intn(400)
			outputTokens := 30 + g.rng.Intn(60)
			totalTokens := inputTokens + outputTokens

			// Assistant message with tool_use.
			assistantToolLine := map[string]any{
				"message": map[string]any{
					"role": "assistant",
					"content": []map[string]any{
						{
							"type":  "tool_use",
							"id":    toolID,
							"name":  tc.Name,
							"input": json.RawMessage(tc.Input),
						},
					},
					"usage": makeUsage(inputTokens, outputTokens, totalTokens, sess.Model),
				},
				"timestamp": tsMilli,
			}
			if err := appendJSONLine(filePath, assistantToolLine); err != nil {
				return err
			}
			sess.Tokens += totalTokens
			tsMilli += 500 + int64(g.rng.Intn(1500))

			// User tool_result pseudo-message.
			toolResultLine := map[string]any{
				"message": map[string]any{
					"role": "user",
					"content": []map[string]any{
						{
							"type":        "tool_result",
							"tool_use_id": toolID,
							"content":     tc.Result,
						},
					},
				},
				"timestamp": tsMilli,
			}
			if err := appendJSONLine(filePath, toolResultLine); err != nil {
				return err
			}
			tsMilli += 500 + int64(g.rng.Intn(1500))
		}
	}

	// 3. Final assistant reply.
	inputTokens := 400 + g.rng.Intn(600)
	outputTokens := 100 + g.rng.Intn(300)
	totalTokens := inputTokens + outputTokens

	assistantLine := map[string]any{
		"message": map[string]any{
			"role": "assistant",
			"content": []map[string]any{
				{
					"type": "text",
					"text": scenario.Reply,
				},
			},
			"usage": makeUsage(inputTokens, outputTokens, totalTokens, sess.Model),
		},
		"timestamp": tsMilli,
	}
	if err := appendJSONLine(filePath, assistantLine); err != nil {
		return err
	}
	sess.Messages++
	sess.Tokens += totalTokens
	sess.UpdatedAt = tsMilli

	return nil
}

// writeSessionsIndex writes sessions.json from current state.
func (g *Generator) writeSessionsIndex() error {
	index := make(map[string]map[string]any, len(g.sessions))
	for key, sess := range g.sessions {
		inputTokens := sess.Tokens * 65 / 100
		outputTokens := sess.Tokens - inputTokens
		index[key] = map[string]any{
			"sessionId":        sess.ID,
			"totalTokens":      sess.Tokens,
			"inputTokens":      inputTokens,
			"outputTokens":     outputTokens,
			"contextTokens":    200000,
			"model":            sess.Model,
			"totalTokensFresh": true,
			"updatedAt":        sess.UpdatedAt,
		}
	}

	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal sessions index: %w", err)
	}

	path := filepath.Join(g.sessionsDir(), "sessions.json")
	return os.WriteFile(path, data, 0o644)
}

// makeUsage builds a usage object with realistic cost values.
func makeUsage(input, output, total int, model string) map[string]any {
	// Price per token varies by model (rough approximations in USD).
	var inputPrice, outputPrice float64
	switch model {
	case "claude-sonnet-4-20250514":
		inputPrice = 0.000003
		outputPrice = 0.000015
	case "gpt-4o":
		inputPrice = 0.0000025
		outputPrice = 0.00001
	default:
		inputPrice = 0.0000005
		outputPrice = 0.000002
	}

	inputCost := float64(input) * inputPrice
	outputCost := float64(output) * outputPrice

	return map[string]any{
		"input":       input,
		"output":      output,
		"totalTokens": total,
		"cost": map[string]any{
			"input":      inputCost,
			"output":     outputCost,
			"cacheRead":  0,
			"cacheWrite": 0,
			"total":      inputCost + outputCost,
		},
	}
}

// appendJSONLine marshals v as JSON and appends it as a line to the file.
func appendJSONLine(path string, v any) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal json line: %w", err)
	}

	data = append(data, '\n')
	_, err = f.Write(data)
	return err
}

// randomHex returns a random hex string of the given byte length.
func randomHex(rng *rand.Rand, n int) string {
	const hex = "0123456789abcdef"
	b := make([]byte, n*2)
	for i := range b {
		b[i] = hex[rng.Intn(len(hex))]
	}
	return string(b)
}
