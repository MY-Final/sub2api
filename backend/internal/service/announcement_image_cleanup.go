package service

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type AnnouncementImageCleanupScheduler struct {
	service  *AnnouncementService
	interval time.Duration
	logger   *slog.Logger
}

func NewAnnouncementImageCleanupScheduler(service *AnnouncementService) *AnnouncementImageCleanupScheduler {
	return &AnnouncementImageCleanupScheduler{
		service:  service,
		interval: time.Hour,
		logger:   slog.Default(),
	}
}

func (s *AnnouncementImageCleanupScheduler) Start(ctx context.Context) func() {
	if s == nil || s.service == nil {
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

func (s *AnnouncementImageCleanupScheduler) runOnce(ctx context.Context) {
	if err := s.service.CleanupImages(ctx); err != nil {
		s.logger.Error("announcement image cleanup failed", "err", err)
	}
}
