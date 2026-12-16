package domain

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestParseFinanceAmount(t *testing.T) {
	valid := []struct {
		name string
		raw  string
		want string
	}{
		{name: "zero", raw: "0", want: "0.00000000"},
		{name: "integer", raw: "10", want: "10.00000000"},
		{name: "fixed scale", raw: "10.25000000", want: "10.25000000"},
		{name: "leading zeros", raw: "00010.25000001", want: "10.25000001"},
		{name: "trimmed", raw: " 1.5 ", want: "1.50000000"},
		{name: "max", raw: "999999999999.99999999", want: "999999999999.99999999"},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseFinanceAmount(tc.raw)
			require.NoError(t, err)
			require.Equal(t, tc.want, FormatFinanceAmount(got))
		})
	}

	invalid := []struct {
		name   string
		raw    string
		reason string
	}{
		{name: "empty", raw: "", reason: ErrFinanceAmountInvalid.Reason},
		{name: "whitespace", raw: "   ", reason: ErrFinanceAmountInvalid.Reason},
		{name: "non numeric", raw: "abc", reason: ErrFinanceAmountInvalid.Reason},
		{name: "negative", raw: "-1", reason: ErrFinanceAmountInvalid.Reason},
		{name: "plus sign", raw: "+1", reason: ErrFinanceAmountInvalid.Reason},
		{name: "scientific", raw: "1e3", reason: ErrFinanceAmountInvalid.Reason},
		{name: "missing integer", raw: ".5", reason: ErrFinanceAmountInvalid.Reason},
		{name: "missing fraction", raw: "1.", reason: ErrFinanceAmountInvalid.Reason},
		{name: "too many decimals", raw: "1.123456789", reason: ErrFinanceAmountInvalid.Reason},
		{name: "multiple dots", raw: "1.2.3", reason: ErrFinanceAmountInvalid.Reason},
		{name: "thousand separator", raw: "1,000", reason: ErrFinanceAmountInvalid.Reason},
		{name: "not a number", raw: "NaN", reason: ErrFinanceAmountInvalid.Reason},
		{name: "integer overflow", raw: "1000000000000", reason: ErrFinanceAmountOutOfRange.Reason},
		{name: "decimal overflow", raw: "1000000000000.0", reason: ErrFinanceAmountOutOfRange.Reason},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseFinanceAmount(tc.raw)
			require.Error(t, err)
			require.Equal(t, tc.reason, infraerrors.Reason(err))
		})
	}
}

func TestFormatFinanceAmount(t *testing.T) {
	require.Equal(t, "0.00000000", FormatFinanceAmount(decimal.Zero))
	require.Equal(t, "10.25000000", FormatFinanceAmount(decimal.RequireFromString("10.25")))
	require.Equal(t, "-2.00000000", FormatFinanceAmount(decimal.RequireFromString("-2")))
	require.Equal(t, "0.00000001", FormatFinanceAmount(decimal.RequireFromString("0.00000001")))
	require.Equal(t, "999999999999.99999999", FormatFinanceAmount(MaxFinanceAmount()))
}

func TestParseManualCreditRequest(t *testing.T) {
	t.Run("paid only trims text", func(t *testing.T) {
		input, err := ParseManualCreditRequest(ManualCreditRequest{
			UserID:     2,
			PaidAmount: "10.5",
			Reason:     "  线下转账  ",
			Reference:  " BANK-001 ",
			Remark:     " 备注 ",
		})
		require.NoError(t, err)
		require.Equal(t, int64(2), input.UserID)
		require.Equal(t, "10.50000000", FormatFinanceAmount(input.PaidAmount))
		require.Equal(t, "0.00000000", FormatFinanceAmount(input.BonusAmount))
		require.Equal(t, "线下转账", input.Reason)
		require.Equal(t, "BANK-001", input.Reference)
		require.Equal(t, "备注", input.Remark)
	})

	t.Run("bonus only", func(t *testing.T) {
		input, err := ParseManualCreditRequest(ManualCreditRequest{
			UserID:      2,
			BonusAmount: "0.00000001",
			Reason:      "活动赠送",
		})
		require.NoError(t, err)
		require.Equal(t, "0.00000000", FormatFinanceAmount(input.PaidAmount))
		require.Equal(t, "0.00000001", FormatFinanceAmount(input.BonusAmount))
	})

	t.Run("accepts 500 character reason", func(t *testing.T) {
		reason := strings.Repeat("充", ManualCreditReasonMaxLen)
		input, err := ParseManualCreditRequest(ManualCreditRequest{
			UserID:     2,
			PaidAmount: "1",
			Reason:     reason,
		})
		require.NoError(t, err)
		require.Equal(t, reason, input.Reason)
	})

	tests := []struct {
		name   string
		req    ManualCreditRequest
		reason string
	}{
		{
			name:   "zero amounts",
			req:    ManualCreditRequest{UserID: 2, Reason: "r"},
			reason: ErrFinanceAmountZero.Reason,
		},
		{
			name:   "both explicit zero",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "0", BonusAmount: "0.00000000", Reason: "r"},
			reason: ErrFinanceAmountZero.Reason,
		},
		{
			name:   "negative amount",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "-1", Reason: "r"},
			reason: ErrFinanceAmountInvalid.Reason,
		},
		{
			name:   "too precise amount",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "0.000000001", Reason: "r"},
			reason: ErrFinanceAmountInvalid.Reason,
		},
		{
			name:   "sum exceeds maximum",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "999999999999.99999999", BonusAmount: "0.00000001", Reason: "r"},
			reason: ErrFinanceAmountOutOfRange.Reason,
		},
		{
			name:   "invalid user",
			req:    ManualCreditRequest{UserID: 0, PaidAmount: "1", Reason: "r"},
			reason: ErrFinanceUserIDInvalid.Reason,
		},
		{
			name:   "missing reason",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "1", Reason: "   "},
			reason: ErrFinanceReasonInvalid.Reason,
		},
		{
			name:   "reason too long",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "1", Reason: strings.Repeat("充", ManualCreditReasonMaxLen+1)},
			reason: ErrFinanceReasonInvalid.Reason,
		},
		{
			name:   "reference too long",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "1", Reason: "r", Reference: strings.Repeat("x", ManualCreditReferenceMaxLen+1)},
			reason: ErrFinanceReferenceInvalid.Reason,
		},
		{
			name:   "remark too long",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "1", Reason: "r", Remark: strings.Repeat("x", ManualCreditRemarkMaxLen+1)},
			reason: ErrFinanceRemarkInvalid.Reason,
		},
		{
			name:   "nul in reason",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "1", Reason: "r\x00x"},
			reason: ErrFinanceInputInvalid.Reason,
		},
		{
			name:   "nul in reference",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "1", Reason: "r", Reference: "r\x00x"},
			reason: ErrFinanceInputInvalid.Reason,
		},
		{
			name:   "nul in remark",
			req:    ManualCreditRequest{UserID: 2, PaidAmount: "1", Reason: "r", Remark: "r\x00x"},
			reason: ErrFinanceInputInvalid.Reason,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseManualCreditRequest(tc.req)
			require.Error(t, err)
			require.Equal(t, tc.reason, infraerrors.Reason(err))
		})
	}
}

func TestParseFinanceReversalReason(t *testing.T) {
	reason, err := ParseFinanceReversalReason("  冲正原因  ")
	require.NoError(t, err)
	require.Equal(t, "冲正原因", reason)

	_, err = ParseFinanceReversalReason("  ")
	require.Error(t, err)
	require.Equal(t, ErrFinanceReasonInvalid.Reason, infraerrors.Reason(err))

	_, err = ParseFinanceReversalReason(strings.Repeat("冲", ManualCreditReasonMaxLen+1))
	require.Error(t, err)
	require.Equal(t, ErrFinanceReasonInvalid.Reason, infraerrors.Reason(err))

	_, err = ParseFinanceReversalReason("bad\x00reason")
	require.Error(t, err)
	require.Equal(t, ErrFinanceInputInvalid.Reason, infraerrors.Reason(err))
}

func TestValidateFinanceListFilter(t *testing.T) {
	start := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	userID := int64(3)
	operatorID := int64(4)

	filter, err := ValidateFinanceListFilter(FinanceListFilter{
		Page:       1,
		PageSize:   20,
		UserID:     &userID,
		OperatorID: &operatorID,
		StartAt:    &start,
		EndAt:      &end,
		Keyword:    "  bank-001  ",
		Status:     " reversed ",
	})
	require.NoError(t, err)
	require.Equal(t, "bank-001", filter.Keyword)
	require.Equal(t, ManualCreditStatusReversed, filter.Status)

	tests := []struct {
		name   string
		filter FinanceListFilter
		reason string
	}{
		{name: "page zero", filter: FinanceListFilter{Page: 0, PageSize: 20}, reason: ErrFinancePageInvalid.Reason},
		{name: "page size zero", filter: FinanceListFilter{Page: 1, PageSize: 0}, reason: ErrFinancePageSizeInvalid.Reason},
		{name: "page size too large", filter: FinanceListFilter{Page: 1, PageSize: FinanceMaxPageSize + 1}, reason: ErrFinancePageSizeInvalid.Reason},
		{name: "invalid status", filter: FinanceListFilter{Page: 1, PageSize: 20, Status: "pending"}, reason: ErrFinanceStatusInvalid.Reason},
		{name: "invalid user", filter: FinanceListFilter{Page: 1, PageSize: 20, UserID: ptrInt64(0)}, reason: ErrFinanceUserIDInvalid.Reason},
		{name: "invalid operator", filter: FinanceListFilter{Page: 1, PageSize: 20, OperatorID: ptrInt64(-1)}, reason: ErrFinanceOperatorIDInvalid.Reason},
		{name: "start after end", filter: FinanceListFilter{Page: 1, PageSize: 20, StartAt: &end, EndAt: &start}, reason: ErrFinanceTimeRangeInvalid.Reason},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateFinanceListFilter(tc.filter)
			require.Error(t, err)
			require.Equal(t, tc.reason, infraerrors.Reason(err))
		})
	}
}

func TestGuardCSVFormula(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "", want: ""},
		{input: "normal", want: "normal"},
		{input: "=1+1", want: "'=1+1"},
		{input: "+SUM(A1)", want: "'+SUM(A1)"},
		{input: "-2", want: "'-2"},
		{input: "@cmd", want: "'@cmd"},
		{input: "   =1", want: "'   =1"},
		{input: "\t+SUM(A1)", want: "'\t+SUM(A1)"},
		{input: "文本=1", want: "文本=1"},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			require.Equal(t, tc.want, GuardCSVFormula(tc.input))
		})
	}
}

func TestBuildManualCreditCSV(t *testing.T) {
	createdAt := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	reversedAt := createdAt.Add(time.Hour)
	reversalOperatorID := int64(9)
	records := []ManualCredit{
		{
			ID:               1,
			UserID:           2,
			UserEmail:        "=user@example.com",
			UserUsername:     "  +user",
			PaidAmount:       decimal.RequireFromString("10"),
			BonusAmount:      decimal.RequireFromString("2.5"),
			Reason:           "=HYPERLINK(\"http://example.com\",\"充值\")",
			Reference:        "BANK,001",
			Remark:           "第一行\n\"第二行\"",
			OperatorID:       1,
			OperatorUsername: "admin",
			Status:           ManualCreditStatusCompleted,
			CreatedAt:        createdAt,
		},
		{
			ID:                       2,
			UserID:                   3,
			UserEmail:                "user@example.com",
			UserUsername:             "user",
			PaidAmount:               decimal.RequireFromString("20"),
			BonusAmount:              decimal.RequireFromString("0"),
			Reason:                   "线下转账",
			Reference:                "BANK-002",
			Remark:                   "",
			OperatorID:               1,
			OperatorUsername:         "admin",
			Status:                   ManualCreditStatusReversed,
			CreatedAt:                createdAt,
			ReversedAt:               &reversedAt,
			ReversalReason:           "@冲正",
			ReversalOperatorID:       &reversalOperatorID,
			ReversalOperatorUsername: "-operator",
		},
	}

	data, err := BuildManualCreditCSV(records)
	require.NoError(t, err)
	require.True(t, bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}))
	require.True(t, bytes.Contains(data, []byte("\r\n")))

	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	require.NoError(t, err)
	require.Len(t, rows, 3)
	require.Equal(t, ManualCreditCSVHeader, rows[0])
	require.Len(t, rows[1], len(ManualCreditCSVHeader))
	require.Len(t, rows[2], len(ManualCreditCSVHeader))

	first := rows[1]
	require.Equal(t, "1", first[0])
	require.Equal(t, "2", first[1])
	require.Equal(t, "'  +user", first[2])
	require.Equal(t, "'=user@example.com", first[3])
	require.Equal(t, "10.00000000", first[4])
	require.Equal(t, "2.50000000", first[5])
	require.Equal(t, "12.50000000", first[6])
	require.Equal(t, "'=HYPERLINK(\"http://example.com\",\"充值\")", first[7])
	require.Equal(t, "BANK,001", first[8])
	require.Equal(t, "第一行\n\"第二行\"", first[9])
	require.Equal(t, "1", first[10])
	require.Equal(t, "admin", first[11])
	require.Equal(t, "2026-12-16T00:00:00Z", first[12])
	require.Equal(t, ManualCreditStatusCompleted, first[13])
	require.Equal(t, "", first[14])
	require.Equal(t, "", first[15])
	require.Equal(t, "", first[16])
	require.Equal(t, "", first[17])

	second := rows[2]
	require.Equal(t, "2", second[0])
	require.Equal(t, "20.00000000", second[4])
	require.Equal(t, "0.00000000", second[5])
	require.Equal(t, "20.00000000", second[6])
	require.Equal(t, ManualCreditStatusReversed, second[13])
	require.Equal(t, "2026-12-16T01:00:00Z", second[14])
	require.Equal(t, "'@冲正", second[15])
	require.Equal(t, "9", second[16])
	require.Equal(t, "'-operator", second[17])
}

func TestBuildManualCreditCSVEmpty(t *testing.T) {
	data, err := BuildManualCreditCSV(nil)
	require.NoError(t, err)
	require.True(t, bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}))

	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})))
	rows, err := reader.ReadAll()
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, ManualCreditCSVHeader, rows[0])
}

func TestManualCreditExportFilename(t *testing.T) {
	zone := time.FixedZone("UTC+8", 8*60*60)
	now := time.Date(2026, 12, 16, 23, 59, 59, 0, zone)
	require.Equal(t, "manual-credits-20261216-155959.csv", ManualCreditExportFilename(now))
}

func ptrInt64(value int64) *int64 {
	return &value
}
