package pricing

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// ModelPricing holds per-million-token costs in USD for a single model.
type ModelPricing struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead,omitempty"`
	CacheWrite float64 `json:"cacheWrite,omitempty"`
}

// Database is a thread-safe model pricing store that merges built-in prices
// with optional user overrides persisted in a JSON file.
type Database struct {
	mu       sync.RWMutex
	builtin  map[string]ModelPricing
	custom   map[string]ModelPricing
	filePath string
}

// NewDatabase creates a pricing database. If filePath is non-empty the file is
// read for user overrides; a missing file is silently ignored.
func NewDatabase(filePath string) *Database {
	db := &Database{
		builtin:  builtinPricing(),
		custom:   make(map[string]ModelPricing),
		filePath: filePath,
	}
	if filePath != "" {
		db.loadCustoms()
	}
	return db
}

// Get returns the pricing for a model using fuzzy matching:
//  1. Exact match in custom overrides, then built-in.
//  2. Strip date suffix (e.g. "-20250514") and retry.
//  3. Prefix match (longest first) across both maps.
//
// Returns nil when no match is found.
func (db *Database) Get(model string) *ModelPricing {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// 1. Exact match.
	if p, ok := db.custom[model]; ok {
		return &p
	}
	if p, ok := db.builtin[model]; ok {
		return &p
	}

	// 2. Strip trailing date suffix like "-20250514".
	stripped := stripDateSuffix(model)
	if stripped != model {
		if p, ok := db.custom[stripped]; ok {
			return &p
		}
		if p, ok := db.builtin[stripped]; ok {
			return &p
		}
	}

	// 3. Prefix match — find the longest key that is a prefix of the model.
	var best *ModelPricing
	bestLen := 0
	for k, v := range db.custom {
		if strings.HasPrefix(model, k) && len(k) > bestLen {
			p := v
			best = &p
			bestLen = len(k)
		}
	}
	for k, v := range db.builtin {
		if strings.HasPrefix(model, k) && len(k) > bestLen {
			p := v
			best = &p
			bestLen = len(k)
		}
	}
	return best
}

// GetBuiltin returns only the built-in model pricing (no user overrides).
func (db *Database) GetBuiltin() map[string]ModelPricing {
	db.mu.RLock()
	defer db.mu.RUnlock()
	out := make(map[string]ModelPricing, len(db.builtin))
	for k, v := range db.builtin {
		out[k] = v
	}
	return out
}

// GetCustom returns only user-defined overrides.
func (db *Database) GetCustom() map[string]ModelPricing {
	db.mu.RLock()
	defer db.mu.RUnlock()
	out := make(map[string]ModelPricing, len(db.custom))
	for k, v := range db.custom {
		out[k] = v
	}
	return out
}

// GetAll returns a merged view of all pricing entries (custom overrides win).
func (db *Database) GetAll() map[string]ModelPricing {
	db.mu.RLock()
	defer db.mu.RUnlock()

	merged := make(map[string]ModelPricing, len(db.builtin)+len(db.custom))
	for k, v := range db.builtin {
		merged[k] = v
	}
	for k, v := range db.custom {
		merged[k] = v
	}
	return merged
}

// Set adds or updates a custom pricing entry and persists to disk.
func (db *Database) Set(model string, p ModelPricing) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.custom[model] = p
	return db.saveCustoms()
}

// Remove deletes a custom pricing entry and persists to disk. Built-in
// entries cannot be removed.
func (db *Database) Remove(model string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	delete(db.custom, model)
	return db.saveCustoms()
}

// ResetCustoms removes all user overrides and persists to disk.
func (db *Database) ResetCustoms() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.custom = make(map[string]ModelPricing)
	return db.saveCustoms()
}

// saveCustoms writes the custom pricing map to the configured file path.
// Caller must hold db.mu.
func (db *Database) saveCustoms() error {
	if db.filePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(db.filePath), 0o755); err != nil {
		return fmt.Errorf("create pricing dir: %w", err)
	}
	data, err := json.MarshalIndent(db.custom, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal custom pricing: %w", err)
	}
	if err := os.WriteFile(db.filePath, data, 0o644); err != nil {
		return fmt.Errorf("write custom pricing: %w", err)
	}
	return nil
}

// loadCustoms reads user overrides from the configured file path.
func (db *Database) loadCustoms() {
	data, err := os.ReadFile(db.filePath)
	if err != nil {
		return
	}
	var customs map[string]ModelPricing
	if err := json.Unmarshal(data, &customs); err != nil {
		return
	}
	if customs != nil {
		db.custom = customs
	}
}

// stripDateSuffix removes a trailing date pattern like "-20250514" from a
// model name.
func stripDateSuffix(model string) string {
	if len(model) < 10 {
		return model
	}
	// Check if last 8 chars after a dash are all digits.
	dash := len(model) - 9
	if model[dash] != '-' {
		return model
	}
	for i := dash + 1; i < len(model); i++ {
		if model[i] < '0' || model[i] > '9' {
			return model
		}
	}
	return model[:dash]
}

// builtinPricing returns the default model pricing table (USD per million tokens).
func builtinPricing() map[string]ModelPricing {
	return map[string]ModelPricing{
		// Anthropic — Claude 4 family
		"claude-opus-4":   {Input: 15, Output: 75, CacheRead: 1.5, CacheWrite: 18.75},
		"claude-sonnet-4": {Input: 3, Output: 15, CacheRead: 0.3, CacheWrite: 3.75},
		"claude-haiku-4":  {Input: 0.8, Output: 4, CacheRead: 0.08, CacheWrite: 1},

		// Anthropic — Claude 3.x family
		"claude-3-5-sonnet": {Input: 3, Output: 15, CacheRead: 0.3, CacheWrite: 3.75},
		"claude-3-5-haiku":  {Input: 0.8, Output: 4, CacheRead: 0.08, CacheWrite: 1},
		"claude-3-opus":     {Input: 15, Output: 75, CacheRead: 1.5, CacheWrite: 18.75},

		// OpenAI — GPT-4 family
		"gpt-4o":      {Input: 2.5, Output: 10},
		"gpt-4o-mini": {Input: 0.15, Output: 0.6},
		"gpt-4-turbo": {Input: 10, Output: 30},
		"gpt-4":       {Input: 30, Output: 60},

		// OpenAI — o-series
		"o1":      {Input: 15, Output: 60},
		"o3":      {Input: 10, Output: 40},
		"o3-mini": {Input: 1.1, Output: 4.4},

		// Google — Gemini
		"gemini-2.5-pro":   {Input: 1.25, Output: 10},
		"gemini-2.0-flash": {Input: 0.1, Output: 0.4},
		"gemini-1.5-pro":   {Input: 1.25, Output: 5},

		// DeepSeek
		"deepseek-chat":     {Input: 0.27, Output: 1.1},
		"deepseek-reasoner": {Input: 0.55, Output: 2.19},

		// Alibaba — Qwen
		"qwen-max":   {Input: 2.5, Output: 7.5},
		"qwen-plus":  {Input: 0.5, Output: 1.5},
		"qwen-turbo": {Input: 0.15, Output: 0.6},

		// Moonshot AI — Kimi
		"moonshot-v1-128k": {Input: 1.0, Output: 3.0},
		"moonshot-v1-32k":  {Input: 0.5, Output: 1.5},
	}
}
