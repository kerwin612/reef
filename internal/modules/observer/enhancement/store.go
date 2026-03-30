package enhancement

import (
	"sync"
	"time"
)

// Event represents a single event received from the Reef Probe.
type Event struct {
	Category   string         `json:"category"`
	Type       string         `json:"type"`
	Timestamp  int64          `json:"ts"`
	Seq        int            `json:"seq"`
	SessionKey string         `json:"sessionKey"`
	Payload    map[string]any `json:"payload"`
}

// Store is a thread-safe in-memory event store.
type Store struct {
	mu           sync.RWMutex
	events       []Event
	bySession    map[string][]Event
	lastReceived time.Time
	maxEvents    int
}

// NewStore creates a new Store. If maxEvents <= 0, defaults to 10000.
func NewStore(maxEvents int) *Store {
	if maxEvents <= 0 {
		maxEvents = 10000
	}
	return &Store{
		events:    make([]Event, 0),
		bySession: make(map[string][]Event),
		maxEvents: maxEvents,
	}
}

// Ingest appends events to the store and trims if over capacity.
func (s *Store) Ingest(events []Event) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastReceived = time.Now()

	for _, e := range events {
		s.events = append(s.events, e)
		if e.SessionKey != "" {
			s.bySession[e.SessionKey] = append(s.bySession[e.SessionKey], e)
		}
	}

	// Trim if over capacity.
	if len(s.events) > s.maxEvents {
		excess := len(s.events) - s.maxEvents
		removed := s.events[:excess]
		s.events = s.events[excess:]

		// Clean up bySession index for removed events.
		sessionsToClean := make(map[string]bool)
		for _, e := range removed {
			if e.SessionKey != "" {
				sessionsToClean[e.SessionKey] = true
			}
		}
		for sk := range sessionsToClean {
			sessionEvents := s.bySession[sk]
			// Keep only events that are still in the main slice.
			kept := sessionEvents[:0]
			for _, e := range sessionEvents {
				if e.Seq >= s.events[0].Seq || !contains(removed, e) {
					kept = append(kept, e)
				}
			}
			if len(kept) == 0 {
				delete(s.bySession, sk)
			} else {
				s.bySession[sk] = kept
			}
		}
	}
}

// contains checks if an event is in a slice by pointer-like identity (seq + sessionKey + timestamp).
func contains(events []Event, e Event) bool {
	for _, ev := range events {
		if ev.Seq == e.Seq && ev.SessionKey == e.SessionKey && ev.Timestamp == e.Timestamp {
			return true
		}
	}
	return false
}

// ListEvents returns events newest first, optionally filtered by type.
// If limit <= 0, defaults to 100.
func (s *Store) ListEvents(eventType string, limit int) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 100
	}

	result := make([]Event, 0, limit)
	for i := len(s.events) - 1; i >= 0 && len(result) < limit; i-- {
		e := s.events[i]
		if eventType == "" || e.Type == eventType {
			result = append(result, e)
		}
	}
	return result
}

// EventsForSession returns all events for a given session key.
func (s *Store) EventsForSession(sessionKey string) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()

	events := s.bySession[sessionKey]
	if events == nil {
		return []Event{}
	}
	out := make([]Event, len(events))
	copy(out, events)
	return out
}

// IsActive returns true if the last received event was within 30 seconds.
func (s *Store) IsActive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.lastReceived.IsZero() {
		return false
	}
	return time.Since(s.lastReceived) < 30*time.Second
}

// LastReceivedAt returns the time of the last received event batch.
func (s *Store) LastReceivedAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastReceived
}

// Count returns the total number of stored events.
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.events)
}
