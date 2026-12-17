package domain

import (
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

const (
	RefundSourceTypePaymentOrder = "payment_order"
	RefundSourceTypeManualCredit = "manual_credit"

	RefundStateRefundable = "refundable"
	RefundStateProcessing = "processing"
	RefundStateRefunded   = "refunded"

	RefundBlockedAlreadyCompleted    = "REFUND_ALREADY_COMPLETED"
	RefundBlockedInProgress          = "REFUND_IN_PROGRESS"
	RefundBlockedStatusInvalid       = "REFUND_STATUS_INVALID"
	RefundBlockedOnlineUnsupported   = "ONLINE_REFUND_UNSUPPORTED"
	RefundBlockedProviderUnavailable = "REFUND_PROVIDER_UNAVAILABLE"
	RefundBlockedDisabled            = "REFUND_DISABLED"

	RefundQueueStatusAll        = "all"
	RefundQueueStatusUnrefunded = "unrefunded"
	RefundQueueStatusRefundable = "refundable"
	RefundQueueStatusProcessing = "processing"
	RefundQueueStatusRefunded   = "refunded"

	RefundDefaultPage     = 1
	RefundDefaultPageSize = 20
	RefundMaxPageSize     = 200
	RefundReasonMaxLen    = 500
)

var (
	ErrRefundPageInvalid = infraerrors.BadRequest(
		"REFUND_PAGE_INVALID",
		"page must be a positive integer",
	)
	ErrRefundPageSizeInvalid = infraerrors.BadRequest(
		"REFUND_PAGE_SIZE_INVALID",
		"page_size must be between 1 and 200",
	)
	ErrRefundSourceTypeInvalid = infraerrors.BadRequest(
		"REFUND_SOURCE_TYPE_INVALID",
		"source_type must be payment_order or manual_credit",
	)
	ErrRefundStatusInvalid = infraerrors.BadRequest(
		"REFUND_STATUS_INVALID",
		"status must be all, unrefunded, refundable, processing, or refunded",
	)
	ErrRefundUserIDInvalid = infraerrors.BadRequest(
		"REFUND_USER_ID_INVALID",
		"user_id must be a positive integer",
	)
	ErrRefundTimeRangeInvalid = infraerrors.BadRequest(
		"REFUND_TIME_RANGE_INVALID",
		"start_at must not be after end_at",
	)
	ErrRefundSourceNotFound = infraerrors.NotFound(
		"REFUND_SOURCE_NOT_FOUND",
		"refund source not found",
	)
	ErrRefundSourceIDInvalid = infraerrors.BadRequest(
		"REFUND_SOURCE_ID_INVALID",
		"source id must be a positive integer",
	)
	ErrRefundReasonInvalid = infraerrors.BadRequest(
		"REFUND_REASON_INVALID",
		"refund reason must contain 1 to 500 characters",
	)
	ErrRefundExternalConfirmationRequired = infraerrors.BadRequest(
		"REFUND_EXTERNAL_CONFIRMATION_REQUIRED",
		"external refund completion must be confirmed",
	)
	ErrRefundAlreadyCompleted = infraerrors.Conflict(
		"REFUND_ALREADY_COMPLETED",
		"refund source has already been refunded",
	)
	ErrRefundInProgress = infraerrors.Conflict(
		"REFUND_IN_PROGRESS",
		"refund source is already being processed",
	)
	ErrRefundSourceStatusInvalid = infraerrors.Conflict(
		"REFUND_SOURCE_STATUS_INVALID",
		"refund source status does not allow cash refund",
	)
	ErrRefundInsufficientBalance = infraerrors.Conflict(
		"REFUND_INSUFFICIENT_BALANCE",
		"current wallet balance is insufficient for cash refund",
	)
	ErrRefundSubscriptionUnavailable = infraerrors.Conflict(
		"REFUND_SUBSCRIPTION_UNAVAILABLE",
		"active subscription is unavailable for cash refund",
	)
	ErrRefundOrderTypeUnsupported = infraerrors.BadRequest(
		"REFUND_ORDER_TYPE_UNSUPPORTED",
		"order type does not support cash refund",
	)
)

type RefundQueueFilter struct {
	Page       int
	PageSize   int
	UserID     *int64
	SourceType string
	Status     string
	Keyword    string
	StartAt    *time.Time
	EndAt      *time.Time
}

type RefundQueueItem struct {
	SourceType          string
	SourceID            int64
	UserID              int64
	UserEmail           string
	UserUsername        string
	SourceKind          string
	Reference           string
	Description         string
	SourceStatus        string
	RefundState         string
	Amount              decimal.Decimal
	PaidAmount          decimal.Decimal
	BonusAmount         decimal.Decimal
	SubscriptionDays    int
	OnlineEligible      bool
	CashEligible        bool
	OnlineBlockedReason string
	CashBlockedReason   string
	CreatedAt           time.Time
	ProcessedAt         *time.Time
}

type RefundQueuePage struct {
	Items    []RefundQueueItem
	Total    int64
	Page     int
	PageSize int
	Pages    int
}

type RefundSource struct {
	SourceType          string
	SourceID            int64
	UserID              int64
	UserEmail           string
	UserUsername        string
	SourceKind          string
	Reference           string
	Description         string
	SourceStatus        string
	Amount              decimal.Decimal
	PaidAmount          decimal.Decimal
	BonusAmount         decimal.Decimal
	PayAmount           decimal.Decimal
	Currency            string
	ProviderKey         string
	SubscriptionDays    int
	CurrentBalance      decimal.Decimal
	CurrentPaidBalance  decimal.Decimal
	CurrentBonusBalance decimal.Decimal
	RefundState         string
	OnlineEligible      bool
	CashEligible        bool
	OnlineBlockedReason string
	CashBlockedReason   string
	CreatedAt           time.Time
	ProcessedAt         *time.Time
}

type CashRefundRequest struct {
	Reason                  string
	ExternalRefundCompleted bool
}

type CashRefundInput struct {
	Reason string
}

type RefundPaymentOrder struct {
	ID                  int64
	UserID              int64
	OrderType           string
	Status              string
	Amount              decimal.Decimal
	BonusAmount         decimal.Decimal
	SubscriptionGroupID *int64
	SubscriptionDays    int
	Currency            string
	ProviderKey         string
	PaymentType         string
}

type RefundRecord struct {
	ID                      int64
	SourceType              string
	SourceID                int64
	UserID                  int64
	OperatorID              int64
	BatchID                 *int64
	BatchItemID             *int64
	RefundAmount            decimal.Decimal
	PaidAmount              decimal.Decimal
	BonusAmount             decimal.Decimal
	SubscriptionDays        int
	Currency                string
	Reason                  string
	ExternalRefundCompleted bool
	CreatedAt               time.Time
}

func ValidateRefundQueueFilter(filter RefundQueueFilter) (RefundQueueFilter, error) {
	if filter.Page < 1 {
		return filter, ErrRefundPageInvalid
	}
	if filter.PageSize < 1 || filter.PageSize > RefundMaxPageSize {
		return filter, ErrRefundPageSizeInvalid
	}
	if filter.UserID != nil && *filter.UserID <= 0 {
		return filter, ErrRefundUserIDInvalid
	}
	switch filter.SourceType {
	case "", RefundQueueStatusAll:
		filter.SourceType = ""
	case RefundSourceTypePaymentOrder, RefundSourceTypeManualCredit:
	default:
		return filter, ErrRefundSourceTypeInvalid
	}
	switch filter.Status {
	case "":
		filter.Status = RefundQueueStatusUnrefunded
	case RefundQueueStatusAll, RefundQueueStatusUnrefunded, RefundQueueStatusRefundable, RefundQueueStatusProcessing, RefundQueueStatusRefunded:
	default:
		return filter, ErrRefundStatusInvalid
	}
	if filter.StartAt != nil && filter.EndAt != nil && filter.StartAt.After(*filter.EndAt) {
		return filter, ErrRefundTimeRangeInvalid
	}
	return filter, nil
}

func ValidateRefundSourceType(sourceType string) error {
	switch sourceType {
	case RefundSourceTypePaymentOrder, RefundSourceTypeManualCredit:
		return nil
	default:
		return ErrRefundSourceTypeInvalid
	}
}

func ValidateRefundSourceID(sourceID int64) error {
	if sourceID <= 0 {
		return ErrRefundSourceIDInvalid
	}
	return nil
}

func ParseCashRefundRequest(req CashRefundRequest) (CashRefundInput, error) {
	if !req.ExternalRefundCompleted {
		return CashRefundInput{}, ErrRefundExternalConfirmationRequired
	}
	reason, err := normalizeFinanceText(
		req.Reason,
		RefundReasonMaxLen,
		true,
		ErrRefundReasonInvalid,
	)
	if err != nil {
		return CashRefundInput{}, err
	}
	return CashRefundInput{Reason: reason}, nil
}

func RefundStateForSource(sourceType, status string) string {
	if sourceType == RefundSourceTypeManualCredit {
		if status == ManualCreditStatusReversed {
			return RefundStateRefunded
		}
		return RefundStateRefundable
	}
	switch status {
	case "REFUNDED", "PARTIALLY_REFUNDED":
		return RefundStateRefunded
	case "REFUNDING", "REFUND_PENDING":
		return RefundStateProcessing
	default:
		return RefundStateRefundable
	}
}
