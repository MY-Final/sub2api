package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

var (
	ErrManualCreditNotFound = infraerrors.NotFound(
		"MANUAL_CREDIT_NOT_FOUND",
		"manual credit not found",
	)
	ErrManualCreditAlreadyReversed = infraerrors.Conflict(
		"MANUAL_CREDIT_ALREADY_REVERSED",
		"manual credit has already been reversed",
	)
	ErrInsufficientBalanceForReversal = infraerrors.Conflict(
		"INSUFFICIENT_BALANCE_FOR_REVERSAL",
		"insufficient balance for reversal",
	)
	errFinanceServiceUnavailable = errors.New("finance service unavailable")
)

type FinanceRepository interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	FindManualCreditByIdempotencyKey(ctx context.Context, operatorID int64, key string) (*domain.ManualCreditRecord, error)
	InsertManualCreditIfAbsent(ctx context.Context, record *domain.ManualCreditRecord) (*domain.ManualCreditRecord, bool, error)
	LockManualCredit(ctx context.Context, id int64) (*domain.ManualCreditRecord, error)
	GetManualCreditByID(ctx context.Context, id int64) (*domain.ManualCredit, error)
	GetReversalByManualCreditID(ctx context.Context, creditID int64) (*domain.ManualCreditReversal, error)
	CreateManualCreditReversalIfAbsent(ctx context.Context, reversal *domain.ManualCreditReversal) (*domain.ManualCreditReversal, bool, error)
	LockUserWallet(ctx context.Context, userID int64) (*domain.FinanceUserWallet, error)
	ApplyManualCreditBalance(ctx context.Context, userID int64, balance, bonus, totalRecharged, totalPaidRecharged decimal.Decimal) error
	ApplyManualCreditReversalBalance(ctx context.Context, userID int64, balance, bonus decimal.Decimal) error
	SetWalletContext(ctx context.Context, operation string, operatorID int64, reason, reference string) error
	CreateFinancialOperation(ctx context.Context, operation *domain.FinancialOperation) error
	ListManualCredits(ctx context.Context, filter domain.FinanceListFilter, page, pageSize int) ([]domain.ManualCredit, int64, domain.ManualCreditSummary, error)
	ListManualCreditsForExport(ctx context.Context, filter domain.FinanceListFilter) ([]domain.ManualCredit, error)
	ListFinancialOperationsByCreditID(ctx context.Context, creditID int64) ([]domain.FinancialOperation, error)
	GetLedgerSummary(ctx context.Context, filter domain.LedgerFilter, today string) (*domain.LedgerSummary, error)
	ListLedgerDailyUsage(ctx context.Context, filter domain.LedgerFilter, page, pageSize int) ([]domain.LedgerDailyUsage, int64, domain.LedgerCostSummary, error)
	ListLedgerTransactions(ctx context.Context, filter domain.LedgerFilter, page, pageSize int) ([]domain.LedgerTransaction, int64, error)
	GetUserLedgerSnapshot(ctx context.Context, userID int64) (*domain.UserLedgerSnapshot, error)
}

type FinanceService struct {
	repo                 FinanceRepository
	authCacheInvalidator APIKeyAuthCacheInvalidator
	billingCacheService  *BillingCacheService
	now                  func() time.Time
}

func NewFinanceService(repo FinanceRepository) *FinanceService {
	return &FinanceService{
		repo: repo,
		now:  time.Now,
	}
}

func (s *FinanceService) SetBalanceCacheInvalidation(
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	billingCacheService *BillingCacheService,
) {
	if s == nil {
		return
	}
	s.authCacheInvalidator = authCacheInvalidator
	s.billingCacheService = billingCacheService
}

func (s *FinanceService) CreateManualCredit(
	ctx context.Context,
	operatorID int64,
	idempotencyKey string,
	req domain.ManualCreditRequest,
) (*domain.ManualCredit, error) {
	if operatorID <= 0 {
		return nil, infraerrors.Unauthorized("UNAUTHORIZED", "administrator authentication required")
	}
	normalizedKey, err := normalizeRequiredFinanceIdempotencyKey(idempotencyKey)
	if err != nil {
		return nil, err
	}
	input, err := domain.ParseManualCreditRequest(req)
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, errFinanceServiceUnavailable
	}

	var result *domain.ManualCredit
	err = s.repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		existingRecord, findErr := s.repo.FindManualCreditByIdempotencyKey(txCtx, operatorID, normalizedKey)
		if findErr != nil {
			return findErr
		}
		if existingRecord != nil {
			if !existingRecord.MatchesInput(input) {
				return ErrIdempotencyKeyConflict
			}
			record, getErr := s.repo.GetManualCreditByID(txCtx, existingRecord.ID)
			if getErr != nil {
				return getErr
			}
			result = record
			return nil
		}

		wallet, lockErr := s.repo.LockUserWallet(txCtx, input.UserID)
		if lockErr != nil {
			return lockErr
		}
		inserted, created, insertErr := s.repo.InsertManualCreditIfAbsent(txCtx, &domain.ManualCreditRecord{
			UserID:         input.UserID,
			PaidAmount:     input.PaidAmount,
			BonusAmount:    input.BonusAmount,
			Reason:         input.Reason,
			Reference:      input.Reference,
			Remark:         input.Remark,
			IdempotencyKey: normalizedKey,
			OperatorID:     operatorID,
		})
		if insertErr != nil {
			return insertErr
		}
		if !created {
			return s.resolveExistingManualCreditTx(txCtx, operatorID, normalizedKey, input, &result)
		}

		paidAfter := wallet.PaidBalance.Add(input.PaidAmount)
		bonusAfter := wallet.BonusBalance.Add(input.BonusAmount)
		balanceAfter := paidAfter.Add(bonusAfter)
		totalRechargedAfter := wallet.TotalRecharged.Add(input.PaidAmount).Add(input.BonusAmount)
		totalPaidRechargedAfter := wallet.TotalPaidRecharged.Add(input.PaidAmount)
		if boundsErr := validateFinanceWalletBounds(balanceAfter, bonusAfter, totalRechargedAfter, totalPaidRechargedAfter); boundsErr != nil {
			return boundsErr
		}

		reference := fmt.Sprintf("manual_credit:%d", inserted.ID)
		if setErr := s.repo.SetWalletContext(
			txCtx,
			domain.FinancialOperationTypeManualCredit,
			operatorID,
			input.Reason,
			reference,
		); setErr != nil {
			return setErr
		}
		if updateErr := s.repo.ApplyManualCreditBalance(
			txCtx,
			input.UserID,
			balanceAfter,
			bonusAfter,
			totalRechargedAfter,
			totalPaidRechargedAfter,
		); updateErr != nil {
			return updateErr
		}
		if opErr := s.repo.CreateFinancialOperation(txCtx, &domain.FinancialOperation{
			OperationType:  domain.FinancialOperationTypeManualCredit,
			OperatorID:     operatorID,
			TargetUserID:   input.UserID,
			ManualCreditID: inserted.ID,
			PaidDelta:      input.PaidAmount,
			BonusDelta:     input.BonusAmount,
			PaidBefore:     wallet.PaidBalance,
			BonusBefore:    wallet.BonusBalance,
			PaidAfter:      paidAfter,
			BonusAfter:     bonusAfter,
			Reason:         input.Reason,
			CreatedAt:      inserted.CreatedAt,
		}); opErr != nil {
			return opErr
		}
		record, getErr := s.repo.GetManualCreditByID(txCtx, inserted.ID)
		if getErr != nil {
			return getErr
		}
		result = record
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.invalidateFinanceUserCache(ctx, input.UserID)
	return result, nil
}

func (s *FinanceService) resolveExistingManualCreditTx(
	ctx context.Context,
	operatorID int64,
	key string,
	input domain.ManualCreditInput,
	result **domain.ManualCredit,
) error {
	existingRecord, err := s.repo.FindManualCreditByIdempotencyKey(ctx, operatorID, key)
	if err != nil {
		return err
	}
	if existingRecord == nil {
		return errors.New("manual credit idempotency conflict without existing record")
	}
	if !existingRecord.MatchesInput(input) {
		return ErrIdempotencyKeyConflict
	}
	record, err := s.repo.GetManualCreditByID(ctx, existingRecord.ID)
	if err != nil {
		return err
	}
	*result = record
	return nil
}

func (s *FinanceService) ReverseManualCredit(
	ctx context.Context,
	operatorID int64,
	creditID int64,
	reason string,
) (*domain.ManualCreditDetail, error) {
	return s.reverseManualCreditWithHook(ctx, operatorID, creditID, reason, nil)
}

type manualCreditReversalHook func(
	ctx context.Context,
	record *domain.ManualCreditRecord,
	reversal *domain.ManualCreditReversal,
	wallet *domain.FinanceUserWallet,
) error

func (s *FinanceService) reverseManualCreditWithHook(
	ctx context.Context,
	operatorID int64,
	creditID int64,
	reason string,
	hook manualCreditReversalHook,
) (*domain.ManualCreditDetail, error) {
	if operatorID <= 0 {
		return nil, infraerrors.Unauthorized("UNAUTHORIZED", "administrator authentication required")
	}
	if creditID <= 0 {
		return nil, ErrManualCreditNotFound
	}
	normalizedReason, err := domain.ParseFinanceReversalReason(reason)
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, errFinanceServiceUnavailable
	}

	var result *domain.ManualCreditDetail
	err = s.repo.RunInTransaction(ctx, func(txCtx context.Context) error {
		record, lockErr := s.repo.LockManualCredit(txCtx, creditID)
		if lockErr != nil {
			return lockErr
		}
		existingReversal, reversalErr := s.repo.GetReversalByManualCreditID(txCtx, creditID)
		if reversalErr != nil {
			return reversalErr
		}
		if existingReversal != nil {
			return ErrManualCreditAlreadyReversed
		}
		wallet, walletErr := s.repo.LockUserWallet(txCtx, record.UserID)
		if walletErr != nil {
			return walletErr
		}
		if wallet.PaidBalance.LessThan(record.PaidAmount) || wallet.BonusBalance.LessThan(record.BonusAmount) {
			return ErrInsufficientBalanceForReversal
		}

		createdAt := s.now().UTC()
		createdReversal, created, createErr := s.repo.CreateManualCreditReversalIfAbsent(txCtx, &domain.ManualCreditReversal{
			ManualCreditID: creditID,
			OperatorID:     operatorID,
			Reason:         normalizedReason,
			CreatedAt:      createdAt,
		})
		if createErr != nil {
			return createErr
		}
		if !created {
			return ErrManualCreditAlreadyReversed
		}

		paidAfter := wallet.PaidBalance.Sub(record.PaidAmount)
		bonusAfter := wallet.BonusBalance.Sub(record.BonusAmount)
		balanceAfter := paidAfter.Add(bonusAfter)
		if boundsErr := validateFinanceWalletBounds(balanceAfter, bonusAfter, wallet.TotalRecharged, wallet.TotalPaidRecharged); boundsErr != nil {
			return boundsErr
		}
		reference := fmt.Sprintf("manual_credit:%d:reversal:%d", creditID, createdReversal.ID)
		if setErr := s.repo.SetWalletContext(
			txCtx,
			domain.FinancialOperationTypeManualCreditReverse,
			operatorID,
			normalizedReason,
			reference,
		); setErr != nil {
			return setErr
		}
		if updateErr := s.repo.ApplyManualCreditReversalBalance(txCtx, record.UserID, balanceAfter, bonusAfter); updateErr != nil {
			return updateErr
		}
		reversalID := createdReversal.ID
		if opErr := s.repo.CreateFinancialOperation(txCtx, &domain.FinancialOperation{
			OperationType:  domain.FinancialOperationTypeManualCreditReverse,
			OperatorID:     operatorID,
			TargetUserID:   record.UserID,
			ManualCreditID: creditID,
			ReversalID:     &reversalID,
			PaidDelta:      record.PaidAmount.Neg(),
			BonusDelta:     record.BonusAmount.Neg(),
			PaidBefore:     wallet.PaidBalance,
			BonusBefore:    wallet.BonusBalance,
			PaidAfter:      paidAfter,
			BonusAfter:     bonusAfter,
			Reason:         normalizedReason,
			CreatedAt:      createdReversal.CreatedAt,
		}); opErr != nil {
			return opErr
		}
		if hook != nil {
			if hookErr := hook(txCtx, record, createdReversal, wallet); hookErr != nil {
				return hookErr
			}
		}
		detail, detailErr := s.getManualCreditDetailWithRepo(txCtx, creditID)
		if detailErr != nil {
			return detailErr
		}
		result = detail
		return nil
	})
	if err != nil {
		return nil, err
	}
	if result != nil {
		s.invalidateFinanceUserCache(ctx, result.Record.UserID)
	}
	return result, nil
}

func (s *FinanceService) GetManualCreditDetail(ctx context.Context, creditID int64) (*domain.ManualCreditDetail, error) {
	if creditID <= 0 {
		return nil, ErrManualCreditNotFound
	}
	if s == nil || s.repo == nil {
		return nil, errFinanceServiceUnavailable
	}
	return s.getManualCreditDetailWithRepo(ctx, creditID)
}

func (s *FinanceService) getManualCreditDetailWithRepo(ctx context.Context, creditID int64) (*domain.ManualCreditDetail, error) {
	record, err := s.repo.GetManualCreditByID(ctx, creditID)
	if err != nil {
		return nil, err
	}
	operations, err := s.repo.ListFinancialOperationsByCreditID(ctx, creditID)
	if err != nil {
		return nil, err
	}
	return buildManualCreditDetail(record, operations)
}

func (s *FinanceService) ListManualCredits(ctx context.Context, filter domain.FinanceListFilter) (*domain.ManualCreditListResult, error) {
	normalizedFilter, err := domain.ValidateFinanceListFilter(filter)
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, errFinanceServiceUnavailable
	}
	items, total, summary, err := s.repo.ListManualCredits(ctx, normalizedFilter, normalizedFilter.Page, normalizedFilter.PageSize)
	if err != nil {
		return nil, err
	}
	pages := int(math.Ceil(float64(total) / float64(normalizedFilter.PageSize)))
	if pages < 1 {
		pages = 1
	}
	if items == nil {
		items = []domain.ManualCredit{}
	}
	summary.Count = total
	return &domain.ManualCreditListResult{
		Items:    items,
		Total:    total,
		Page:     normalizedFilter.Page,
		PageSize: normalizedFilter.PageSize,
		Pages:    pages,
		Summary:  summary,
	}, nil
}

func (s *FinanceService) ExportManualCredits(ctx context.Context, filter domain.FinanceListFilter) ([]domain.ManualCredit, error) {
	normalizedFilter, err := domain.ValidateFinanceListFilter(filter)
	if err != nil {
		return nil, err
	}
	if s == nil || s.repo == nil {
		return nil, errFinanceServiceUnavailable
	}
	items, err := s.repo.ListManualCreditsForExport(ctx, normalizedFilter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []domain.ManualCredit{}
	}
	return items, nil
}

func (s *FinanceService) invalidateFinanceUserCache(ctx context.Context, userID int64) {
	if s == nil || userID <= 0 {
		return
	}
	if s.authCacheInvalidator == nil && s.billingCacheService == nil {
		return
	}
	cacheCtx := ctx
	if ctx != nil {
		var cancel context.CancelFunc
		cacheCtx, cancel = context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
	} else {
		cacheCtx = context.Background()
	}
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(cacheCtx, userID)
	}
	if s.billingCacheService != nil {
		_ = s.billingCacheService.InvalidateUserBalance(cacheCtx, userID)
	}
}

func normalizeRequiredFinanceIdempotencyKey(raw string) (string, error) {
	key, err := NormalizeIdempotencyKey(raw)
	if err != nil {
		return "", err
	}
	if key == "" {
		return "", ErrIdempotencyKeyRequired
	}
	return key, nil
}

func validateFinanceWalletBounds(balance, bonus, totalRecharged, totalPaidRecharged decimal.Decimal) error {
	if bonus.IsNegative() {
		return domain.ErrFinanceAmountInvalid
	}
	limit := domain.MaxFinanceAmount()
	if balance.GreaterThan(limit) || totalRecharged.GreaterThan(limit) || totalPaidRecharged.GreaterThan(limit) {
		return domain.ErrFinanceAmountOutOfRange
	}
	return nil
}

func buildManualCreditDetail(record *domain.ManualCredit, operations []domain.FinancialOperation) (*domain.ManualCreditDetail, error) {
	if record == nil {
		return nil, ErrManualCreditNotFound
	}
	if len(operations) == 0 {
		return nil, fmt.Errorf("manual credit %d has no financial operations", record.ID)
	}
	var creation *domain.FinancialOperation
	for i := range operations {
		if operations[i].OperationType == domain.FinancialOperationTypeManualCredit {
			creation = &operations[i]
			break
		}
	}
	if creation == nil {
		return nil, fmt.Errorf("manual credit %d creation operation not found", record.ID)
	}
	return &domain.ManualCreditDetail{
		Record: *record,
		Before: domain.BalanceSnapshot{
			Balance:      creation.PaidBefore.Add(creation.BonusBefore),
			PaidBalance:  creation.PaidBefore,
			BonusBalance: creation.BonusBefore,
		},
		After: domain.BalanceSnapshot{
			Balance:      creation.PaidAfter.Add(creation.BonusAfter),
			PaidBalance:  creation.PaidAfter,
			BonusBalance: creation.BonusAfter,
		},
		Operations: operations,
	}, nil
}
