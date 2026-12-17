package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseRefundBatchCreateRequest(t *testing.T) {
	input, err := ParseRefundBatchCreateRequest(RefundBatchCreateRequest{
		Reason:                  "  bulk offline refunds  ",
		ExternalRefundCompleted: true,
		Items: []RefundBatchItemKey{
			{SourceType: RefundSourceTypePaymentOrder, SourceID: 1},
			{SourceType: RefundSourceTypePaymentOrder, SourceID: 1},
			{SourceType: RefundSourceTypeManualCredit, SourceID: 2},
		},
	})
	require.NoError(t, err)
	require.Equal(t, "bulk offline refunds", input.Reason)
	require.Equal(t, []RefundBatchItemKey{
		{SourceType: RefundSourceTypePaymentOrder, SourceID: 1},
		{SourceType: RefundSourceTypeManualCredit, SourceID: 2},
	}, input.Items)

	_, err = ParseRefundBatchCreateRequest(RefundBatchCreateRequest{
		Reason: "refund",
		Items:  []RefundBatchItemKey{{SourceType: RefundSourceTypePaymentOrder, SourceID: 1}},
	})
	require.ErrorIs(t, err, ErrRefundExternalConfirmationRequired)

	_, err = ParseRefundBatchCreateRequest(RefundBatchCreateRequest{
		Reason:                  "refund",
		ExternalRefundCompleted: true,
		Items:                   []RefundBatchItemKey{{SourceType: "unknown", SourceID: 1}},
	})
	require.ErrorIs(t, err, ErrRefundSourceTypeInvalid)

	_, err = ParseRefundBatchCreateRequest(RefundBatchCreateRequest{
		Reason:                  "refund",
		ExternalRefundCompleted: true,
	})
	require.ErrorIs(t, err, ErrRefundBatchItemsInvalid)
}

func TestValidateRefundBatchFilter(t *testing.T) {
	filter, err := ValidateRefundBatchFilter(RefundBatchFilter{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.Equal(t, RefundBatchStatusAll, filter.Status)

	_, err = ValidateRefundBatchFilter(RefundBatchFilter{Page: 1, PageSize: 20, Status: "invalid"})
	require.ErrorIs(t, err, ErrRefundBatchStatusInvalid)

	_, err = ValidateRefundBatchFilter(RefundBatchFilter{Page: 2, PageSize: 101})
	require.ErrorIs(t, err, ErrRefundBatchPageSizeInvalid)
}
