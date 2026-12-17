package service

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestSameRefundBatchItems(t *testing.T) {
	wanted := []domain.RefundBatchItemKey{
		{SourceType: domain.RefundSourceTypePaymentOrder, SourceID: 11},
		{SourceType: domain.RefundSourceTypeManualCredit, SourceID: 12},
	}
	existing := []domain.RefundBatchItem{
		{SourceType: domain.RefundSourceTypePaymentOrder, SourceID: 11},
		{SourceType: domain.RefundSourceTypeManualCredit, SourceID: 12},
	}

	require.True(t, sameRefundBatchItems(existing, wanted))
	require.False(t, sameRefundBatchItems(existing[:1], wanted))
	require.False(t, sameRefundBatchItems([]domain.RefundBatchItem{
		{SourceType: domain.RefundSourceTypeManualCredit, SourceID: 12},
		{SourceType: domain.RefundSourceTypePaymentOrder, SourceID: 11},
	}, wanted))
}

func TestRefundRecordOwnedByItem(t *testing.T) {
	batchID := int64(9)
	itemID := int64(31)
	otherItemID := int64(32)

	require.True(t, refundRecordOwnedByItem(&domain.RefundRecord{
		BatchID:     &batchID,
		BatchItemID: &itemID,
	}, batchID, itemID))
	require.False(t, refundRecordOwnedByItem(&domain.RefundRecord{
		BatchID:     &batchID,
		BatchItemID: &otherItemID,
	}, batchID, itemID))
	require.False(t, refundRecordOwnedByItem(nil, batchID, itemID))
}

func TestRefundFailureResultKeepsSnapshotAndTruncatesError(t *testing.T) {
	now := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	item := domain.RefundBatchItem{
		RefundAmount:     decimal.RequireFromString("12.00000000"),
		PaidAmount:       decimal.RequireFromString("10.00000000"),
		BonusAmount:      decimal.RequireFromString("2.00000000"),
		SubscriptionDays: 30,
	}
	err := domain.ErrRefundInsufficientBalance

	result := refundFailureResult(item, err, now)

	require.Equal(t, domain.RefundBatchItemStatusFailed, result.Status)
	require.Equal(t, "REFUND_INSUFFICIENT_BALANCE", result.ErrorCode)
	require.Equal(t, item.RefundAmount, result.RefundAmount)
	require.Equal(t, item.PaidAmount, result.PaidAmount)
	require.Equal(t, item.BonusAmount, result.BonusAmount)
	require.Equal(t, 30, result.SubscriptionDays)
	require.Equal(t, now, result.ProcessedAt)
}
