package service

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

func (s *FinanceService) GetLedgerSummary(
	ctx context.Context,
	filter domain.LedgerFilter,
) (*domain.LedgerSummary, error) {
	normalized, err := domain.ValidateLedgerFilter(withLedgerDefaults(filter))
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, errFinanceServiceUnavailable
	}
	checkinLocation := time.FixedZone(domain.LedgerCheckinTimezone, 8*60*60)
	today := s.now().In(checkinLocation).Format("2006-01-02")
	summary, err := s.repo.GetLedgerSummary(ctx, normalized, today)
	if err != nil {
		return nil, err
	}
	if summary.Credits == nil {
		summary.Credits = []domain.LedgerCreditItem{}
	}
	return summary, nil
}

func (s *FinanceService) ListLedgerDailyUsage(
	ctx context.Context,
	filter domain.LedgerFilter,
) (*domain.LedgerDailyUsagePage, error) {
	normalized, err := domain.ValidateLedgerFilter(withLedgerDefaults(filter))
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, errFinanceServiceUnavailable
	}
	items, total, summary, err := s.repo.ListLedgerDailyUsage(ctx, normalized, normalized.Page, normalized.PageSize)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []domain.LedgerDailyUsage{}
	}
	return &domain.LedgerDailyUsagePage{
		Items:    items,
		Total:    total,
		Page:     normalized.Page,
		PageSize: normalized.PageSize,
		Pages:    domain.FinancePageCount(total, normalized.PageSize),
		Summary:  summary,
	}, nil
}

func (s *FinanceService) ListLedgerTransactions(
	ctx context.Context,
	filter domain.LedgerFilter,
) (*domain.LedgerTransactionPage, error) {
	normalized, err := domain.ValidateLedgerFilter(withLedgerDefaults(filter))
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, errFinanceServiceUnavailable
	}
	items, total, err := s.repo.ListLedgerTransactions(ctx, normalized, normalized.Page, normalized.PageSize)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []domain.LedgerTransaction{}
	}
	return &domain.LedgerTransactionPage{
		Items:    items,
		Total:    total,
		Page:     normalized.Page,
		PageSize: normalized.PageSize,
		Pages:    domain.FinancePageCount(total, normalized.PageSize),
	}, nil
}

func (s *FinanceService) GetUserLedger(
	ctx context.Context,
	userID int64,
	filter domain.LedgerFilter,
) (*domain.UserLedger, error) {
	if userID <= 0 {
		return nil, infraerrors.Unauthorized("UNAUTHORIZED", "user authentication required")
	}
	filter.UserID = &userID
	filter.OperatorID = nil
	normalized, err := domain.ValidateLedgerFilter(withLedgerDefaults(filter))
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, errFinanceServiceUnavailable
	}
	snapshot, err := s.repo.GetUserLedgerSnapshot(ctx, userID)
	if err != nil {
		return nil, err
	}
	items, total, err := s.repo.ListLedgerTransactions(ctx, normalized, normalized.Page, normalized.PageSize)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []domain.LedgerTransaction{}
	}
	return &domain.UserLedger{
		Snapshot: *snapshot,
		Items:    items,
		Total:    total,
		Page:     normalized.Page,
		PageSize: normalized.PageSize,
		Pages:    domain.FinancePageCount(total, normalized.PageSize),
	}, nil
}

func withLedgerDefaults(filter domain.LedgerFilter) domain.LedgerFilter {
	if filter.Page == 0 {
		filter.Page = domain.FinanceDefaultPage
	}
	if filter.PageSize == 0 {
		filter.PageSize = domain.FinanceDefaultPageSize
	}
	return filter
}
