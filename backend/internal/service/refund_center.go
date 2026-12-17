package service

import (
	"context"
	"math"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type RefundCenterRepository interface {
	ListRefundQueue(ctx context.Context, filter domain.RefundQueueFilter, page, pageSize int) ([]domain.RefundQueueItem, int64, error)
	GetRefundSource(ctx context.Context, sourceType string, sourceID int64) (*domain.RefundSource, error)
}

type RefundCenterService struct {
	repo    RefundCenterRepository
	payment *PaymentService
	finance *FinanceService
}

func NewRefundCenterService(
	repo RefundCenterRepository,
	payment *PaymentService,
	finance *FinanceService,
) *RefundCenterService {
	return &RefundCenterService{repo: repo, payment: payment, finance: finance}
}

func ProvideRefundCenterService(
	repo RefundCenterRepository,
	payment *PaymentService,
	finance *FinanceService,
) *RefundCenterService {
	return NewRefundCenterService(repo, payment, finance)
}

func (s *RefundCenterService) ListQueue(
	ctx context.Context,
	filter domain.RefundQueueFilter,
) (*domain.RefundQueuePage, error) {
	normalized, err := domain.ValidateRefundQueueFilter(filter)
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, infraerrors.InternalServer("REFUND_SERVICE_UNAVAILABLE", "refund service unavailable")
	}
	items, total, err := s.repo.ListRefundQueue(ctx, normalized, normalized.Page, normalized.PageSize)
	if err != nil {
		return nil, err
	}
	for i := range items {
		s.enrichQueueItem(ctx, &items[i])
	}
	pages := int(math.Ceil(float64(total) / float64(normalized.PageSize)))
	if pages < 1 {
		pages = 1
	}
	if items == nil {
		items = []domain.RefundQueueItem{}
	}
	return &domain.RefundQueuePage{
		Items:    items,
		Total:    total,
		Page:     normalized.Page,
		PageSize: normalized.PageSize,
		Pages:    pages,
	}, nil
}

func (s *RefundCenterService) enrichQueueItem(ctx context.Context, item *domain.RefundQueueItem) {
	if item == nil {
		return
	}
	item.RefundState = domain.RefundStateForSource(item.SourceType, item.SourceStatus)
	switch item.RefundState {
	case domain.RefundStateRefunded:
		item.OnlineBlockedReason = domain.RefundBlockedAlreadyCompleted
		item.CashBlockedReason = domain.RefundBlockedAlreadyCompleted
		return
	case domain.RefundStateProcessing:
		item.OnlineBlockedReason = domain.RefundBlockedInProgress
		item.CashBlockedReason = domain.RefundBlockedInProgress
		return
	case domain.RefundStateRefundable:
	default:
		item.OnlineBlockedReason = domain.RefundBlockedStatusInvalid
		item.CashBlockedReason = domain.RefundBlockedStatusInvalid
		return
	}
	if item.SourceType == domain.RefundSourceTypeManualCredit {
		item.OnlineBlockedReason = domain.RefundBlockedOnlineUnsupported
		item.CashEligible = true
		return
	}
	if item.SourceType != domain.RefundSourceTypePaymentOrder {
		item.OnlineBlockedReason = domain.RefundBlockedStatusInvalid
		item.CashBlockedReason = domain.RefundBlockedStatusInvalid
		return
	}
	item.CashEligible = item.SourceStatus == OrderStatusCompleted ||
		item.SourceStatus == OrderStatusRefundRequested ||
		item.SourceStatus == OrderStatusRefundFailed
	if !item.CashEligible {
		item.CashBlockedReason = domain.RefundBlockedStatusInvalid
	}
	if s.payment == nil {
		item.OnlineBlockedReason = domain.RefundBlockedProviderUnavailable
		return
	}
	eligible, reason, err := s.payment.CheckOnlineRefundEligibility(ctx, item.SourceID)
	if err != nil {
		item.OnlineBlockedReason = domain.RefundBlockedProviderUnavailable
		return
	}
	item.OnlineEligible = eligible
	item.OnlineBlockedReason = reason
}
