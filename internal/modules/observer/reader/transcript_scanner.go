package reader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// fileFingerprint stores the mtime and size of a file so we can detect changes
// without re-reading the content.
type fileFingerprint struct {
	ModTime time.Time
	Size    int64
}

// TranscriptScanner incrementally scans a directory for .jsonl transcript
// files, caching parsed results and only re-parsing when a file's mtime or
// size has changed.
type TranscriptScanner struct {
	mu                sync.Mutex
	fingerprints      map[string]fileFingerprint
	cache             map[string]*TranscriptResult
	headTailThreshold int
}

// NewTranscriptScanner creates a new scanner with empty caches.
func NewTranscriptScanner(headTailThreshold int) *TranscriptScanner {
	return &TranscriptScanner{
		fingerprints:      make(map[string]fileFingerprint),
		cache:             make(map[string]*TranscriptResult),
		headTailThreshold: headTailThreshold,
	}
}

// Scan globs for *.jsonl files in dir (skipping *.jsonl.reset.* archives),
// stats each file, and re-parses only those whose fingerprint has changed.
// Returns a map keyed by session ID.
func (s *TranscriptScanner) Scan(dir string) (map[string]*TranscriptResult, error) {
	pattern := filepath.Join(dir, "*.jsonl")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("glob transcripts: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Track which files are still present so we can prune stale cache entries.
	seen := make(map[string]struct{}, len(matches))

	for _, path := range matches {
		base := filepath.Base(path)
		// Skip archive files (*.jsonl.reset.*).
		if strings.Contains(base, ".jsonl.reset.") {
			continue
		}

		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", base, err)
		}

		fp := fileFingerprint{
			ModTime: info.ModTime(),
			Size:    info.Size(),
		}

		seen[path] = struct{}{}

		// If fingerprint matches, skip re-parse.
		if prev, ok := s.fingerprints[path]; ok && prev == fp {
			continue
		}

		var result *TranscriptResult
		if s.headTailThreshold > 0 && info.Size() > int64(s.headTailThreshold) {
			ht, err := ParseTranscriptHeadTail(path, 0, 0)
			if err != nil {
				return nil, fmt.Errorf("parse head/tail %s: %w", base, err)
			}
			result = &TranscriptResult{
				SessionID: ht.SessionID,
				Messages:  ht.Messages,
				TotalCost: ht.TotalCost,
				HasFinal:  ht.HasFinal,
				Events:    ht.Events,
			}
		} else {
			var err error
			result, err = ParseTranscript(path)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", base, err)
			}
		}

		s.fingerprints[path] = fp
		s.cache[path] = result
	}

	// Prune entries for files that no longer exist.
	for path := range s.fingerprints {
		if _, ok := seen[path]; !ok {
			delete(s.fingerprints, path)
			delete(s.cache, path)
		}
	}

	// Build result map keyed by session ID.
	results := make(map[string]*TranscriptResult, len(s.cache))
	for _, r := range s.cache {
		results[r.SessionID] = r
	}

	return results, nil
}
