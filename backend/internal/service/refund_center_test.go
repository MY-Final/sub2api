package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestRefundCenterEnrichQueueItem(t *testing.T) {
	service := &RefundCenterService{}

	t.Run("manual credit is cash refundable only", func(t *testing.T) {
		item := domain.RefundQueueItem{
			SourceType:   domain.RefundSourceTypeManualCredit,
			SourceStatus: domain.ManualCreditStatusCompleted,
		}
		service.enrichQueueItem(context.Background(), &item)
		require.Equal(t, domain.RefundStateRefundable, item.RefundState)
		require.False(t, item.OnlineEligible)
		require.True(t, item.CashEligible)
		require.Equal(t, domain.RefundBlockedOnlineUnsupported, item.OnlineBlockedReason)
		require.Empty(t, item.CashBlockedReason)
	})

	t.Run("reversed manual credit is closed", func(t *testing.T) {
		item := domain.RefundQueueItem{
			SourceType:   domain.RefundSourceTypeManualCredit,
			SourceStatus: domain.ManualCreditStatusReversed,
		}
		service.enrichQueueItem(context.Background(), &item)
		require.Equal(t, domain.RefundStateRefunded, item.RefundState)
		require.False(t, item.CashEligible)
		require.Equal(t, domain.RefundBlockedAlreadyCompleted, item.CashBlockedReason)
	})

	t.Run("refunding order is processing", func(t *testing.T) {
		item := domain.RefundQueueItem{
			SourceType:   domain.RefundSourceTypePaymentOrder,
			SourceStatus: OrderStatusRefunding,
		}
		service.enrichQueueItem(context.Background(), &item)
		require.Equal(t, domain.RefundStateProcessing, item.RefundState)
		require.False(t, item.CashEligible)
		require.False(t, item.OnlineEligible)
		require.Equal(t, domain.RefundBlockedInProgress, item.CashBlockedReason)
	})

	t.Run("failed gateway refund remains cash refundable", func(t *testing.T) {
		item := domain.RefundQueueItem{
			SourceType:   domain.RefundSourceTypePaymentOrder,
			SourceStatus: OrderStatusRefundFailed,
		}
		service.enrichQueueItem(context.Background(), &item)
		require.Equal(t, domain.RefundStateRefundable, item.RefundState)
		require.True(t, item.CashEligible)
		require.False(t, item.OnlineEligible)
		require.Equal(t, domain.RefundBlockedProviderUnavailable, item.OnlineBlockedReason)
	})
}
