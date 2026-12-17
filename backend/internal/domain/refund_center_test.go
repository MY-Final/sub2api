package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRefundStateForSource(t *testing.T) {
	tests := []struct {
		name       string
		sourceType string
		status     string
		want       string
	}{
		{name: "manual credit completed", sourceType: RefundSourceTypeManualCredit, status: ManualCreditStatusCompleted, want: RefundStateRefundable},
		{name: "manual credit reversed", sourceType: RefundSourceTypeManualCredit, status: ManualCreditStatusReversed, want: RefundStateRefunded},
		{name: "order completed", sourceType: RefundSourceTypePaymentOrder, status: "COMPLETED", want: RefundStateRefundable},
		{name: "order refund requested", sourceType: RefundSourceTypePaymentOrder, status: "REFUND_REQUESTED", want: RefundStateRefundable},
		{name: "order refund failed", sourceType: RefundSourceTypePaymentOrder, status: "REFUND_FAILED", want: RefundStateRefundable},
		{name: "order refunding", sourceType: RefundSourceTypePaymentOrder, status: "REFUNDING", want: RefundStateProcessing},
		{name: "order refund pending", sourceType: RefundSourceTypePaymentOrder, status: "REFUND_PENDING", want: RefundStateProcessing},
		{name: "order refunded", sourceType: RefundSourceTypePaymentOrder, status: "REFUNDED", want: RefundStateRefunded},
		{name: "order partially refunded", sourceType: RefundSourceTypePaymentOrder, status: "PARTIALLY_REFUNDED", want: RefundStateRefunded},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, RefundStateForSource(tt.sourceType, tt.status))
		})
	}
}

func TestValidateRefundQueueFilter(t *testing.T) {
	startAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	endAt := startAt.Add(24 * time.Hour)
	userID := int64(7)

	filter, err := ValidateRefundQueueFilter(RefundQueueFilter{
		Page:       2,
		PageSize:   50,
		UserID:     &userID,
		SourceType: "all",
		Status:     "",
		StartAt:    &startAt,
		EndAt:      &endAt,
	})
	require.NoError(t, err)
	require.Equal(t, "", filter.SourceType)
	require.Equal(t, RefundQueueStatusUnrefunded, filter.Status)

	_, err = ValidateRefundQueueFilter(RefundQueueFilter{Page: 1, PageSize: 201})
	require.ErrorIs(t, err, ErrRefundPageSizeInvalid)

	_, err = ValidateRefundQueueFilter(RefundQueueFilter{
		Page:     1,
		PageSize: 20,
		StartAt:  &endAt,
		EndAt:    &startAt,
	})
	require.ErrorIs(t, err, ErrRefundTimeRangeInvalid)
}

func TestParseCashRefundRequest(t *testing.T) {
	input, err := ParseCashRefundRequest(CashRefundRequest{
		Reason:                  "  offline bank transfer  ",
		ExternalRefundCompleted: true,
	})
	require.NoError(t, err)
	require.Equal(t, "offline bank transfer", input.Reason)

	_, err = ParseCashRefundRequest(CashRefundRequest{Reason: "refund"})
	require.ErrorIs(t, err, ErrRefundExternalConfirmationRequired)

	_, err = ParseCashRefundRequest(CashRefundRequest{
		Reason:                  "   ",
		ExternalRefundCompleted: true,
	})
	require.ErrorIs(t, err, ErrRefundReasonInvalid)
}
