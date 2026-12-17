package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

var ErrRefundServiceUnavailable = infraerrors.InternalServer(
	"REFUND_SERVICE_UNAVAILABLE",
	"refund service unavailable",
)

type RefundCenterRepository interface {
	ListRefundQueue(ctx context.Context, filter domain.RefundQueueFilter, page, pageSize int) ([]domain.RefundQueueItem, int64, error)
	GetRefundSource(ctx context.Context, sourceType string, sourceID int64) (*domain.RefundSource, error)
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	GetRefundRecordBySource(ctx context.Context, sourceType string, sourceID int64) (*domain.RefundRecord, error)
	CreateRefundRecordIfAbsent(ctx context.Context, record *domain.RefundRecord) (*domain.RefundRecord, bool, error)
	LockPaymentOrderForRefund(ctx context.Context, orderID int64) (*domain.RefundPaymentOrder, error)
	LockActiveSubscriptionForRefund(ctx context.Context, userID, groupID int64) (*UserSubscription, error)
	LockUserWallet(ctx context.Context, userID int64) (*domain.FinanceUserWallet, error)
	ApplyCashRefundWalletBalance(ctx context.Context, userID int64, balance, bonus decimal.Decimal) error
	SetWalletContext(ctx context.Context, operation string, operatorID int64, reason, reference string) error
	MarkPaymentOrderCashRefunded(ctx context.Context, orderID int64, amount decimal.Decimal, reason string, refundedAt time.Time) error
	WritePaymentRefundAudit(ctx context.Context, orderID int64, action, operator, detail string) error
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

func (s *RefundCenterService) GetSource(
	ctx context.Context,
	sourceType string,
	sourceID int64,
) (*domain.RefundSource, error) {
	if err := domain.ValidateRefundSourceType(sourceType); err != nil {
		return nil, err
	}
	if err := domain.ValidateRefundSourceID(sourceID); err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, ErrRefundServiceUnavailable
	}
	source, err := s.repo.GetRefundSource(ctx, sourceType, sourceID)
	if err != nil {
		return nil, err
	}
	eligibility := s.evaluateRefundEligibility(ctx, source.SourceType, source.SourceID, source.SourceStatus)
	source.RefundState = eligibility.RefundState
	source.OnlineEligible = eligibility.OnlineEligible
	source.CashEligible = eligibility.CashEligible
	source.OnlineBlockedReason = eligibility.OnlineBlockedReason
	source.CashBlockedReason = eligibility.CashBlockedReason
	return source, nil
}

func (s *RefundCenterService) CashRefundPaymentOrder(
	ctx context.Context,
	operatorID int64,
	orderID int64,
	request domain.CashRefundRequest,
) (*domain.RefundRecord, error) {
	if operatorID <= 0 {
		return nil, infraerrors.Unauthorized("UNAUTHORIZED", "administrator authentication required")
	}
	if err := domain.ValidateRefundSourceID(orderID); err != nil {
		return nil, err
	}
	input, err := domain.ParseCashRefundRequest(request)
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, ErrRefundServiceUnavailable
	}
	var result *domain.RefundRecord
	err = s.repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		record, refundErr := s.cashRefundPaymentOrderTx(txCtx, operatorID, orderID, input, nil, nil)
		if refundErr != nil {
			return refundErr
		}
		result = record
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateCashRefundCaches(ctx, result.UserID)
	return result, nil
}

func (s *RefundCenterService) cashRefundPaymentOrderTx(
	ctx context.Context,
	operatorID int64,
	orderID int64,
	input domain.CashRefundInput,
	batchID *int64,
	batchItemID *int64,
) (*domain.RefundRecord, error) {
	order, err := s.repo.LockPaymentOrderForRefund(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if err := validateCashRefundOrderStatus(order.Status); err != nil {
		return nil, err
	}
	existing, err := s.repo.GetRefundRecordBySource(ctx, domain.RefundSourceTypePaymentOrder, orderID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, domain.ErrRefundAlreadyCompleted
	}

	now := time.Now().UTC()
	record := &domain.RefundRecord{
		SourceType:              domain.RefundSourceTypePaymentOrder,
		SourceID:                order.ID,
		UserID:                  order.UserID,
		OperatorID:              operatorID,
		BatchID:                 batchID,
		BatchItemID:             batchItemID,
		Currency:                normalizeRefundCurrency(order.Currency),
		Reason:                  input.Reason,
		ExternalRefundCompleted: true,
		CreatedAt:               now,
	}
	refundAmount := order.Amount.Round(8)
	if refundAmount.LessThanOrEqual(decimal.Zero) {
		return nil, domain.ErrRefundSourceStatusInvalid
	}
	record.RefundAmount = refundAmount

	switch order.OrderType {
	case payment.OrderTypeBalance:
		bonus := order.BonusAmount.Round(8)
		if bonus.IsNegative() {
			bonus = decimal.Zero
		}
		if bonus.GreaterThan(refundAmount) {
			bonus = refundAmount
		}
		paid := refundAmount.Sub(bonus)
		wallet, lockErr := s.repo.LockUserWallet(ctx, order.UserID)
		if lockErr != nil {
			return nil, lockErr
		}
		if wallet.PaidBalance.LessThan(paid) || wallet.BonusBalance.LessThan(bonus) {
			return nil, domain.ErrRefundInsufficientBalance
		}
		paidAfter := wallet.PaidBalance.Sub(paid)
		bonusAfter := wallet.BonusBalance.Sub(bonus)
		balanceAfter := paidAfter.Add(bonusAfter)
		if boundsErr := validateFinanceWalletBounds(
			balanceAfter,
			bonusAfter,
			wallet.TotalRecharged,
			wallet.TotalPaidRecharged,
		); boundsErr != nil {
			return nil, boundsErr
		}
		if setErr := s.repo.SetWalletContext(
			ctx,
			"refund",
			operatorID,
			input.Reason,
			fmt.Sprintf("payment_order:%d:cash_refund", order.ID),
		); setErr != nil {
			return nil, setErr
		}
		if updateErr := s.repo.ApplyCashRefundWalletBalance(ctx, order.UserID, balanceAfter, bonusAfter); updateErr != nil {
			return nil, updateErr
		}
		record.PaidAmount = paid
		record.BonusAmount = bonus
	case payment.OrderTypeSubscription:
		if order.SubscriptionGroupID == nil || order.SubscriptionDays <= 0 {
			return nil, domain.ErrRefundSubscriptionUnavailable
		}
		if err := s.applySubscriptionCashRefundTx(ctx, order.UserID, *order.SubscriptionGroupID, order.SubscriptionDays); err != nil {
			return nil, err
		}
		record.SubscriptionDays = order.SubscriptionDays
	default:
		return nil, domain.ErrRefundOrderTypeUnsupported
	}

	created, inserted, createErr := s.repo.CreateRefundRecordIfAbsent(ctx, record)
	if createErr != nil {
		return nil, createErr
	}
	if !inserted {
		return nil, domain.ErrRefundAlreadyCompleted
	}
	if markErr := s.repo.MarkPaymentOrderCashRefunded(
		ctx,
		order.ID,
		refundAmount,
		input.Reason,
		now,
	); markErr != nil {
		return nil, markErr
	}
	auditDetail, marshalErr := json.Marshal(map[string]any{
		"mode":             "cash",
		"refundRecordID":   created.ID,
		"refundAmount":     domain.FormatFinanceAmount(created.RefundAmount),
		"paidAmount":       domain.FormatFinanceAmount(created.PaidAmount),
		"bonusAmount":      domain.FormatFinanceAmount(created.BonusAmount),
		"subscriptionDays": created.SubscriptionDays,
		"reason":           input.Reason,
	})
	if marshalErr != nil {
		return nil, marshalErr
	}
	if auditErr := s.repo.WritePaymentRefundAudit(
		ctx,
		order.ID,
		"CASH_REFUND_SUCCESS",
		fmt.Sprintf("admin:%d", operatorID),
		string(auditDetail),
	); auditErr != nil {
		return nil, auditErr
	}
	if s.payment != nil && s.payment.affiliateService != nil {
		baseAmount := cashRefundAffiliateBase(order)
		if baseAmount.GreaterThan(decimal.Zero) {
			if _, reverseErr := s.payment.affiliateService.ReverseRebateForOrderRefund(
				ctx,
				order.ID,
				refundAmount.InexactFloat64(),
				baseAmount.InexactFloat64(),
				operatorID,
			); reverseErr != nil {
				return nil, fmt.Errorf("reverse affiliate rebate for cash refund: %w", reverseErr)
			}
		}
	}
	return created, nil
}

func (s *RefundCenterService) CashRefundManualCredit(
	ctx context.Context,
	operatorID int64,
	creditID int64,
	request domain.CashRefundRequest,
) (*domain.RefundRecord, error) {
	if operatorID <= 0 {
		return nil, infraerrors.Unauthorized("UNAUTHORIZED", "administrator authentication required")
	}
	if err := domain.ValidateRefundSourceID(creditID); err != nil {
		return nil, err
	}
	input, err := domain.ParseCashRefundRequest(request)
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, ErrRefundServiceUnavailable
	}
	var result *domain.RefundRecord
	err = s.repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		record, refundErr := s.cashRefundManualCreditTx(txCtx, operatorID, creditID, input, nil, nil)
		if refundErr != nil {
			return refundErr
		}
		result = record
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateCashRefundCaches(ctx, result.UserID)
	return result, nil
}

func (s *RefundCenterService) cashRefundManualCreditTx(
	ctx context.Context,
	operatorID int64,
	creditID int64,
	input domain.CashRefundInput,
	batchID *int64,
	batchItemID *int64,
) (*domain.RefundRecord, error) {
	if s.finance == nil {
		return nil, ErrRefundServiceUnavailable
	}
	existing, err := s.repo.GetRefundRecordBySource(ctx, domain.RefundSourceTypeManualCredit, creditID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, domain.ErrRefundAlreadyCompleted
	}
	var created *domain.RefundRecord
	hook := func(
		hookCtx context.Context,
		record *domain.ManualCreditRecord,
		reversal *domain.ManualCreditReversal,
		_ *domain.FinanceUserWallet,
	) error {
		refundAmount := record.PaidAmount.Add(record.BonusAmount)
		inserted, ok, insertErr := s.repo.CreateRefundRecordIfAbsent(hookCtx, &domain.RefundRecord{
			SourceType:              domain.RefundSourceTypeManualCredit,
			SourceID:                record.ID,
			UserID:                  record.UserID,
			OperatorID:              operatorID,
			BatchID:                 batchID,
			BatchItemID:             batchItemID,
			RefundAmount:            refundAmount,
			PaidAmount:              record.PaidAmount,
			BonusAmount:             record.BonusAmount,
			Currency:                "USD",
			Reason:                  input.Reason,
			ExternalRefundCompleted: true,
			CreatedAt:               reversal.CreatedAt,
		})
		if insertErr != nil {
			return insertErr
		}
		if !ok {
			return domain.ErrRefundAlreadyCompleted
		}
		created = inserted
		return nil
	}
	_, reverseErr := s.finance.reverseManualCreditWithHook(ctx, operatorID, creditID, input.Reason, hook)
	if reverseErr != nil {
		if errors.Is(reverseErr, ErrManualCreditAlreadyReversed) {
			return nil, domain.ErrRefundAlreadyCompleted
		}
		if errors.Is(reverseErr, ErrInsufficientBalanceForReversal) {
			return nil, domain.ErrRefundInsufficientBalance
		}
		return nil, reverseErr
	}
	if created == nil {
		return nil, ErrRefundServiceUnavailable
	}
	return created, nil
}

func (s *RefundCenterService) applySubscriptionCashRefundTx(
	ctx context.Context,
	userID int64,
	groupID int64,
	days int,
) error {
	if s.payment == nil || s.payment.subscriptionSvc == nil {
		return domain.ErrRefundSubscriptionUnavailable
	}
	sub, err := s.repo.LockActiveSubscriptionForRefund(ctx, userID, groupID)
	if err != nil {
		if errors.Is(err, ErrSubscriptionNotFound) {
			return domain.ErrRefundSubscriptionUnavailable
		}
		return err
	}
	_, adjustErr := s.payment.subscriptionSvc.ExtendSubscription(ctx, sub.ID, -days)
	if adjustErr == nil {
		return nil
	}
	if errors.Is(adjustErr, ErrAdjustWouldExpire) {
		return s.payment.subscriptionSvc.RevokeSubscription(ctx, sub.ID)
	}
	return adjustErr
}

func (s *RefundCenterService) invalidateCashRefundCaches(ctx context.Context, userID int64) {
	if userID <= 0 {
		return
	}
	if s.finance != nil {
		s.finance.invalidateFinanceUserCache(ctx, userID)
	}
	if s.payment != nil {
		s.payment.invalidateRefundBalanceCache(ctx, userID)
	}
}

type refundEligibility struct {
	RefundState         string
	OnlineEligible      bool
	CashEligible        bool
	OnlineBlockedReason string
	CashBlockedReason   string
}

func (s *RefundCenterService) enrichQueueItem(ctx context.Context, item *domain.RefundQueueItem) {
	if item == nil {
		return
	}
	eligibility := s.evaluateRefundEligibility(ctx, item.SourceType, item.SourceID, item.SourceStatus)
	item.RefundState = eligibility.RefundState
	item.OnlineEligible = eligibility.OnlineEligible
	item.CashEligible = eligibility.CashEligible
	item.OnlineBlockedReason = eligibility.OnlineBlockedReason
	item.CashBlockedReason = eligibility.CashBlockedReason
}

func (s *RefundCenterService) evaluateRefundEligibility(
	ctx context.Context,
	sourceType string,
	sourceID int64,
	sourceStatus string,
) refundEligibility {
	result := refundEligibility{
		RefundState: domain.RefundStateForSource(sourceType, sourceStatus),
	}
	switch result.RefundState {
	case domain.RefundStateRefunded:
		result.OnlineBlockedReason = domain.RefundBlockedAlreadyCompleted
		result.CashBlockedReason = domain.RefundBlockedAlreadyCompleted
		return result
	case domain.RefundStateProcessing:
		result.OnlineBlockedReason = domain.RefundBlockedInProgress
		result.CashBlockedReason = domain.RefundBlockedInProgress
		return result
	case domain.RefundStateRefundable:
	default:
		result.OnlineBlockedReason = domain.RefundBlockedStatusInvalid
		result.CashBlockedReason = domain.RefundBlockedStatusInvalid
		return result
	}
	if sourceType == domain.RefundSourceTypeManualCredit {
		result.OnlineBlockedReason = domain.RefundBlockedOnlineUnsupported
		result.CashEligible = true
		return result
	}
	if sourceType != domain.RefundSourceTypePaymentOrder {
		result.OnlineBlockedReason = domain.RefundBlockedStatusInvalid
		result.CashBlockedReason = domain.RefundBlockedStatusInvalid
		return result
	}
	result.CashEligible = sourceStatus == OrderStatusCompleted ||
		sourceStatus == OrderStatusRefundRequested ||
		sourceStatus == OrderStatusRefundFailed
	if !result.CashEligible {
		result.CashBlockedReason = domain.RefundBlockedStatusInvalid
	}
	if s.payment == nil {
		result.OnlineBlockedReason = domain.RefundBlockedProviderUnavailable
		return result
	}
	eligible, reason, err := s.payment.CheckOnlineRefundEligibility(ctx, sourceID)
	if err != nil {
		result.OnlineBlockedReason = domain.RefundBlockedProviderUnavailable
		return result
	}
	result.OnlineEligible = eligible
	result.OnlineBlockedReason = reason
	return result
}

func validateCashRefundOrderStatus(status string) error {
	switch status {
	case OrderStatusCompleted, OrderStatusRefundRequested, OrderStatusRefundFailed:
		return nil
	case OrderStatusRefunded, OrderStatusPartiallyRefunded:
		return domain.ErrRefundAlreadyCompleted
	case OrderStatusRefunding, OrderStatusRefundPending:
		return domain.ErrRefundInProgress
	default:
		return domain.ErrRefundSourceStatusInvalid
	}
}

func normalizeRefundCurrency(currency string) string {
	if currency == "" {
		return "USD"
	}
	return currency
}

func cashRefundAffiliateBase(order *domain.RefundPaymentOrder) decimal.Decimal {
	if order == nil {
		return decimal.Zero
	}
	if order.OrderType == payment.OrderTypeSubscription {
		return order.Amount.Round(8)
	}
	base := order.Amount.Sub(order.BonusAmount).Round(8)
	if base.IsNegative() {
		return decimal.Zero
	}
	return base
}
