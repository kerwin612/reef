package observer

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// RuntimeConfig holds settings that can be changed at runtime and persisted.
type RuntimeConfig struct {
	GatewayURL      string `json:"gatewayUrl,omitempty"`
	GatewayToken    string `json:"gatewayToken,omitempty"`
	GatewayPassword string `json:"gatewayPassword,omitempty"`
	StateDir        string `json:"stateDir,omitempty"`
	AccessMode      string `json:"accessMode,omitempty"` // "none", "token"
	AccessToken     string `json:"accessToken,omitempty"`
}

// loadRuntimeConfig reads runtime config from a JSON file.
func loadRuntimeConfig(path string) (*RuntimeConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &RuntimeConfig{AccessMode: "none"}, nil
		}
		return nil, err
	}
	var cfg RuntimeConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return &RuntimeConfig{AccessMode: "none"}, nil
	}
	if cfg.AccessMode == "" {
		cfg.AccessMode = "none"
	}
	return &cfg, nil
}

// saveRuntimeConfig writes runtime config to a JSON file.
func saveRuntimeConfig(path string, cfg *RuntimeConfig) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
