package dto

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

type LedgerCreditItem struct {
	Operation string `json:"operation"`
	PaidIn    string `json:"paid_in"`
	BonusIn   string `json:"bonus_in"`
	TotalIn   string `json:"total_in"`
	Count     int64  `json:"count"`
}

type LedgerSummary struct {
	TotalBalance       string             `json:"total_balance"`
	PaidBalance        string             `json:"paid_balance"`
	BonusBalance       string             `json:"bonus_balance"`
	FrozenBalance      string             `json:"frozen_balance"`
	FrozenPaidBalance  string             `json:"frozen_paid_balance"`
	FrozenBonusBalance string             `json:"frozen_bonus_balance"`
	RangePaidCost      string             `json:"range_paid_cost"`
	RangeBonusCost     string             `json:"range_bonus_cost"`
	RangeTotalCost     string             `json:"range_total_cost"`
	RangeRequests      int64              `json:"range_requests"`
	TodayCheckinAmount string             `json:"today_checkin_amount"`
	TodayCheckinUsers  int64              `json:"today_checkin_users"`
	DebtUsers          int64              `json:"debt_users"`
	DebtAmount         string             `json:"debt_amount"`
	Credits            []LedgerCreditItem `json:"credits"`
}

type LedgerCostSummary struct {
	PaidCost  string `json:"paid_cost"`
	BonusCost string `json:"bonus_cost"`
	TotalCost string `json:"total_cost"`
	Requests  int64  `json:"requests"`
}

type LedgerDailyUsage struct {
	UserID       int64  `json:"user_id"`
	UserEmail    string `json:"user_email"`
	UserUsername string `json:"user_username"`
	Date         string `json:"date"`
	PaidCost     string `json:"paid_cost"`
	BonusCost    string `json:"bonus_cost"`
	TotalCost    string `json:"total_cost"`
	Requests     int64  `json:"requests"`
}

type LedgerDailyUsagePage struct {
	Items    []LedgerDailyUsage `json:"items"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
	Pages    int                `json:"pages"`
	Summary  LedgerCostSummary  `json:"summary"`
}

type LedgerTransaction struct {
	ID               int64     `json:"id"`
	UserID           int64     `json:"user_id"`
	UserEmail        string    `json:"user_email"`
	UserUsername     string    `json:"user_username"`
	Operation        string    `json:"operation"`
	Reference        string    `json:"reference"`
	OperatorID       *int64    `json:"operator_id"`
	OperatorUsername string    `json:"operator_username"`
	Reason           string    `json:"reason"`
	PaidDelta        string    `json:"paid_delta"`
	BonusDelta       string    `json:"bonus_delta"`
	PaidAfter        string    `json:"paid_after"`
	BonusAfter       string    `json:"bonus_after"`
	FrozenPaidAfter  string    `json:"frozen_paid_after"`
	FrozenBonusAfter string    `json:"frozen_bonus_after"`
	CreatedAt        time.Time `json:"created_at"`
}

type LedgerTransactionPage struct {
	Items    []LedgerTransaction `json:"items"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	Pages    int                 `json:"pages"`
}

type UserLedgerSnapshot struct {
	Balance            string `json:"balance"`
	PaidBalance        string `json:"paid_balance"`
	BonusBalance       string `json:"bonus_balance"`
	FrozenBalance      string `json:"frozen_balance"`
	FrozenPaidBalance  string `json:"frozen_paid_balance"`
	FrozenBonusBalance string `json:"frozen_bonus_balance"`
}

type UserLedger struct {
	Snapshot UserLedgerSnapshot  `json:"snapshot"`
	Items    []LedgerTransaction `json:"items"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	Pages    int                 `json:"pages"`
}

func LedgerSummaryFromDomain(summary *domain.LedgerSummary) *LedgerSummary {
	if summary == nil {
		return nil
	}
	credits := make([]LedgerCreditItem, 0, len(summary.Credits))
	for i := range summary.Credits {
		item := summary.Credits[i]
		credits = append(credits, LedgerCreditItem{
			Operation: item.Operation,
			PaidIn:    domain.FormatFinanceAmount(item.PaidIn),
			BonusIn:   domain.FormatFinanceAmount(item.BonusIn),
			TotalIn:   domain.FormatFinanceAmount(item.TotalIn()),
			Count:     item.Count,
		})
	}
	return &LedgerSummary{
		TotalBalance:       domain.FormatFinanceAmount(summary.TotalBalance),
		PaidBalance:        domain.FormatFinanceAmount(summary.PaidBalance),
		BonusBalance:       domain.FormatFinanceAmount(summary.BonusBalance),
		FrozenBalance:      domain.FormatFinanceAmount(summary.FrozenBalance),
		FrozenPaidBalance:  domain.FormatFinanceAmount(summary.FrozenPaidBalance),
		FrozenBonusBalance: domain.FormatFinanceAmount(summary.FrozenBonusBalance),
		RangePaidCost:      domain.FormatFinanceAmount(summary.RangePaidCost),
		RangeBonusCost:     domain.FormatFinanceAmount(summary.RangeBonusCost),
		RangeTotalCost:     domain.FormatFinanceAmount(summary.RangeTotalCost()),
		RangeRequests:      summary.RangeRequests,
		TodayCheckinAmount: domain.FormatFinanceAmount(summary.TodayCheckinAmount),
		TodayCheckinUsers:  summary.TodayCheckinUsers,
		DebtUsers:          summary.DebtUsers,
		DebtAmount:         domain.FormatFinanceAmount(summary.DebtAmount),
		Credits:            credits,
	}
}

func LedgerDailyUsageFromDomain(item *domain.LedgerDailyUsage) *LedgerDailyUsage {
	if item == nil {
		return nil
	}
	return &LedgerDailyUsage{
		UserID:       item.UserID,
		UserEmail:    item.UserEmail,
		UserUsername: item.UserUsername,
		Date:         item.Date,
		PaidCost:     domain.FormatFinanceAmount(item.PaidCost),
		BonusCost:    domain.FormatFinanceAmount(item.BonusCost),
		TotalCost:    domain.FormatFinanceAmount(item.TotalCost()),
		Requests:     item.Requests,
	}
}

func LedgerDailyUsagePageFromDomain(page *domain.LedgerDailyUsagePage) *LedgerDailyUsagePage {
	if page == nil {
		return nil
	}
	items := make([]LedgerDailyUsage, 0, len(page.Items))
	for i := range page.Items {
		if converted := LedgerDailyUsageFromDomain(&page.Items[i]); converted != nil {
			items = append(items, *converted)
		}
	}
	return &LedgerDailyUsagePage{
		Items:    items,
		Total:    page.Total,
		Page:     page.Page,
		PageSize: page.PageSize,
		Pages:    page.Pages,
		Summary: LedgerCostSummary{
			PaidCost:  domain.FormatFinanceAmount(page.Summary.PaidCost),
			BonusCost: domain.FormatFinanceAmount(page.Summary.BonusCost),
			TotalCost: domain.FormatFinanceAmount(page.Summary.TotalCost()),
			Requests:  page.Summary.Requests,
		},
	}
}

func LedgerTransactionFromDomain(item *domain.LedgerTransaction) *LedgerTransaction {
	if item == nil {
		return nil
	}
	out := &LedgerTransaction{
		ID:               item.ID,
		UserID:           item.UserID,
		UserEmail:        item.UserEmail,
		UserUsername:     item.UserUsername,
		Operation:        item.Operation,
		Reference:        item.Reference,
		OperatorUsername: item.OperatorUsername,
		Reason:           item.Reason,
		PaidDelta:        domain.FormatFinanceAmount(item.PaidDelta),
		BonusDelta:       domain.FormatFinanceAmount(item.BonusDelta),
		PaidAfter:        domain.FormatFinanceAmount(item.PaidAfter),
		BonusAfter:       domain.FormatFinanceAmount(item.BonusAfter),
		FrozenPaidAfter:  domain.FormatFinanceAmount(item.FrozenPaidAfter),
		FrozenBonusAfter: domain.FormatFinanceAmount(item.FrozenBonusAfter),
		CreatedAt:        item.CreatedAt.UTC(),
	}
	if item.OperatorID != nil {
		operatorID := *item.OperatorID
		out.OperatorID = &operatorID
	}
	return out
}

func LedgerTransactionsFromDomain(items []domain.LedgerTransaction) []LedgerTransaction {
	out := make([]LedgerTransaction, 0, len(items))
	for i := range items {
		if converted := LedgerTransactionFromDomain(&items[i]); converted != nil {
			out = append(out, *converted)
		}
	}
	return out
}

func LedgerTransactionPageFromDomain(page *domain.LedgerTransactionPage) *LedgerTransactionPage {
	if page == nil {
		return nil
	}
	return &LedgerTransactionPage{
		Items:    LedgerTransactionsFromDomain(page.Items),
		Total:    page.Total,
		Page:     page.Page,
		PageSize: page.PageSize,
		Pages:    page.Pages,
	}
}

func UserLedgerSnapshotFromDomain(snapshot domain.UserLedgerSnapshot) UserLedgerSnapshot {
	return UserLedgerSnapshot{
		Balance:            domain.FormatFinanceAmount(snapshot.Balance),
		PaidBalance:        domain.FormatFinanceAmount(snapshot.PaidBalance),
		BonusBalance:       domain.FormatFinanceAmount(snapshot.BonusBalance),
		FrozenBalance:      domain.FormatFinanceAmount(snapshot.FrozenBalance),
		FrozenPaidBalance:  domain.FormatFinanceAmount(snapshot.FrozenPaidBalance),
		FrozenBonusBalance: domain.FormatFinanceAmount(snapshot.FrozenBonusBalance),
	}
}

func UserLedgerFromDomain(ledger *domain.UserLedger) *UserLedger {
	if ledger == nil {
		return nil
	}
	return &UserLedger{
		Snapshot: UserLedgerSnapshotFromDomain(ledger.Snapshot),
		Items:    LedgerTransactionsFromDomain(ledger.Items),
		Total:    ledger.Total,
		Page:     ledger.Page,
		PageSize: ledger.PageSize,
		Pages:    ledger.Pages,
	}
}
