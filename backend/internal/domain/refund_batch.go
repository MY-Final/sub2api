package domain

import (
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

const (
	RefundBatchModeCash = "cash"

	RefundBatchStatusPending   = "pending"
	RefundBatchStatusRunning   = "running"
	RefundBatchStatusSucceeded = "succeeded"
	RefundBatchStatusFailed    = "failed"

	RefundBatchItemStatusPending   = "pending"
	RefundBatchItemStatusSucceeded = "succeeded"
	RefundBatchItemStatusFailed    = "failed"

	RefundBatchMaxItems       = 200
	RefundDefaultBatchPage    = 1
	RefundDefaultBatchSize    = 20
	RefundMaxBatchPageSize    = 100
	RefundBatchStatusAll      = "all"
	RefundBatchIdempotencyLen = 128

	RefundBatchIdempotencyScopeCreate = "create"
	RefundBatchIdempotencyScopeRetry  = "retry"
)

var (
	ErrRefundBatchItemsInvalid = infraerrors.BadRequest(
		"REFUND_BATCH_ITEMS_INVALID",
		"refund batch must contain between 1 and 200 unique valid sources",
	)
	ErrRefundBatchIDInvalid = infraerrors.BadRequest(
		"REFUND_BATCH_ID_INVALID",
		"batch id must be a positive integer",
	)
	ErrRefundBatchIdempotencyKeyInvalid = infraerrors.BadRequest(
		"IDEMPOTENCY_KEY_INVALID",
		"idempotency key is invalid",
	)
	ErrRefundBatchNotFound = infraerrors.NotFound(
		"REFUND_BATCH_NOT_FOUND",
		"refund batch not found",
	)
	ErrRefundBatchStatusInvalid = infraerrors.BadRequest(
		"REFUND_BATCH_STATUS_INVALID",
		"status must be all, pending, running, succeeded, or failed",
	)
	ErrRefundBatchPageInvalid = infraerrors.BadRequest(
		"REFUND_BATCH_PAGE_INVALID",
		"page must be a positive integer",
	)
	ErrRefundBatchPageSizeInvalid = infraerrors.BadRequest(
		"REFUND_BATCH_PAGE_SIZE_INVALID",
		"page_size must be between 1 and 100",
	)
	ErrRefundBatchInProgress = infraerrors.Conflict(
		"REFUND_BATCH_IN_PROGRESS",
		"refund batch is still processing",
	)
	ErrRefundBatchNothingToRetry = infraerrors.Conflict(
		"REFUND_BATCH_NOTHING_TO_RETRY",
		"refund batch has no unfinished items",
	)
	ErrRefundBatchPayloadConflict = infraerrors.Conflict(
		"REFUND_BATCH_PAYLOAD_CONFLICT",
		"idempotency key conflicts with a different refund batch",
	)
	ErrRefundBatchLeaseLost = infraerrors.Conflict(
		"REFUND_BATCH_LEASE_LOST",
		"refund batch lease was lost",
	)
	ErrRefundBatchItemNotFound = infraerrors.NotFound(
		"REFUND_BATCH_ITEM_NOT_FOUND",
		"refund batch item not found",
	)
)

type RefundBatchFilter struct {
	Page     int
	PageSize int
	Status   string
}

type RefundBatchItemKey struct {
	SourceType string
	SourceID   int64
}

type RefundBatchCreateRequest struct {
	Reason                  string
	ExternalRefundCompleted bool
	Items                   []RefundBatchItemKey
}

type RefundBatchCreateInput struct {
	Reason string
	Items  []RefundBatchItemKey
}

type RefundBatch struct {
	ID               int64
	OperatorID       int64
	Reason           string
	Mode             string
	Status           string
	IdempotencyScope string
	IdempotencyKey   string
	TotalCount       int
	ProcessedCount   int
	SucceededCount   int
	FailedCount      int
	ErrorMessage     string
	StartedAt        *time.Time
	FinishedAt       *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Items            []RefundBatchItem
}

type RefundBatchItem struct {
	ID               int64
	BatchID          int64
	SequenceNo       int
	SourceType       string
	SourceID         int64
	UserID           int64
	UserEmail        string
	UserUsername     string
	Reference        string
	Description      string
	RefundAmount     decimal.Decimal
	PaidAmount       decimal.Decimal
	BonusAmount      decimal.Decimal
	SubscriptionDays int
	Status           string
	ErrorCode        string
	ErrorMessage     string
	RefundRecordID   *int64
	ProcessedAt      *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type RefundBatchItemResult struct {
	Status           string
	ErrorCode        string
	ErrorMessage     string
	RefundRecordID   *int64
	RefundAmount     decimal.Decimal
	PaidAmount       decimal.Decimal
	BonusAmount      decimal.Decimal
	SubscriptionDays int
	ProcessedAt      time.Time
}

type RefundBatchPage struct {
	Items    []RefundBatch
	Total    int64
	Page     int
	PageSize int
	Pages    int
}

func ParseRefundBatchCreateRequest(req RefundBatchCreateRequest) (RefundBatchCreateInput, error) {
	if !req.ExternalRefundCompleted {
		return RefundBatchCreateInput{}, ErrRefundExternalConfirmationRequired
	}
	reason, err := normalizeFinanceText(
		req.Reason,
		RefundReasonMaxLen,
		true,
		ErrRefundReasonInvalid,
	)
	if err != nil {
		return RefundBatchCreateInput{}, err
	}
	if len(req.Items) == 0 || len(req.Items) > RefundBatchMaxItems {
		return RefundBatchCreateInput{}, ErrRefundBatchItemsInvalid
	}
	seen := make(map[RefundBatchItemKey]struct{}, len(req.Items))
	items := make([]RefundBatchItemKey, 0, len(req.Items))
	for _, item := range req.Items {
		if err := ValidateRefundSourceType(item.SourceType); err != nil {
			return RefundBatchCreateInput{}, err
		}
		if err := ValidateRefundSourceID(item.SourceID); err != nil {
			return RefundBatchCreateInput{}, err
		}
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		items = append(items, item)
	}
	if len(items) == 0 || len(items) > RefundBatchMaxItems {
		return RefundBatchCreateInput{}, ErrRefundBatchItemsInvalid
	}
	return RefundBatchCreateInput{Reason: reason, Items: items}, nil
}

func ValidateRefundBatchFilter(filter RefundBatchFilter) (RefundBatchFilter, error) {
	if filter.Page < 1 {
		return filter, ErrRefundBatchPageInvalid
	}
	if filter.PageSize < 1 || filter.PageSize > RefundMaxBatchPageSize {
		return filter, ErrRefundBatchPageSizeInvalid
	}
	switch filter.Status {
	case "", RefundBatchStatusAll:
		filter.Status = RefundBatchStatusAll
	case RefundBatchStatusPending, RefundBatchStatusRunning, RefundBatchStatusSucceeded, RefundBatchStatusFailed:
	default:
		return filter, ErrRefundBatchStatusInvalid
	}
	return filter, nil
}

func ValidateRefundBatchID(batchID int64) error {
	if batchID <= 0 {
		return ErrRefundBatchIDInvalid
	}
	return nil
}

func RefundBatchTerminal(status string) bool {
	return status == RefundBatchStatusSucceeded || status == RefundBatchStatusFailed
}
