package reader

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ArchiveEpoch represents one reset archive file for a session, holding
// the reset timestamp (from the filename) and the last token usage found.
type ArchiveEpoch struct {
	ResetTimestamp string
	TotalTokens    int
	InputTokens    int
	OutputTokens   int
}

// ScanArchives finds all .jsonl.reset.* files for the given sessionID in dir
// and extracts the last token usage from each. Results are sorted by
// ResetTimestamp ascending.
func ScanArchives(dir, sessionID string) ([]ArchiveEpoch, error) {
	pattern := filepath.Join(dir, sessionID+".jsonl.reset.*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("glob archives: %w", err)
	}

	var epochs []ArchiveEpoch
	for _, path := range matches {
		base := filepath.Base(path)
		// Filename format: {sessionID}.jsonl.reset.{timestamp}
		prefix := sessionID + ".jsonl.reset."
		if !strings.HasPrefix(base, prefix) {
			continue
		}
		resetTS := strings.TrimPrefix(base, prefix)

		usage, err := lastUsageFromFile(path)
		if err != nil {
			return nil, fmt.Errorf("read archive %s: %w", base, err)
		}

		epochs = append(epochs, ArchiveEpoch{
			ResetTimestamp: resetTS,
			TotalTokens:    usage.TotalTokens,
			InputTokens:    usage.Input,
			OutputTokens:   usage.Output,
		})
	}

	sort.Slice(epochs, func(i, j int) bool {
		return epochs[i].ResetTimestamp < epochs[j].ResetTimestamp
	})

	return epochs, nil
}

// lastUsageFromFile scans a .jsonl file and returns the last Usage found.
func lastUsageFromFile(path string) (Usage, error) {
	f, err := os.Open(path)
	if err != nil {
		return Usage{}, err
	}
	defer func() { _ = f.Close() }()

	var last Usage
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var wrapper struct {
			Message *struct {
				Usage *Usage `json:"usage"`
			} `json:"message"`
		}
		if err := json.Unmarshal(line, &wrapper); err != nil {
			continue
		}
		if wrapper.Message != nil && wrapper.Message.Usage != nil {
			last = *wrapper.Message.Usage
		}
	}
	if err := scanner.Err(); err != nil {
		return Usage{}, fmt.Errorf("scan %s: %w", path, err)
	}

	return last, nil
}
