package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestValidateFinanceWalletBounds(t *testing.T) {
	zero := decimal.Zero
	max := domain.MaxFinanceAmount()

	require.NoError(t, validateFinanceWalletBounds(zero, zero, zero, zero))
	require.NoError(t, validateFinanceWalletBounds(max, zero, max, max))

	err := validateFinanceWalletBounds(zero, decimal.RequireFromString("-0.00000001"), zero, zero)
	require.Equal(t, domain.ErrFinanceAmountInvalid.Reason, infraerrors.Reason(err))

	overMax := max.Add(decimal.RequireFromString("0.00000001"))
	err = validateFinanceWalletBounds(overMax, zero, zero, zero)
	require.Equal(t, domain.ErrFinanceAmountOutOfRange.Reason, infraerrors.Reason(err))
	err = validateFinanceWalletBounds(zero, zero, overMax, zero)
	require.Equal(t, domain.ErrFinanceAmountOutOfRange.Reason, infraerrors.Reason(err))
	err = validateFinanceWalletBounds(zero, zero, zero, overMax)
	require.Equal(t, domain.ErrFinanceAmountOutOfRange.Reason, infraerrors.Reason(err))
}

func TestBuildManualCreditDetail(t *testing.T) {
	record := &domain.ManualCredit{
		ID:             7,
		UserID:         11,
		PaidAmount:     decimal.RequireFromString("10"),
		BonusAmount:    decimal.RequireFromString("2.5"),
		Status:         domain.ManualCreditStatusReversed,
		CreatedAt:      time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC),
		ReversalReason: "冲正",
	}
	reversalID := int64(3)
	operations := []domain.FinancialOperation{
		{
			ID:             1,
			OperationType:  domain.FinancialOperationTypeManualCredit,
			ManualCreditID: 7,
			PaidDelta:      decimal.RequireFromString("10"),
			BonusDelta:     decimal.RequireFromString("2.5"),
			PaidBefore:     decimal.RequireFromString("20"),
			BonusBefore:    decimal.RequireFromString("5"),
			PaidAfter:      decimal.RequireFromString("30"),
			BonusAfter:     decimal.RequireFromString("7.5"),
			Reason:         "线下转账",
		},
		{
			ID:             2,
			OperationType:  domain.FinancialOperationTypeManualCreditReverse,
			ManualCreditID: 7,
			ReversalID:     &reversalID,
			PaidDelta:      decimal.RequireFromString("-10"),
			BonusDelta:     decimal.RequireFromString("-2.5"),
			PaidBefore:     decimal.RequireFromString("30"),
			BonusBefore:    decimal.RequireFromString("7.5"),
			PaidAfter:      decimal.RequireFromString("20"),
			BonusAfter:     decimal.RequireFromString("5"),
			Reason:         "冲正",
		},
	}

	detail, err := buildManualCreditDetail(record, operations)
	require.NoError(t, err)
	require.Equal(t, int64(7), detail.Record.ID)
	require.Equal(t, "25.00000000", domain.FormatFinanceAmount(detail.Before.Balance))
	require.Equal(t, "20.00000000", domain.FormatFinanceAmount(detail.Before.PaidBalance))
	require.Equal(t, "5.00000000", domain.FormatFinanceAmount(detail.Before.BonusBalance))
	require.Equal(t, "37.50000000", domain.FormatFinanceAmount(detail.After.Balance))
	require.Equal(t, "30.00000000", domain.FormatFinanceAmount(detail.After.PaidBalance))
	require.Equal(t, "7.50000000", domain.FormatFinanceAmount(detail.After.BonusBalance))
	require.Len(t, detail.Operations, 2)
	require.Equal(t, domain.FinancialOperationTypeManualCredit, detail.Operations[0].OperationType)
	require.Equal(t, domain.FinancialOperationTypeManualCreditReverse, detail.Operations[1].OperationType)
	require.NotNil(t, detail.Operations[1].ReversalID)
	require.Equal(t, reversalID, *detail.Operations[1].ReversalID)

	_, err = buildManualCreditDetail(nil, operations)
	require.ErrorIs(t, err, ErrManualCreditNotFound)

	_, err = buildManualCreditDetail(record, operations[1:])
	require.Error(t, err)

	_, err = buildManualCreditDetail(record, nil)
	require.Error(t, err)
}

func TestNormalizeRequiredFinanceIdempotencyKey(t *testing.T) {
	key, err := normalizeRequiredFinanceIdempotencyKey("  manual-001  ")
	require.NoError(t, err)
	require.Equal(t, "manual-001", key)

	for _, raw := range []string{"", "   "} {
		_, err = normalizeRequiredFinanceIdempotencyKey(raw)
		require.ErrorIs(t, err, ErrIdempotencyKeyRequired)
	}

	invalid := []string{
		"bad key",
		"line\nbreak",
		"键",
		strings.Repeat("a", 129),
	}
	for _, raw := range invalid {
		_, err = normalizeRequiredFinanceIdempotencyKey(raw)
		require.Equal(t, ErrIdempotencyKeyInvalid.Reason, infraerrors.Reason(err))
	}
}

func TestFinanceServiceValidationBeforeRepository(t *testing.T) {
	ctx := context.Background()
	service := NewFinanceService(nil)

	_, err := service.CreateManualCredit(ctx, 0, "key", domain.ManualCreditRequest{UserID: 1, PaidAmount: "1", Reason: "r"})
	require.Equal(t, int(401), infraerrors.Code(err))

	_, err = service.CreateManualCredit(ctx, 1, "  ", domain.ManualCreditRequest{UserID: 1, PaidAmount: "1", Reason: "r"})
	require.ErrorIs(t, err, ErrIdempotencyKeyRequired)

	_, err = service.CreateManualCredit(ctx, 1, "key", domain.ManualCreditRequest{UserID: 1, PaidAmount: "0", Reason: "r"})
	require.Equal(t, domain.ErrFinanceAmountZero.Reason, infraerrors.Reason(err))

	_, err = service.ReverseManualCredit(ctx, 0, 1, "reason")
	require.Equal(t, int(401), infraerrors.Code(err))

	_, err = service.ReverseManualCredit(ctx, 1, 0, "reason")
	require.ErrorIs(t, err, ErrManualCreditNotFound)

	_, err = service.ReverseManualCredit(ctx, 1, 1, " ")
	require.Equal(t, domain.ErrFinanceReasonInvalid.Reason, infraerrors.Reason(err))

	_, err = service.GetManualCreditDetail(ctx, 0)
	require.ErrorIs(t, err, ErrManualCreditNotFound)

	_, err = service.ListManualCredits(ctx, domain.FinanceListFilter{Page: 0, PageSize: 20})
	require.Equal(t, domain.ErrFinancePageInvalid.Reason, infraerrors.Reason(err))

	_, err = service.ExportManualCredits(ctx, domain.FinanceListFilter{Page: 1, PageSize: 20, Status: "invalid"})
	require.Equal(t, domain.ErrFinanceStatusInvalid.Reason, infraerrors.Reason(err))
}
