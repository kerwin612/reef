package enhancement

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
)

// Receiver is an HTTP server that receives Probe POST events on localhost.
type Receiver struct {
	store  *Store
	server *http.Server
}

// NewReceiver creates a new Receiver backed by the given store.
func NewReceiver(store *Store) *Receiver {
	return &Receiver{store: store}
}

// Start begins listening on 127.0.0.1:{port} for probe events.
func (r *Receiver) Start(port int) error {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /enhancement/events", r.handleEvents)

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	r.server = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("enhancement receiver listen: %w", err)
	}

	go r.server.Serve(ln)
	return nil
}

// Stop gracefully shuts down the receiver.
func (r *Receiver) Stop() {
	if r.server != nil {
		r.server.Shutdown(context.Background())
	}
}

type eventsPayload struct {
	Events []Event `json:"events"`
}

type acceptedResponse struct {
	Accepted int `json:"accepted"`
}

func (r *Receiver) handleEvents(w http.ResponseWriter, req *http.Request) {
	var payload eventsPayload
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	r.store.Ingest(payload.Events)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(acceptedResponse{Accepted: len(payload.Events)})
}
