package service

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

const (
	refundBatchPollInterval    = 2 * time.Second
	refundBatchLeaseTTL        = 2 * time.Minute
	refundBatchErrorCodeMaxLen = 64
	refundBatchErrorMessageMax = 1000
)

type RefundBatchRepository interface {
	CreateRefundBatch(ctx context.Context, batch *domain.RefundBatch, items []domain.RefundBatchItem) (*domain.RefundBatch, bool, error)
	GetRefundBatch(ctx context.Context, batchID int64) (*domain.RefundBatch, error)
	ListRefundBatches(ctx context.Context, filter domain.RefundBatchFilter) ([]domain.RefundBatch, int64, error)
	ClaimRefundBatch(ctx context.Context, leaseOwner string, leaseTTL time.Duration, now time.Time) (*domain.RefundBatch, error)
	RenewRefundBatchLease(ctx context.Context, batchID int64, leaseOwner string, leaseTTL time.Duration, now time.Time) (bool, error)
	UpdateRefundBatchItem(ctx context.Context, batchID int64, itemID int64, result domain.RefundBatchItemResult, now time.Time) error
	FinishRefundBatch(ctx context.Context, batchID int64, leaseOwner string, status, errorMessage string, now time.Time) error
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type RefundBatchService struct {
	repo       RefundBatchRepository
	refund     *RefundCenterService
	interval   time.Duration
	leaseTTL   time.Duration
	leaseOwner string
	stopCh     chan struct{}
	notifyCh   chan struct{}
	stopOnce   sync.Once
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}

func NewRefundBatchService(
	repo RefundBatchRepository,
	refund *RefundCenterService,
) *RefundBatchService {
	ctx, cancel := context.WithCancel(context.Background())
	return &RefundBatchService{
		repo:       repo,
		refund:     refund,
		interval:   refundBatchPollInterval,
		leaseTTL:   refundBatchLeaseTTL,
		leaseOwner: uuid.NewString(),
		stopCh:     make(chan struct{}),
		notifyCh:   make(chan struct{}, 1),
		ctx:        ctx,
		cancel:     cancel,
	}
}

func (s *RefundBatchService) Start() {
	if s == nil || s.repo == nil || s.interval <= 0 {
		return
	}
	s.wg.Add(1)
	go s.run()
	s.Notify()
}

func (s *RefundBatchService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		s.cancel()
		close(s.stopCh)
	})
	s.wg.Wait()
}

func (s *RefundBatchService) Notify() {
	if s == nil || s.notifyCh == nil {
		return
	}
	select {
	case s.notifyCh <- struct{}{}:
	default:
	}
}

func (s *RefundBatchService) run() {
	defer s.wg.Done()
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-s.notifyCh:
			s.drain()
		case <-ticker.C:
			s.drain()
		}
	}
}

func (s *RefundBatchService) drain() {
	for {
		select {
		case <-s.stopCh:
			return
		default:
		}
		processed, err := s.ProcessNext(s.ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			slog.Warn("[RefundBatch] failed to process refund batch", "error", err)
			return
		}
		if !processed {
			return
		}
	}
}

func (s *RefundBatchService) ProcessNext(ctx context.Context) (bool, error) {
	if s == nil || s.repo == nil || s.refund == nil || s.refund.repo == nil {
		return false, ErrRefundServiceUnavailable
	}
	batch, err := s.repo.ClaimRefundBatch(ctx, s.leaseOwner, s.leaseTTL, time.Now().UTC())
	if err != nil {
		return false, err
	}
	if batch == nil {
		return false, nil
	}
	if err := s.processBatch(ctx, batch); err != nil {
		return true, err
	}
	return true, nil
}

func (s *RefundBatchService) processBatch(ctx context.Context, batch *domain.RefundBatch) error {
	for index := range batch.Items {
		if err := ctx.Err(); err != nil {
			return err
		}
		item := &batch.Items[index]
		if item.Status == domain.RefundBatchItemStatusSucceeded {
			continue
		}
		status, record, err := s.processItem(ctx, batch, *item)
		if err != nil {
			return err
		}
		item.Status = status
		if status == domain.RefundBatchItemStatusSucceeded && record != nil {
			s.refund.invalidateCashRefundCaches(ctx, record.UserID)
		}
	}
	failedCount := 0
	for index := range batch.Items {
		if batch.Items[index].Status != domain.RefundBatchItemStatusSucceeded {
			failedCount++
		}
	}
	status := domain.RefundBatchStatusSucceeded
	if failedCount > 0 {
		status = domain.RefundBatchStatusFailed
	}
	return s.repo.FinishRefundBatch(
		ctx,
		batch.ID,
		s.leaseOwner,
		status,
		"",
		time.Now().UTC(),
	)
}

func (s *RefundBatchService) processItem(
	ctx context.Context,
	batch *domain.RefundBatch,
	item domain.RefundBatchItem,
) (string, *domain.RefundRecord, error) {
	var result domain.RefundBatchItemResult
	var record *domain.RefundRecord
	itemErr := s.repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		renewed, err := s.repo.RenewRefundBatchLease(txCtx, batch.ID, s.leaseOwner, s.leaseTTL, now)
		if err != nil {
			return err
		}
		if !renewed {
			return domain.ErrRefundBatchLeaseLost
		}
		existing, err := s.refund.repo.GetRefundRecordBySource(txCtx, item.SourceType, item.SourceID)
		if err != nil {
			return err
		}
		if existing != nil {
			if refundRecordOwnedByItem(existing, batch.ID, item.ID) {
				record = existing
				result = refundSuccessResult(existing, now)
			} else {
				result = refundFailureResult(item, domain.ErrRefundAlreadyCompleted, now)
			}
			return s.repo.UpdateRefundBatchItem(txCtx, batch.ID, item.ID, result, now)
		}
		input := domain.CashRefundInput{Reason: batch.Reason}
		switch item.SourceType {
		case domain.RefundSourceTypePaymentOrder:
			record, err = s.refund.cashRefundPaymentOrderTx(
				txCtx,
				batch.OperatorID,
				item.SourceID,
				input,
				&batch.ID,
				&item.ID,
			)
		case domain.RefundSourceTypeManualCredit:
			record, err = s.refund.cashRefundManualCreditTx(
				txCtx,
				batch.OperatorID,
				item.SourceID,
				input,
				&batch.ID,
				&item.ID,
			)
		default:
			err = domain.ErrRefundSourceTypeInvalid
		}
		if err != nil {
			return err
		}
		result = refundSuccessResult(record, now)
		return s.repo.UpdateRefundBatchItem(txCtx, batch.ID, item.ID, result, now)
	})
	if itemErr == nil {
		return result.Status, record, nil
	}
	if errors.Is(itemErr, domain.ErrRefundBatchLeaseLost) {
		return "", nil, itemErr
	}

	markErr := s.repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		renewed, err := s.repo.RenewRefundBatchLease(txCtx, batch.ID, s.leaseOwner, s.leaseTTL, now)
		if err != nil {
			return err
		}
		if !renewed {
			return domain.ErrRefundBatchLeaseLost
		}
		if errors.Is(itemErr, domain.ErrRefundAlreadyCompleted) {
			existing, err := s.refund.repo.GetRefundRecordBySource(txCtx, item.SourceType, item.SourceID)
			if err != nil {
				return err
			}
			if existing != nil && refundRecordOwnedByItem(existing, batch.ID, item.ID) {
				record = existing
				result = refundSuccessResult(existing, now)
				return s.repo.UpdateRefundBatchItem(txCtx, batch.ID, item.ID, result, now)
			}
		}
		result = refundFailureResult(item, itemErr, now)
		return s.repo.UpdateRefundBatchItem(txCtx, batch.ID, item.ID, result, now)
	})
	if markErr != nil {
		return "", nil, markErr
	}
	if result.Status == domain.RefundBatchItemStatusSucceeded {
		return result.Status, record, nil
	}
	return result.Status, nil, nil
}

func (s *RefundBatchService) CreateBatch(
	ctx context.Context,
	operatorID int64,
	idempotencyKey string,
	request domain.RefundBatchCreateRequest,
) (*domain.RefundBatch, error) {
	return s.createBatch(
		ctx,
		operatorID,
		domain.RefundBatchIdempotencyScopeCreate,
		idempotencyKey,
		request,
	)
}

func (s *RefundBatchService) createBatch(
	ctx context.Context,
	operatorID int64,
	idempotencyScope string,
	idempotencyKey string,
	request domain.RefundBatchCreateRequest,
) (*domain.RefundBatch, error) {
	if operatorID <= 0 {
		return nil, infraerrors.Unauthorized("UNAUTHORIZED", "administrator authentication required")
	}
	if idempotencyScope != domain.RefundBatchIdempotencyScopeCreate &&
		idempotencyScope != domain.RefundBatchIdempotencyScopeRetry {
		return nil, ErrRefundServiceUnavailable
	}
	key := strings.TrimSpace(idempotencyKey)
	if key == "" || len(key) > domain.RefundBatchIdempotencyLen {
		return nil, domain.ErrRefundBatchIdempotencyKeyInvalid
	}
	input, err := domain.ParseRefundBatchCreateRequest(request)
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil || s.refund == nil || s.refund.repo == nil {
		return nil, ErrRefundServiceUnavailable
	}
	now := time.Now().UTC()
	items := make([]domain.RefundBatchItem, 0, len(input.Items))
	for index, keyItem := range input.Items {
		source, sourceErr := s.refund.repo.GetRefundSource(ctx, keyItem.SourceType, keyItem.SourceID)
		if sourceErr != nil {
			return nil, sourceErr
		}
		items = append(items, domain.RefundBatchItem{
			SequenceNo:       index + 1,
			SourceType:       source.SourceType,
			SourceID:         source.SourceID,
			UserID:           source.UserID,
			UserEmail:        source.UserEmail,
			UserUsername:     source.UserUsername,
			Reference:        source.Reference,
			Description:      source.Description,
			RefundAmount:     source.Amount,
			PaidAmount:       source.PaidAmount,
			BonusAmount:      source.BonusAmount,
			SubscriptionDays: source.SubscriptionDays,
			Status:           domain.RefundBatchItemStatusPending,
			CreatedAt:        now,
			UpdatedAt:        now,
		})
	}
	batch := &domain.RefundBatch{
		OperatorID:       operatorID,
		Reason:           input.Reason,
		Mode:             domain.RefundBatchModeCash,
		Status:           domain.RefundBatchStatusPending,
		IdempotencyScope: idempotencyScope,
		IdempotencyKey:   key,
		TotalCount:       len(items),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	created, inserted, err := s.repo.CreateRefundBatch(ctx, batch, items)
	if err != nil {
		return nil, err
	}
	if !inserted {
		if created.Reason != input.Reason || !sameRefundBatchItems(created.Items, input.Items) {
			return nil, domain.ErrRefundBatchPayloadConflict
		}
	}
	s.Notify()
	return created, nil
}

func (s *RefundBatchService) ListBatches(
	ctx context.Context,
	filter domain.RefundBatchFilter,
) (*domain.RefundBatchPage, error) {
	normalized, err := domain.ValidateRefundBatchFilter(filter)
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, ErrRefundServiceUnavailable
	}
	items, total, err := s.repo.ListRefundBatches(ctx, normalized)
	if err != nil {
		return nil, err
	}
	pages := int(math.Ceil(float64(total) / float64(normalized.PageSize)))
	if pages < 1 {
		pages = 1
	}
	if items == nil {
		items = []domain.RefundBatch{}
	}
	return &domain.RefundBatchPage{
		Items:    items,
		Total:    total,
		Page:     normalized.Page,
		PageSize: normalized.PageSize,
		Pages:    pages,
	}, nil
}

func (s *RefundBatchService) GetBatch(
	ctx context.Context,
	batchID int64,
) (*domain.RefundBatch, error) {
	if err := domain.ValidateRefundBatchID(batchID); err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, ErrRefundServiceUnavailable
	}
	return s.repo.GetRefundBatch(ctx, batchID)
}

func (s *RefundBatchService) RetryBatch(
	ctx context.Context,
	operatorID int64,
	batchID int64,
	idempotencyKey string,
) (*domain.RefundBatch, error) {
	if operatorID <= 0 {
		return nil, infraerrors.Unauthorized("UNAUTHORIZED", "administrator authentication required")
	}
	if err := domain.ValidateRefundBatchID(batchID); err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, ErrRefundServiceUnavailable
	}
	original, err := s.repo.GetRefundBatch(ctx, batchID)
	if err != nil {
		return nil, err
	}
	if original.Status == domain.RefundBatchStatusPending ||
		original.Status == domain.RefundBatchStatusRunning {
		return nil, domain.ErrRefundBatchInProgress
	}
	items := make([]domain.RefundBatchItemKey, 0, len(original.Items))
	for index := range original.Items {
		item := original.Items[index]
		if item.Status == domain.RefundBatchItemStatusSucceeded {
			continue
		}
		items = append(items, domain.RefundBatchItemKey{
			SourceType: item.SourceType,
			SourceID:   item.SourceID,
		})
	}
	if len(items) == 0 {
		return nil, domain.ErrRefundBatchNothingToRetry
	}
	return s.createBatch(
		ctx,
		operatorID,
		domain.RefundBatchIdempotencyScopeRetry,
		idempotencyKey,
		domain.RefundBatchCreateRequest{
			Reason:                  original.Reason,
			ExternalRefundCompleted: true,
			Items:                   items,
		},
	)
}

func refundRecordOwnedByItem(record *domain.RefundRecord, batchID, itemID int64) bool {
	return record != nil &&
		record.BatchID != nil && *record.BatchID == batchID &&
		record.BatchItemID != nil && *record.BatchItemID == itemID
}

func refundSuccessResult(record *domain.RefundRecord, now time.Time) domain.RefundBatchItemResult {
	result := domain.RefundBatchItemResult{
		Status:      domain.RefundBatchItemStatusSucceeded,
		ProcessedAt: now,
	}
	if record == nil {
		return result
	}
	recordID := record.ID
	result.RefundRecordID = &recordID
	result.RefundAmount = record.RefundAmount
	result.PaidAmount = record.PaidAmount
	result.BonusAmount = record.BonusAmount
	result.SubscriptionDays = record.SubscriptionDays
	return result
}

func refundFailureResult(
	item domain.RefundBatchItem,
	err error,
	now time.Time,
) domain.RefundBatchItemResult {
	code := infraerrors.Reason(err)
	message := infraerrors.Message(err)
	if code == "" {
		code = "REFUND_BATCH_ITEM_FAILED"
		message = err.Error()
	}
	if message == "" {
		message = err.Error()
	}
	return domain.RefundBatchItemResult{
		Status:           domain.RefundBatchItemStatusFailed,
		ErrorCode:        truncateRunes(code, refundBatchErrorCodeMaxLen),
		ErrorMessage:     truncateRunes(message, refundBatchErrorMessageMax),
		RefundAmount:     item.RefundAmount,
		PaidAmount:       item.PaidAmount,
		BonusAmount:      item.BonusAmount,
		SubscriptionDays: item.SubscriptionDays,
		ProcessedAt:      now,
	}
}

func truncateRunes(value string, maxLength int) string {
	if maxLength <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= maxLength {
		return value
	}
	return string(runes[:maxLength])
}

func sameRefundBatchItems(
	existing []domain.RefundBatchItem,
	wanted []domain.RefundBatchItemKey,
) bool {
	if len(existing) != len(wanted) {
		return false
	}
	for index := range wanted {
		if existing[index].SourceType != wanted[index].SourceType ||
			existing[index].SourceID != wanted[index].SourceID {
			return false
		}
	}
	return true
}
