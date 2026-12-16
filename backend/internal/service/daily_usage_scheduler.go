package service

import (
	"context"
	"time"
)

const (
	dailyUsageReportTickInterval  = time.Minute
	dailyUsageReportLeaderLockKey = "daily_usage_report:scheduler"
	dailyUsageReportLeaderLockTTL = 15 * time.Minute
	dailyUsageReportCleanupEvery  = 24 * time.Hour
)

func (s *DailyUsageReportService) Start() {
	if s == nil {
		return
	}
	s.startOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		s.cancel = cancel
		s.wg.Add(1)
		go s.schedulerLoop(ctx)
	})
}

func (s *DailyUsageReportService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		if s.cancel != nil {
			s.cancel()
		}
		s.wg.Wait()
	})
}

func (s *DailyUsageReportService) schedulerLoop(ctx context.Context) {
	defer s.wg.Done()
	ticker := time.NewTicker(dailyUsageReportTickInterval)
	defer ticker.Stop()
	s.schedulerTick(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.schedulerTick(ctx)
		}
	}
}

func (s *DailyUsageReportService) schedulerTick(parent context.Context) {
	lockCtx, cancel := context.WithTimeout(parent, dailyUsageReportLeaderLockTTL-30*time.Second)
	defer cancel()
	release, acquired := tryAcquireSingletonLeaderLock(
		lockCtx,
		s.lockCache,
		s.db,
		dailyUsageReportLeaderLockKey,
		s.instanceID,
		dailyUsageReportLeaderLockTTL,
	)
	if !acquired {
		return
	}
	defer release()
	s.RunOnce(lockCtx, s.now())
}
