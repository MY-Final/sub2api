package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestManualCreditDTOJSON(t *testing.T) {
	createdAt := time.Date(2026, 12, 16, 8, 0, 0, 0, time.FixedZone("UTC+8", 8*3600))
	reversedAt := createdAt.Add(time.Hour)
	reversalOperatorID := int64(9)
	record := domain.ManualCredit{
		ID:                       1,
		UserID:                   2,
		UserEmail:                "user@example.com",
		UserUsername:             "user",
		PaidAmount:               decimal.RequireFromString("10"),
		BonusAmount:              decimal.RequireFromString("2"),
		Reason:                   "线下转账",
		Reference:                "BANK-001",
		Remark:                   "",
		IdempotencyKey:           "manual-001",
		OperatorID:               1,
		OperatorUsername:         "admin",
		Status:                   domain.ManualCreditStatusCompleted,
		CreatedAt:                createdAt,
		ReversalReason:           "",
		ReversalOperatorUsername: "",
	}
	converted := ManualCreditFromDomain(&record)
	require.NotNil(t, converted)
	require.Equal(t, createdAt.UTC(), converted.CreatedAt)
	payload, err := json.Marshal(converted)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"id": 1,
		"user_id": 2,
		"user_email": "user@example.com",
		"user_username": "user",
		"paid_amount": "10.00000000",
		"bonus_amount": "2.00000000",
		"total_amount": "12.00000000",
		"reason": "线下转账",
		"reference": "BANK-001",
		"remark": "",
		"idempotency_key": "manual-001",
		"operator_id": 1,
		"operator_username": "admin",
		"status": "completed",
		"created_at": "2026-12-16T00:00:00Z",
		"reversed_at": null,
		"reversal_reason": "",
		"reversal_operator_id": null,
		"reversal_operator_username": ""
	}`, string(payload))

	record.Status = domain.ManualCreditStatusReversed
	record.ReversedAt = &reversedAt
	record.ReversalReason = "操作错误"
	record.ReversalOperatorID = &reversalOperatorID
	record.ReversalOperatorUsername = "reverter"
	payload, err = json.Marshal(ManualCreditFromDomain(&record))
	require.NoError(t, err)
	require.JSONEq(t, `{
		"id": 1,
		"user_id": 2,
		"user_email": "user@example.com",
		"user_username": "user",
		"paid_amount": "10.00000000",
		"bonus_amount": "2.00000000",
		"total_amount": "12.00000000",
		"reason": "线下转账",
		"reference": "BANK-001",
		"remark": "",
		"idempotency_key": "manual-001",
		"operator_id": 1,
		"operator_username": "admin",
		"status": "reversed",
		"created_at": "2026-12-16T00:00:00Z",
		"reversed_at": "2026-12-16T01:00:00Z",
		"reversal_reason": "操作错误",
		"reversal_operator_id": 9,
		"reversal_operator_username": "reverter"
	}`, string(payload))
}

func TestManualCreditListDTOJSON(t *testing.T) {
	createdAt := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	result := &domain.ManualCreditListResult{
		Items: []domain.ManualCredit{
			{
				ID:               1,
				UserID:           2,
				UserEmail:        "user@example.com",
				UserUsername:     "user",
				PaidAmount:       decimal.RequireFromString("10"),
				BonusAmount:      decimal.RequireFromString("2"),
				Reason:           "线下转账",
				Reference:        "BANK-001",
				IdempotencyKey:   "manual-001",
				OperatorID:       1,
				OperatorUsername: "admin",
				Status:           domain.ManualCreditStatusCompleted,
				CreatedAt:        createdAt,
			},
		},
		Total:    1,
		Page:     1,
		PageSize: 20,
		Pages:    1,
		Summary: domain.ManualCreditSummary{
			Count:       1,
			PaidAmount:  decimal.RequireFromString("10"),
			BonusAmount: decimal.RequireFromString("2"),
		},
	}
	payload, err := json.Marshal(ManualCreditListFromDomain(result))
	require.NoError(t, err)

	var decoded struct {
		Items    []map[string]any `json:"items"`
		Total    int64            `json:"total"`
		Page     int              `json:"page"`
		PageSize int              `json:"page_size"`
		Pages    int              `json:"pages"`
		Summary  map[string]any   `json:"summary"`
	}
	require.NoError(t, json.Unmarshal(payload, &decoded))
	require.Len(t, decoded.Items, 1)
	require.EqualValues(t, 1, decoded.Total)
	require.Equal(t, 1, decoded.Page)
	require.Equal(t, 20, decoded.PageSize)
	require.Equal(t, 1, decoded.Pages)
	require.Equal(t, map[string]any{
		"count":        float64(1),
		"paid_amount":  "10.00000000",
		"bonus_amount": "2.00000000",
		"total_amount": "12.00000000",
	}, decoded.Summary)

	emptyPayload, err := json.Marshal(ManualCreditListFromDomain(&domain.ManualCreditListResult{
		Items:    nil,
		Total:    0,
		Page:     1,
		PageSize: 20,
		Pages:    1,
	}))
	require.NoError(t, err)
	var empty struct {
		Items   json.RawMessage     `json:"items"`
		Summary ManualCreditSummary `json:"summary"`
	}
	require.NoError(t, json.Unmarshal(emptyPayload, &empty))
	require.JSONEq(t, `[]`, string(empty.Items))
	require.Equal(t, "0.00000000", empty.Summary.PaidAmount)
	require.Equal(t, "0.00000000", empty.Summary.BonusAmount)
	require.Equal(t, "0.00000000", empty.Summary.TotalAmount)
}

func TestManualCreditDetailDTOJSON(t *testing.T) {
	createdAt := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	reversalID := int64(5)
	detail := &domain.ManualCreditDetail{
		Record: domain.ManualCredit{
			ID:               4,
			UserID:           2,
			PaidAmount:       decimal.RequireFromString("10"),
			BonusAmount:      decimal.RequireFromString("2"),
			Reason:           "线下转账",
			IdempotencyKey:   "manual-004",
			OperatorID:       1,
			OperatorUsername: "admin",
			Status:           domain.ManualCreditStatusReversed,
			CreatedAt:        createdAt,
		},
		Before: domain.BalanceSnapshot{
			Balance:      decimal.RequireFromString("7"),
			PaidBalance:  decimal.RequireFromString("5"),
			BonusBalance: decimal.RequireFromString("2"),
		},
		After: domain.BalanceSnapshot{
			Balance:      decimal.RequireFromString("19"),
			PaidBalance:  decimal.RequireFromString("15"),
			BonusBalance: decimal.RequireFromString("4"),
		},
		Operations: []domain.FinancialOperation{
			{
				ID:               1,
				OperationType:    domain.FinancialOperationTypeManualCredit,
				OperatorID:       1,
				OperatorUsername: "admin",
				TargetUserID:     2,
				ManualCreditID:   4,
				PaidDelta:        decimal.RequireFromString("10"),
				BonusDelta:       decimal.RequireFromString("2"),
				PaidBefore:       decimal.RequireFromString("5"),
				BonusBefore:      decimal.RequireFromString("2"),
				PaidAfter:        decimal.RequireFromString("15"),
				BonusAfter:       decimal.RequireFromString("4"),
				Reason:           "线下转账",
				CreatedAt:        createdAt,
			},
			{
				ID:               2,
				OperationType:    domain.FinancialOperationTypeManualCreditReverse,
				OperatorID:       8,
				OperatorUsername: "reverter",
				TargetUserID:     2,
				ManualCreditID:   4,
				ReversalID:       &reversalID,
				PaidDelta:        decimal.RequireFromString("-10"),
				BonusDelta:       decimal.RequireFromString("-2"),
				PaidBefore:       decimal.RequireFromString("15"),
				BonusBefore:      decimal.RequireFromString("4"),
				PaidAfter:        decimal.RequireFromString("5"),
				BonusAfter:       decimal.RequireFromString("2"),
				Reason:           "冲正",
				CreatedAt:        createdAt.Add(time.Minute),
			},
		},
	}
	payload, err := json.Marshal(ManualCreditDetailFromDomain(detail))
	require.NoError(t, err)

	var decoded struct {
		Record     map[string]any    `json:"record"`
		Before     map[string]string `json:"before"`
		After      map[string]string `json:"after"`
		Operations []map[string]any  `json:"operations"`
	}
	require.NoError(t, json.Unmarshal(payload, &decoded))
	require.Equal(t, map[string]string{
		"balance":       "7.00000000",
		"paid_balance":  "5.00000000",
		"bonus_balance": "2.00000000",
	}, decoded.Before)
	require.Equal(t, map[string]string{
		"balance":       "19.00000000",
		"paid_balance":  "15.00000000",
		"bonus_balance": "4.00000000",
	}, decoded.After)
	require.Len(t, decoded.Operations, 2)
	first := decoded.Operations[0]
	require.Equal(t, "manual_credit", first["operation_type"])
	require.Nil(t, first["reversal_id"])
	require.Equal(t, "10.00000000", first["paid_delta"])
	require.Equal(t, "2.00000000", first["bonus_delta"])
	require.Equal(t, "2026-12-16T00:00:00Z", first["created_at"])
	second := decoded.Operations[1]
	require.Equal(t, "manual_credit_reversal", second["operation_type"])
	require.EqualValues(t, 5, second["reversal_id"])
	require.Equal(t, "-10.00000000", second["paid_delta"])
	require.Equal(t, "-2.00000000", second["bonus_delta"])
	require.Equal(t, "2026-12-16T00:01:00Z", second["created_at"])

	emptyOperationsPayload, err := json.Marshal(ManualCreditDetailFromDomain(&domain.ManualCreditDetail{
		Record: detail.Record,
	}))
	require.NoError(t, err)
	var emptyOperations struct {
		Operations json.RawMessage `json:"operations"`
	}
	require.NoError(t, json.Unmarshal(emptyOperationsPayload, &emptyOperations))
	require.JSONEq(t, `[]`, string(emptyOperations.Operations))
}
