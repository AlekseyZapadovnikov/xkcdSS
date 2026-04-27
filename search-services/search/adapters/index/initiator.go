package index

import (
	"context"
	"log/slog"
	"time"
)

// Initiator periodically rebuilds the index.
// Performs an immediate rebuild on start, then on a timer.
type Initiator struct {
	log     *slog.Logger
	storage Storage
	ttl     time.Duration
}

// Storage is the interface implemented by Index.
type Storage interface {
	Rebuild(ctx context.Context) error
}

// NewInitiator creates an index initiator.
func NewInitiator(log *slog.Logger, storage Storage, ttl time.Duration) *Initiator {
	return &Initiator{
		log:     log.With("adapter", "index-initiator"),
		storage: storage,
		ttl:     ttl,
	}
}

// Start launches the initiator. Immediate (blocking) rebuild + periodic rebuild on timer.
// Returns a stop function.
func (init *Initiator) Start(ctx context.Context) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)

	// Immediate rebuild — block until complete,
	// so the server doesn't start with an empty index.
	init.rebuild(ctx)

	ticker := time.NewTicker(init.ttl)

	go func() {
		for {
			select {
			case <-ticker.C:
				init.rebuild(ctx)
			case <-ctx.Done():
				ticker.Stop()
				init.log.Info("index initiator stopped")
				return
			}
		}
	}()

	return cancel
}

func (init *Initiator) rebuild(ctx context.Context) {
	if err := init.storage.Rebuild(ctx); err != nil {
		init.log.Error("index rebuild failed", "error", err)
	}
}
