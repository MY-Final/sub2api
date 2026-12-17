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
	SubscriptionDays    int        `json:"subscription_days"`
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

type RefundSourceDetail struct {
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
	PayAmount           string     `json:"pay_amount"`
	Currency            string     `json:"currency"`
	ProviderKey         string     `json:"provider_key"`
	SubscriptionDays    int        `json:"subscription_days"`
	CurrentBalance      string     `json:"current_balance"`
	CurrentPaidBalance  string     `json:"current_paid_balance"`
	CurrentBonusBalance string     `json:"current_bonus_balance"`
	OnlineEligible      bool       `json:"online_eligible"`
	CashEligible        bool       `json:"cash_eligible"`
	OnlineBlockedReason string     `json:"online_blocked_reason"`
	CashBlockedReason   string     `json:"cash_blocked_reason"`
	CreatedAt           time.Time  `json:"created_at"`
	ProcessedAt         *time.Time `json:"processed_at,omitempty"`
}

type RefundRecord struct {
	ID                      int64     `json:"id"`
	SourceType              string    `json:"source_type"`
	SourceID                int64     `json:"source_id"`
	UserID                  int64     `json:"user_id"`
	OperatorID              int64     `json:"operator_id"`
	BatchID                 *int64    `json:"batch_id,omitempty"`
	BatchItemID             *int64    `json:"batch_item_id,omitempty"`
	RefundAmount            string    `json:"refund_amount"`
	PaidAmount              string    `json:"paid_amount"`
	BonusAmount             string    `json:"bonus_amount"`
	SubscriptionDays        int       `json:"subscription_days"`
	Currency                string    `json:"currency"`
	Reason                  string    `json:"reason"`
	ExternalRefundCompleted bool      `json:"external_refund_completed"`
	CreatedAt               time.Time `json:"created_at"`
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
		SubscriptionDays:    item.SubscriptionDays,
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

func RefundSourceDetailFromDomain(source *domain.RefundSource) *RefundSourceDetail {
	if source == nil {
		return nil
	}
	out := &RefundSourceDetail{
		SourceType:          source.SourceType,
		SourceID:            source.SourceID,
		UserID:              source.UserID,
		UserEmail:           source.UserEmail,
		UserUsername:        source.UserUsername,
		SourceKind:          source.SourceKind,
		Reference:           source.Reference,
		Description:         source.Description,
		SourceStatus:        source.SourceStatus,
		RefundState:         source.RefundState,
		Amount:              domain.FormatFinanceAmount(source.Amount),
		PaidAmount:          domain.FormatFinanceAmount(source.PaidAmount),
		BonusAmount:         domain.FormatFinanceAmount(source.BonusAmount),
		PayAmount:           domain.FormatFinanceAmount(source.PayAmount),
		Currency:            source.Currency,
		ProviderKey:         source.ProviderKey,
		SubscriptionDays:    source.SubscriptionDays,
		CurrentBalance:      domain.FormatFinanceAmount(source.CurrentBalance),
		CurrentPaidBalance:  domain.FormatFinanceAmount(source.CurrentPaidBalance),
		CurrentBonusBalance: domain.FormatFinanceAmount(source.CurrentBonusBalance),
		OnlineEligible:      source.OnlineEligible,
		CashEligible:        source.CashEligible,
		OnlineBlockedReason: source.OnlineBlockedReason,
		CashBlockedReason:   source.CashBlockedReason,
		CreatedAt:           source.CreatedAt.UTC(),
	}
	if source.ProcessedAt != nil {
		processedAt := source.ProcessedAt.UTC()
		out.ProcessedAt = &processedAt
	}
	return out
}

func RefundRecordFromDomain(record *domain.RefundRecord) *RefundRecord {
	if record == nil {
		return nil
	}
	out := &RefundRecord{
		ID:                      record.ID,
		SourceType:              record.SourceType,
		SourceID:                record.SourceID,
		UserID:                  record.UserID,
		OperatorID:              record.OperatorID,
		RefundAmount:            domain.FormatFinanceAmount(record.RefundAmount),
		PaidAmount:              domain.FormatFinanceAmount(record.PaidAmount),
		BonusAmount:             domain.FormatFinanceAmount(record.BonusAmount),
		SubscriptionDays:        record.SubscriptionDays,
		Currency:                record.Currency,
		Reason:                  record.Reason,
		ExternalRefundCompleted: record.ExternalRefundCompleted,
		CreatedAt:               record.CreatedAt.UTC(),
	}
	if record.BatchID != nil {
		batchID := *record.BatchID
		out.BatchID = &batchID
	}
	if record.BatchItemID != nil {
		batchItemID := *record.BatchItemID
		out.BatchItemID = &batchItemID
	}
	return out
}
