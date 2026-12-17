package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type RefundBatchItem struct {
	ID               int64      `json:"id"`
	BatchID          int64      `json:"batch_id"`
	SequenceNo       int        `json:"sequence_no"`
	SourceType       string     `json:"source_type"`
	SourceID         int64      `json:"source_id"`
	UserID           int64      `json:"user_id"`
	UserEmail        string     `json:"user_email"`
	UserUsername     string     `json:"user_username"`
	Reference        string     `json:"reference"`
	Description      string     `json:"description"`
	RefundAmount     string     `json:"refund_amount"`
	PaidAmount       string     `json:"paid_amount"`
	BonusAmount      string     `json:"bonus_amount"`
	SubscriptionDays int        `json:"subscription_days"`
	Status           string     `json:"status"`
	ErrorCode        string     `json:"error_code"`
	ErrorMessage     string     `json:"error_message"`
	RefundRecordID   *int64     `json:"refund_record_id,omitempty"`
	ProcessedAt      *time.Time `json:"processed_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type RefundBatch struct {
	ID             int64             `json:"id"`
	OperatorID     int64             `json:"operator_id"`
	Reason         string            `json:"reason"`
	Mode           string            `json:"mode"`
	Status         string            `json:"status"`
	IdempotencyKey string            `json:"idempotency_key"`
	TotalCount     int               `json:"total_count"`
	ProcessedCount int               `json:"processed_count"`
	SucceededCount int               `json:"succeeded_count"`
	FailedCount    int               `json:"failed_count"`
	ErrorMessage   string            `json:"error_message"`
	StartedAt      *time.Time        `json:"started_at,omitempty"`
	FinishedAt     *time.Time        `json:"finished_at,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	Items          []RefundBatchItem `json:"items,omitempty"`
}

type RefundBatchList struct {
	Items    []RefundBatch `json:"items"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
	Pages    int           `json:"pages"`
}

func RefundBatchFromDomain(batch *domain.RefundBatch) *RefundBatch {
	if batch == nil {
		return nil
	}
	out := &RefundBatch{
		ID:             batch.ID,
		OperatorID:     batch.OperatorID,
		Reason:         batch.Reason,
		Mode:           batch.Mode,
		Status:         batch.Status,
		IdempotencyKey: batch.IdempotencyKey,
		TotalCount:     batch.TotalCount,
		ProcessedCount: batch.ProcessedCount,
		SucceededCount: batch.SucceededCount,
		FailedCount:    batch.FailedCount,
		ErrorMessage:   batch.ErrorMessage,
		CreatedAt:      batch.CreatedAt.UTC(),
		UpdatedAt:      batch.UpdatedAt.UTC(),
	}
	if batch.StartedAt != nil {
		value := batch.StartedAt.UTC()
		out.StartedAt = &value
	}
	if batch.FinishedAt != nil {
		value := batch.FinishedAt.UTC()
		out.FinishedAt = &value
	}
	if batch.Items != nil {
		items := make([]RefundBatchItem, 0, len(batch.Items))
		for index := range batch.Items {
			item := refundBatchItemFromDomain(&batch.Items[index])
			items = append(items, *item)
		}
		out.Items = items
	}
	return out
}

func RefundBatchListFromDomain(page *domain.RefundBatchPage) *RefundBatchList {
	if page == nil {
		return nil
	}
	items := make([]RefundBatch, 0, len(page.Items))
	for index := range page.Items {
		items = append(items, *RefundBatchFromDomain(&page.Items[index]))
	}
	return &RefundBatchList{
		Items:    items,
		Total:    page.Total,
		Page:     page.Page,
		PageSize: page.PageSize,
		Pages:    page.Pages,
	}
}

func refundBatchItemFromDomain(item *domain.RefundBatchItem) *RefundBatchItem {
	out := &RefundBatchItem{
		ID:               item.ID,
		BatchID:          item.BatchID,
		SequenceNo:       item.SequenceNo,
		SourceType:       item.SourceType,
		SourceID:         item.SourceID,
		UserID:           item.UserID,
		UserEmail:        item.UserEmail,
		UserUsername:     item.UserUsername,
		Reference:        item.Reference,
		Description:      item.Description,
		RefundAmount:     domain.FormatFinanceAmount(item.RefundAmount),
		PaidAmount:       domain.FormatFinanceAmount(item.PaidAmount),
		BonusAmount:      domain.FormatFinanceAmount(item.BonusAmount),
		SubscriptionDays: item.SubscriptionDays,
		Status:           item.Status,
		ErrorCode:        item.ErrorCode,
		ErrorMessage:     item.ErrorMessage,
		CreatedAt:        item.CreatedAt.UTC(),
		UpdatedAt:        item.UpdatedAt.UTC(),
	}
	if item.RefundRecordID != nil {
		value := *item.RefundRecordID
		out.RefundRecordID = &value
	}
	if item.ProcessedAt != nil {
		value := item.ProcessedAt.UTC()
		out.ProcessedAt = &value
	}
	return out
}
