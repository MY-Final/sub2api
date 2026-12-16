package service

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type TicketCleanupScheduler struct {
	storage  *TicketStorageService
	interval time.Duration
	logger   *slog.Logger
}

func NewTicketCleanupScheduler(storage *TicketStorageService) *TicketCleanupScheduler {
	return &TicketCleanupScheduler{
		storage:  storage,
		interval: time.Hour,
		logger:   slog.Default(),
	}
}

func (s *TicketCleanupScheduler) Start(ctx context.Context) func() {
	if s == nil || s.storage == nil {
		return func() {}
	}
	runCtx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.runOnce(runCtx)
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-ticker.C:
				s.runOnce(runCtx)
			}
		}
	}()
	return func() {
		cancel()
		wg.Wait()
	}
}

func (s *TicketCleanupScheduler) runOnce(ctx context.Context) {
	if err := s.storage.CleanupObjects(ctx); err != nil {
		s.logger.Error("ticket object cleanup failed", "err", err)
	}
}
