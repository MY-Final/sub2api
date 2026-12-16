package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type ManualCredit struct {
	ID                       int64      `json:"id"`
	UserID                   int64      `json:"user_id"`
	UserEmail                string     `json:"user_email"`
	UserUsername             string     `json:"user_username"`
	PaidAmount               string     `json:"paid_amount"`
	BonusAmount              string     `json:"bonus_amount"`
	TotalAmount              string     `json:"total_amount"`
	Reason                   string     `json:"reason"`
	Reference                string     `json:"reference"`
	Remark                   string     `json:"remark"`
	IdempotencyKey           string     `json:"idempotency_key"`
	OperatorID               int64      `json:"operator_id"`
	OperatorUsername         string     `json:"operator_username"`
	Status                   string     `json:"status"`
	CreatedAt                time.Time  `json:"created_at"`
	ReversedAt               *time.Time `json:"reversed_at"`
	ReversalReason           string     `json:"reversal_reason"`
	ReversalOperatorID       *int64     `json:"reversal_operator_id"`
	ReversalOperatorUsername string     `json:"reversal_operator_username"`
}

type FinancialOperation struct {
	ID               int64     `json:"id"`
	OperationType    string    `json:"operation_type"`
	OperatorID       int64     `json:"operator_id"`
	OperatorUsername string    `json:"operator_username"`
	TargetUserID     int64     `json:"target_user_id"`
	ManualCreditID   int64     `json:"manual_credit_id"`
	ReversalID       *int64    `json:"reversal_id"`
	PaidDelta        string    `json:"paid_delta"`
	BonusDelta       string    `json:"bonus_delta"`
	PaidBefore       string    `json:"paid_before"`
	BonusBefore      string    `json:"bonus_before"`
	PaidAfter        string    `json:"paid_after"`
	BonusAfter       string    `json:"bonus_after"`
	Reason           string    `json:"reason"`
	CreatedAt        time.Time `json:"created_at"`
}

type BalanceSnapshot struct {
	Balance      string `json:"balance"`
	PaidBalance  string `json:"paid_balance"`
	BonusBalance string `json:"bonus_balance"`
}

type ManualCreditSummary struct {
	Count       int64  `json:"count"`
	PaidAmount  string `json:"paid_amount"`
	BonusAmount string `json:"bonus_amount"`
	TotalAmount string `json:"total_amount"`
}

type ManualCreditList struct {
	Items    []ManualCredit      `json:"items"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	Pages    int                 `json:"pages"`
	Summary  ManualCreditSummary `json:"summary"`
}

type ManualCreditDetail struct {
	Record     ManualCredit         `json:"record"`
	Before     BalanceSnapshot      `json:"before"`
	After      BalanceSnapshot      `json:"after"`
	Operations []FinancialOperation `json:"operations"`
}

func ManualCreditFromDomain(record *domain.ManualCredit) *ManualCredit {
	if record == nil {
		return nil
	}
	out := &ManualCredit{
		ID:                       record.ID,
		UserID:                   record.UserID,
		UserEmail:                record.UserEmail,
		UserUsername:             record.UserUsername,
		PaidAmount:               domain.FormatFinanceAmount(record.PaidAmount),
		BonusAmount:              domain.FormatFinanceAmount(record.BonusAmount),
		TotalAmount:              domain.FormatFinanceAmount(record.TotalAmount()),
		Reason:                   record.Reason,
		Reference:                record.Reference,
		Remark:                   record.Remark,
		IdempotencyKey:           record.IdempotencyKey,
		OperatorID:               record.OperatorID,
		OperatorUsername:         record.OperatorUsername,
		Status:                   record.Status,
		CreatedAt:                record.CreatedAt.UTC(),
		ReversalReason:           record.ReversalReason,
		ReversalOperatorUsername: record.ReversalOperatorUsername,
	}
	if record.ReversedAt != nil {
		reversedAt := record.ReversedAt.UTC()
		out.ReversedAt = &reversedAt
	}
	if record.ReversalOperatorID != nil {
		operatorID := *record.ReversalOperatorID
		out.ReversalOperatorID = &operatorID
	}
	return out
}

func ManualCreditListFromDomain(result *domain.ManualCreditListResult) *ManualCreditList {
	if result == nil {
		return nil
	}
	items := make([]ManualCredit, 0, len(result.Items))
	for i := range result.Items {
		if converted := ManualCreditFromDomain(&result.Items[i]); converted != nil {
			items = append(items, *converted)
		}
	}
	return &ManualCreditList{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
		Pages:    result.Pages,
		Summary: ManualCreditSummary{
			Count:       result.Summary.Count,
			PaidAmount:  domain.FormatFinanceAmount(result.Summary.PaidAmount),
			BonusAmount: domain.FormatFinanceAmount(result.Summary.BonusAmount),
			TotalAmount: domain.FormatFinanceAmount(result.Summary.TotalAmount()),
		},
	}
}

func ManualCreditDetailFromDomain(detail *domain.ManualCreditDetail) *ManualCreditDetail {
	if detail == nil {
		return nil
	}
	operations := make([]FinancialOperation, 0, len(detail.Operations))
	for i := range detail.Operations {
		operations = append(operations, *FinancialOperationFromDomain(&detail.Operations[i]))
	}
	return &ManualCreditDetail{
		Record:     *ManualCreditFromDomain(&detail.Record),
		Before:     BalanceSnapshotFromDomain(detail.Before),
		After:      BalanceSnapshotFromDomain(detail.After),
		Operations: operations,
	}
}

func FinancialOperationFromDomain(operation *domain.FinancialOperation) *FinancialOperation {
	if operation == nil {
		return nil
	}
	out := &FinancialOperation{
		ID:               operation.ID,
		OperationType:    operation.OperationType,
		OperatorID:       operation.OperatorID,
		OperatorUsername: operation.OperatorUsername,
		TargetUserID:     operation.TargetUserID,
		ManualCreditID:   operation.ManualCreditID,
		PaidDelta:        domain.FormatFinanceAmount(operation.PaidDelta),
		BonusDelta:       domain.FormatFinanceAmount(operation.BonusDelta),
		PaidBefore:       domain.FormatFinanceAmount(operation.PaidBefore),
		BonusBefore:      domain.FormatFinanceAmount(operation.BonusBefore),
		PaidAfter:        domain.FormatFinanceAmount(operation.PaidAfter),
		BonusAfter:       domain.FormatFinanceAmount(operation.BonusAfter),
		Reason:           operation.Reason,
		CreatedAt:        operation.CreatedAt.UTC(),
	}
	if operation.ReversalID != nil {
		reversalID := *operation.ReversalID
		out.ReversalID = &reversalID
	}
	return out
}

func BalanceSnapshotFromDomain(snapshot domain.BalanceSnapshot) BalanceSnapshot {
	return BalanceSnapshot{
		Balance:      domain.FormatFinanceAmount(snapshot.Balance),
		PaidBalance:  domain.FormatFinanceAmount(snapshot.PaidBalance),
		BonusBalance: domain.FormatFinanceAmount(snapshot.BonusBalance),
	}
}
