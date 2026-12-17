package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type RefundQueueItem struct {
	SourceType          string     `json:"source_type"`
	SourceID            int64      `json:"source_id"`
	UserID              int64      `json:"user_id"`
	UserEmail           string     `json:"user_email"`
	UserUsername        string     `json:"user_username"`
	SourceKind          string     `json:"source_kind"`
	Reference           string     `json:"reference"`
	Description         string     `json:"description"`
	SourceStatus        string     `json:"source_status"`
	RefundState         string     `json:"refund_state"`
	Amount              string     `json:"amount"`
	PaidAmount          string     `json:"paid_amount"`
	BonusAmount         string     `json:"bonus_amount"`
	OnlineEligible      bool       `json:"online_eligible"`
	CashEligible        bool       `json:"cash_eligible"`
	OnlineBlockedReason string     `json:"online_blocked_reason"`
	CashBlockedReason   string     `json:"cash_blocked_reason"`
	CreatedAt           time.Time  `json:"created_at"`
	ProcessedAt         *time.Time `json:"processed_at,omitempty"`
}

type RefundQueueList struct {
	Items    []RefundQueueItem `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Pages    int               `json:"pages"`
}

func RefundQueueItemFromDomain(item *domain.RefundQueueItem) *RefundQueueItem {
	if item == nil {
		return nil
	}
	out := &RefundQueueItem{
		SourceType:          item.SourceType,
		SourceID:            item.SourceID,
		UserID:              item.UserID,
		UserEmail:           item.UserEmail,
		UserUsername:        item.UserUsername,
		SourceKind:          item.SourceKind,
		Reference:           item.Reference,
		Description:         item.Description,
		SourceStatus:        item.SourceStatus,
		RefundState:         item.RefundState,
		Amount:              domain.FormatFinanceAmount(item.Amount),
		PaidAmount:          domain.FormatFinanceAmount(item.PaidAmount),
		BonusAmount:         domain.FormatFinanceAmount(item.BonusAmount),
		OnlineEligible:      item.OnlineEligible,
		CashEligible:        item.CashEligible,
		OnlineBlockedReason: item.OnlineBlockedReason,
		CashBlockedReason:   item.CashBlockedReason,
		CreatedAt:           item.CreatedAt.UTC(),
	}
	if item.ProcessedAt != nil {
		processedAt := item.ProcessedAt.UTC()
		out.ProcessedAt = &processedAt
	}
	return out
}

func RefundQueueListFromDomain(page *domain.RefundQueuePage) *RefundQueueList {
	if page == nil {
		return nil
	}
	items := make([]RefundQueueItem, 0, len(page.Items))
	for i := range page.Items {
		items = append(items, *RefundQueueItemFromDomain(&page.Items[i]))
	}
	return &RefundQueueList{
		Items:    items,
		Total:    page.Total,
		Page:     page.Page,
		PageSize: page.PageSize,
		Pages:    page.Pages,
	}
}
