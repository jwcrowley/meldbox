package cleanup

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"gitlab.com/homelab/meldbox/internal/paste"
)

type Worker struct {
	store    paste.Store
	logger   *slog.Logger
	interval time.Duration
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

func New(store paste.Store, logger *slog.Logger, interval time.Duration) *Worker {
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	return &Worker{store: store, logger: logger, interval: interval}
}

func (w *Worker) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				count, err := w.store.CleanupExpired(ctx, time.Now().UTC(), 500)
				if err != nil {
					w.logger.Warn("expired paste cleanup failed", "err", err)
					continue
				}
				if count > 0 {
					w.logger.Info("expired pastes cleaned", "count", count)
				}
			}
		}
	}()
}

func (w *Worker) Stop() {
	if w.cancel != nil {
		w.cancel()
	}
	w.wg.Wait()
}
