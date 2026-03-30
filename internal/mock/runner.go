package mock

import (
	"context"
	"log/slog"
	"time"
)

// Run starts a continuous simulation loop that generates activity at the given interval.
// It blocks until the context is canceled.
func Run(ctx context.Context, gen *Generator, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	slog.Info("mock OC running", "interval", interval, "dir", gen.Dir())

	for {
		select {
		case <-ctx.Done():
			slog.Info("mock OC stopped")
			return
		case <-ticker.C:
			if err := gen.GenerateActivity(); err != nil {
				slog.Error("generate activity error", "err", err)
			} else {
				slog.Debug("mock activity generated")
			}
		}
	}
}
