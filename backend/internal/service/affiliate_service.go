package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

var (
	ErrAffiliateProfileNotFound = infraerrors.NotFound("AFFILIATE_PROFILE_NOT_FOUND", "affiliate profile not found")
	ErrAffiliateCodeInvalid     = infraerrors.BadRequest("AFFILIATE_CODE_INVALID", "invalid affiliate code")
	ErrAffiliateCodeTaken       = infraerrors.Conflict("AFFILIATE_CODE_TAKEN", "affiliate code already in use")
	ErrAffiliateAlreadyBound    = infraerrors.Conflict("AFFILIATE_ALREADY_BOUND", "affiliate inviter already bound")
	ErrAffiliateMinimumTransfer = infraerrors.BadRequest("AFFILIATE_MINIMUM_TRANSFER", "amount below minimum transfer")
	ErrAffiliateQuotaEmpty      = infraerrors.BadRequest("AFFILIATE_QUOTA_EMPTY", "no affiliate quota available to transfer")

	ErrAffiliateQuotaInsufficient     = infraerrors.BadRequest("AFFILIATE_QUOTA_INSUFFICIENT", "insufficient available affiliate quota")
	ErrAffiliateWithdrawAmountInvalid = infraerrors.BadRequest("AFFILIATE_WITHDRAW_AMOUNT_INVALID", "invalid offline withdrawal amount")
	ErrAffiliateRebateNotFound        = infraerrors.NotFound("AFFILIATE_REBATE_NOT_FOUND", "affiliate rebate not found")
	ErrAffiliateReverseReasonRequired = infraerrors.BadRequest("AFFILIATE_REVERSE_REASON_REQUIRED", "reverse reason is required")
)

const (
	affiliateInviteesLimit = 100
	// AffiliateCodeMinLength / AffiliateCodeMaxLength bound both system-generated
	// 12-char codes and admin-customized codes (e.g. "VIP2026").
	AffiliateCodeMinLength = 4
	AffiliateCodeMaxLength = 32
)

// affiliateCodeValidChar accepts uppercase letters, digits, underscore and dash.
// All input passes through strings.ToUpper before validation, so lowercase from
// users is normalized — admins may supply mixed case in their UI.
var affiliateCodeValidChar = func() [256]bool {
	var tbl [256]bool
	for c := byte('A'); c <= 'Z'; c++ {
		tbl[c] = true
	}
	for c := byte('0'); c <= '9'; c++ {
		tbl[c] = true
	}
	tbl['_'] = true
	tbl['-'] = true
	return tbl
}()

// isValidAffiliateCodeFormat validates code format for both binding (user input)
// and admin updates. Caller is expected to upper-case the input first.
func isValidAffiliateCodeFormat(code string) bool {
	if len(code) < AffiliateCodeMinLength || len(code) > AffiliateCodeMaxLength {
		return false
	}
	for i := 0; i < len(code); i++ {
		if !affiliateCodeValidChar[code[i]] {
			return false
		}
	}
	return true
}

type AffiliateSummary struct {
	MinimumTransfer      float64
	AffFreezeHours       *int
	ThawNextDay          float64
	UserID               int64     `json:"user_id"`
	AffCode              string    `json:"aff_code"`
	AffCodeCustom        bool      `json:"aff_code_custom"`
	AffRebateRatePercent *float64  `json:"aff_rebate_rate_percent,omitempty"`
	InviterID            *int64    `json:"inviter_id,omitempty"`
	AffCount             int       `json:"aff_count"`
	AffQuota             float64   `json:"aff_quota"`
	AffFrozenQuota       float64   `json:"aff_frozen_quota"`
	AffDebtQuota         float64   `json:"aff_debt_quota"`
	AffHistoryQuota      float64   `json:"aff_history_quota"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type AffiliateInvitee struct {
	UserID      int64      `json:"user_id"`
	Email       string     `json:"email"`
	Username    string     `json:"username"`
	CreatedAt   *time.Time `json:"created_at,omitempty"`
	TotalRebate float64    `json:"total_rebate"`
}

type AffiliateDetail struct {
	MinimumTransfer float64 `json:"minimum_transfer"`
	ThawNextDay     float64 `json:"thaw_next_day"`
	UserID          int64   `json:"user_id"`
	AffCode         string  `json:"aff_code"`
	InviterID       *int64  `json:"inviter_id,omitempty"`
	AffCount        int     `json:"aff_count"`
	AffQuota        float64 `json:"aff_quota"`
	AffFrozenQuota  float64 `json:"aff_frozen_quota"`
	AffDebtQuota    float64 `json:"aff_debt_quota"`
	AffHistoryQuota float64 `json:"aff_history_quota"`
	// EffectiveRebateRatePercent 是当前用户作为邀请人时实际生效的返利比例：
	// 优先用户自己的专属比例（aff_rebate_rate_percent），否则回退到全局比例。
	// 用于在用户的 /affiliate 页面直观展示「分享后能拿到多少」。
	EffectiveRebateRatePercent float64            `json:"effective_rebate_rate_percent"`
	Invitees                   []AffiliateInvitee `json:"invitees"`
}

type AffiliateRepository interface {
	EnsureUserAffiliate(ctx context.Context, userID int64) (*AffiliateSummary, error)
	GetAffiliateByCode(ctx context.Context, code string) (*AffiliateSummary, error)
	BindInviter(ctx context.Context, userID, inviterID int64) (bool, error)
	AccrueQuota(ctx context.Context, inviterID, inviteeUserID int64, amount float64, freezeHours int, sourceOrderID *int64) (bool, error)
	AccrueRebate(ctx context.Context, params AffiliateAccrualParams) (bool, error)
	ReverseRebate(ctx context.Context, params AffiliateReverseParams) (*AffiliateReverseResult, error)
	GetAffiliateRebateByID(ctx context.Context, rebateID int64) (*AffiliateRebateSnapshot, error)
	GetAffiliateRebateBySourceKey(ctx context.Context, sourceKey string) (*AffiliateRebateSnapshot, error)
	GetAccruedRebateFromInvitee(ctx context.Context, inviterID, inviteeUserID int64) (float64, error)
	ThawFrozenQuota(ctx context.Context, userID int64) (float64, error)
	TransferQuotaToBalance(ctx context.Context, userID int64) (float64, float64, error)
	WithdrawQuota(ctx context.Context, userID int64, amount float64, operationID string) (*AffiliateWithdrawResult, error)
	ListInvitees(ctx context.Context, inviterID int64, limit int) ([]AffiliateInvitee, error)

	// 管理端：用户级专属配置
	UpdateUserAffCode(ctx context.Context, userID int64, newCode string) error
	ResetUserAffCode(ctx context.Context, userID int64) (string, error)
	SetUserRebateRate(ctx context.Context, userID int64, ratePercent *float64) error
	BatchSetUserRebateRate(ctx context.Context, userIDs []int64, ratePercent *float64) error
	ListUsersWithCustomSettings(ctx context.Context, filter AffiliateAdminFilter) ([]AffiliateAdminEntry, int64, error)
	ListAffiliateInviteRecords(ctx context.Context, filter AffiliateRecordFilter) ([]AffiliateInviteRecord, int64, error)
	ListAffiliateRebateRecords(ctx context.Context, filter AffiliateRecordFilter) ([]AffiliateRebateRecord, int64, error)
	ListAffiliateTransferRecords(ctx context.Context, filter AffiliateRecordFilter) ([]AffiliateTransferRecord, int64, error)
	GetAffiliateUserOverview(ctx context.Context, userID int64) (*AffiliateUserOverview, error)
}

type AffiliateUserSettingsUpdate struct {
	FreezeHours       *int
	UpdateFreeze      bool
	AffCode           *string
	RebateRatePercent *float64
	UpdateRebateRate  bool
}

type AffiliateUserSettingsUpdater interface {
	UpdateUserSettings(ctx context.Context, userID int64, update AffiliateUserSettingsUpdate) error
}

func NormalizeAffiliateUserIDs(userIDs []int64) []int64 {
	seen := make(map[int64]struct{}, len(userIDs))
	normalized := make([]int64, 0, len(userIDs))
	for _, userID := range userIDs {
		if userID <= 0 {
			continue
		}
		if _, exists := seen[userID]; exists {
			continue
		}
		seen[userID] = struct{}{}
		normalized = append(normalized, userID)
	}
	return normalized
}

// AffiliateAdminFilter 列表筛选条件
type AffiliateAdminFilter struct {
	Search   string
	Page     int
	PageSize int
}

// AffiliateAdminEntry 专属用户列表条目
type AffiliateAdminEntry struct {
	AffFreezeHours       *int     `json:"aff_freeze_hours"`
	UserID               int64    `json:"user_id"`
	Email                string   `json:"email"`
	Username             string   `json:"username"`
	AffCode              string   `json:"aff_code"`
	AffCodeCustom        bool     `json:"aff_code_custom"`
	AffRebateRatePercent *float64 `json:"aff_rebate_rate_percent,omitempty"`
	AffCount             int      `json:"aff_count"`
}

type AffiliateRecordFilter struct {
	Search     string
	Page       int
	PageSize   int
	StartAt    *time.Time
	EndAt      *time.Time
	SortBy     string
	SortDesc   bool
	SourceType string
	Status     string
	InviterID  *int64
}

type AffiliateInviteRecord struct {
	InviterID       int64     `json:"inviter_id"`
	InviterEmail    string    `json:"inviter_email"`
	InviterUsername string    `json:"inviter_username"`
	InviteeID       int64     `json:"invitee_id"`
	InviteeEmail    string    `json:"invitee_email"`
	InviteeUsername string    `json:"invitee_username"`
	AffCode         string    `json:"aff_code"`
	TotalRebate     float64   `json:"total_rebate"`
	CreatedAt       time.Time `json:"created_at"`
}

// AffiliateRebateRecord 是一笔返利入账流水。非订单来源（兑换码、管理员充值）
// 的流水没有订单信息，OrderID/OrderAmount/PayAmount 为 nil；被邀请人账号被删除时
// InviteeID 为 nil。source_type 为 legacy 时表示升级前未关联来源的流水。
type AffiliateRebateRecord struct {
	ScheduledThawAt *time.Time `json:"scheduled_thaw_at"`
	ThawedAt        *time.Time `json:"thawed_at"`
	FrozenAmount    float64    `json:"frozen_amount"`
	RebateID        *int64     `json:"rebate_id"`
	SourceType      string     `json:"source_type"`
	SourceID        *int64     `json:"source_id"`
	SourceKey       string     `json:"source_key"`
	BaseAmount      float64    `json:"base_amount"`
	RatePercent     float64    `json:"rate_percent"`
	OrderID         *int64     `json:"order_id"`
	OutTradeNo      string     `json:"out_trade_no"`
	InviterID       int64      `json:"inviter_id"`
	InviterEmail    string     `json:"inviter_email"`
	InviterUsername string     `json:"inviter_username"`
	InviteeID       *int64     `json:"invitee_id"`
	InviteeEmail    string     `json:"invitee_email"`
	InviteeUsername string     `json:"invitee_username"`
	OrderAmount     *float64   `json:"order_amount"`
	PayAmount       *float64   `json:"pay_amount"`
	RebateAmount    float64    `json:"rebate_amount"`
	ReversedAmount  float64    `json:"reversed_amount"`
	Status          string     `json:"status"`
	ReversedAt      *time.Time `json:"reversed_at"`
	ReverseReason   string     `json:"reverse_reason"`
	PaymentType     string     `json:"payment_type"`
	OrderStatus     string     `json:"order_status"`
	CreatedAt       time.Time  `json:"created_at"`
}

type AffiliateAccrualParams struct {
	InviterID    int64
	InviteeID    int64
	SourceType   string
	SourceID     *int64
	SourceKey    string
	BaseAmount   float64
	RatePercent  float64
	RebateAmount float64
	FreezeHours  int
}

type AffiliateReverseParams struct {
	RebateID    int64
	TargetTotal float64
	Reason      string
	OperatorID  int64
}

type AffiliateRebateSnapshot struct {
	ID             int64
	InviterID      int64
	InviteeID      *int64
	SourceType     string
	SourceKey      string
	BaseAmount     float64
	RatePercent    float64
	RebateAmount   float64
	ReversedAmount float64
	Status         string
}

type AffiliateReverseResult struct {
	RebateID          int64      `json:"rebate_id"`
	Status            string     `json:"status"`
	RebateAmount      float64    `json:"rebate_amount"`
	ReversedDelta     float64    `json:"reversed_delta"`
	ReversedTotal     float64    `json:"reversed_total"`
	RemainingAmount   float64    `json:"remaining_amount"`
	DeductedFrozen    float64    `json:"deducted_frozen"`
	DeductedAvailable float64    `json:"deducted_available"`
	DeductedBalance   float64    `json:"deducted_balance"`
	AddedDebt         float64    `json:"added_debt"`
	Replayed          bool       `json:"replayed"`
	AvailableAfter    float64    `json:"available_after"`
	FrozenAfter       float64    `json:"frozen_after"`
	DebtAfter         float64    `json:"debt_after"`
	BalanceAfter      float64    `json:"balance_after"`
	ReversedAt        *time.Time `json:"reversed_at,omitempty"`
}

// AffiliateTransferRecord 是一笔返利额度流出：Action 为 transfer（用户转入余额）
// 或 withdraw（管理员登记的线下提现）。
type AffiliateTransferRecord struct {
	LedgerID            int64     `json:"ledger_id"`
	Action              string    `json:"action"`
	UserID              int64     `json:"user_id"`
	UserEmail           string    `json:"user_email"`
	Username            string    `json:"username"`
	Amount              float64   `json:"amount"`
	BalanceAfter        *float64  `json:"balance_after,omitempty"`
	AvailableQuotaAfter *float64  `json:"available_quota_after,omitempty"`
	FrozenQuotaAfter    *float64  `json:"frozen_quota_after,omitempty"`
	HistoryQuotaAfter   *float64  `json:"history_quota_after,omitempty"`
	SnapshotAvailable   bool      `json:"snapshot_available"`
	CurrentBalance      float64   `json:"-"`
	RemainingQuota      float64   `json:"-"`
	FrozenQuota         float64   `json:"-"`
	HistoryQuota        float64   `json:"-"`
	CreatedAt           time.Time `json:"created_at"`
}

// AffiliateWithdrawResult 是线下提现登记完成后的流水 ID 与额度快照。
// Replayed 表示本次请求命中了同一幂等标识的已有登记，返回的是首次登记的结果。
type AffiliateWithdrawResult struct {
	LedgerID            int64   `json:"ledger_id"`
	UserID              int64   `json:"user_id"`
	Amount              float64 `json:"amount"`
	AvailableQuotaAfter float64 `json:"available_quota_after"`
	FrozenQuotaAfter    float64 `json:"frozen_quota_after"`
	HistoryQuotaAfter   float64 `json:"history_quota_after"`
	Replayed            bool    `json:"-"`
}

type AffiliateUserOverview struct {
	UserID              int64   `json:"user_id"`
	Email               string  `json:"email"`
	Username            string  `json:"username"`
	AffCode             string  `json:"aff_code"`
	RebateRatePercent   float64 `json:"rebate_rate_percent"`
	RebateRateCustom    bool    `json:"-"`
	InvitedCount        int     `json:"invited_count"`
	RebatedInviteeCount int     `json:"rebated_invitee_count"`
	AvailableQuota      float64 `json:"available_quota"`
	FrozenQuota         float64 `json:"frozen_quota"`
	Balance             float64 `json:"balance"`
	DebtQuota           float64 `json:"debt_quota"`
	HistoryQuota        float64 `json:"history_quota"`
}

type AffiliateService struct {
	repo                 AffiliateRepository
	settingService       *SettingService
	authCacheInvalidator APIKeyAuthCacheInvalidator
	billingCacheService  *BillingCacheService
}

func NewAffiliateService(repo AffiliateRepository, settingService *SettingService, authCacheInvalidator APIKeyAuthCacheInvalidator, billingCacheService *BillingCacheService) *AffiliateService {
	return &AffiliateService{
		repo:                 repo,
		settingService:       settingService,
		authCacheInvalidator: authCacheInvalidator,
		billingCacheService:  billingCacheService,
	}
}

// IsEnabled reports whether the affiliate (邀请返利) feature is turned on.
func (s *AffiliateService) IsEnabled(ctx context.Context) bool {
	if s == nil || s.settingService == nil {
		return AffiliateEnabledDefault
	}
	return s.settingService.IsAffiliateEnabled(ctx)
}

func (s *AffiliateService) EnsureUserAffiliate(ctx context.Context, userID int64) (*AffiliateSummary, error) {
	if userID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_USER", "invalid user")
	}
	if s == nil || s.repo == nil {
		return nil, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	return s.repo.EnsureUserAffiliate(ctx, userID)
}

func (s *AffiliateService) GetAffiliateDetail(ctx context.Context, userID int64) (*AffiliateDetail, error) {
	// Lazy thaw: move any matured frozen quota to available before reading.
	if s != nil && s.repo != nil {
		if _, err := s.repo.ThawFrozenQuota(ctx, userID); err != nil {
			return nil, err
		}
	}

	summary, err := s.EnsureUserAffiliate(ctx, userID)
	if err != nil {
		return nil, err
	}
	invitees, err := s.listInvitees(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &AffiliateDetail{
		UserID:                     summary.UserID,
		AffCode:                    summary.AffCode,
		InviterID:                  summary.InviterID,
		AffCount:                   summary.AffCount,
		AffQuota:                   summary.AffQuota,
		ThawNextDay:                summary.ThawNextDay,
		MinimumTransfer:            summary.MinimumTransfer,
		AffFrozenQuota:             summary.AffFrozenQuota,
		AffDebtQuota:               summary.AffDebtQuota,
		AffHistoryQuota:            summary.AffHistoryQuota,
		EffectiveRebateRatePercent: s.resolveRebateRatePercent(ctx, summary),
		Invitees:                   invitees,
	}, nil
}

func (s *AffiliateService) BindInviterByCode(ctx context.Context, userID int64, rawCode string) error {
	code := strings.ToUpper(strings.TrimSpace(rawCode))
	if code == "" {
		return nil
	}
	if s == nil || s.repo == nil {
		return infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	// 总开关关闭时，注册阶段静默忽略 aff 参数（不报错，避免阻断注册流程）
	if !s.IsEnabled(ctx) {
		return nil
	}
	if !isValidAffiliateCodeFormat(code) {
		return ErrAffiliateCodeInvalid
	}

	selfSummary, err := s.repo.EnsureUserAffiliate(ctx, userID)
	if err != nil {
		return err
	}
	if selfSummary.InviterID != nil {
		return nil
	}

	inviterSummary, err := s.repo.GetAffiliateByCode(ctx, code)
	if err != nil {
		if errors.Is(err, ErrAffiliateProfileNotFound) {
			return ErrAffiliateCodeInvalid
		}
		return err
	}
	if inviterSummary == nil || inviterSummary.UserID <= 0 || inviterSummary.UserID == userID {
		return ErrAffiliateCodeInvalid
	}

	bound, err := s.repo.BindInviter(ctx, userID, inviterSummary.UserID)
	if err != nil {
		return err
	}
	if !bound {
		return ErrAffiliateAlreadyBound
	}
	return nil
}

func (s *AffiliateService) AccrueInviteRebate(ctx context.Context, inviteeUserID int64, baseRechargeAmount float64) (float64, error) {
	return s.accrueInviteRebate(ctx, inviteeUserID, baseRechargeAmount, "", 0, "")
}

func (s *AffiliateService) AccrueInviteRebateForOrder(ctx context.Context, inviteeUserID int64, baseRechargeAmount float64, sourceOrderID *int64) (float64, error) {
	if sourceOrderID == nil || *sourceOrderID <= 0 {
		return s.accrueInviteRebate(ctx, inviteeUserID, baseRechargeAmount, "", 0, "")
	}
	return s.accrueInviteRebate(
		ctx,
		inviteeUserID,
		baseRechargeAmount,
		"topup",
		*sourceOrderID,
		fmt.Sprintf("topup:%d", *sourceOrderID),
	)
}

func (s *AffiliateService) AccrueInviteRebateForRedeem(ctx context.Context, inviteeUserID int64, baseRechargeAmount float64, redeemCodeID int64) (float64, error) {
	if redeemCodeID <= 0 {
		return 0, nil
	}
	return s.accrueInviteRebate(
		ctx,
		inviteeUserID,
		baseRechargeAmount,
		"redeem",
		redeemCodeID,
		fmt.Sprintf("redeem:%d", redeemCodeID),
	)
}

func (s *AffiliateService) AccrueInviteRebateForAdminCredit(ctx context.Context, inviteeUserID int64, baseRechargeAmount float64, adjustmentID int64) (float64, error) {
	if adjustmentID <= 0 {
		return 0, nil
	}
	if s.settingService != nil && !s.settingService.IsAffiliateAdminRechargeEnabled(ctx) {
		return 0, nil
	}
	return s.accrueInviteRebate(
		ctx,
		inviteeUserID,
		baseRechargeAmount,
		"admin_credit",
		adjustmentID,
		fmt.Sprintf("admin_credit:%d", adjustmentID),
	)
}

func (s *AffiliateService) accrueInviteRebate(ctx context.Context, inviteeUserID int64, baseRechargeAmount float64, sourceType string, sourceID int64, sourceKey string) (float64, error) {
	if s == nil || s.repo == nil {
		return 0, nil
	}
	if inviteeUserID <= 0 || baseRechargeAmount <= 0 || math.IsNaN(baseRechargeAmount) || math.IsInf(baseRechargeAmount, 0) {
		return 0, nil
	}
	// 总开关关闭时，新充值不再产生返利
	if !s.IsEnabled(ctx) {
		return 0, nil
	}

	inviteeSummary, err := s.repo.EnsureUserAffiliate(ctx, inviteeUserID)
	if err != nil {
		return 0, err
	}
	if inviteeSummary.InviterID == nil || *inviteeSummary.InviterID <= 0 {
		return 0, nil
	}

	// 加载邀请人 profile，优先使用专属比例（覆盖全局）
	inviterSummary, err := s.repo.EnsureUserAffiliate(ctx, *inviteeSummary.InviterID)
	if err != nil {
		return 0, err
	}
	// 有效期检查：超过返利有效期后不再产生返利
	if s.settingService != nil {
		if durationDays := s.settingService.GetAffiliateRebateDurationDays(ctx); durationDays > 0 {
			if time.Now().After(inviteeSummary.CreatedAt.AddDate(0, 0, durationDays)) {
				return 0, nil
			}
		}
	}

	rebateRatePercent := s.resolveRebateRatePercent(ctx, inviterSummary)
	rebate := roundTo(baseRechargeAmount*(rebateRatePercent/100), 8)
	if rebate <= 0 {
		return 0, nil
	}

	// 单人上限检查：精确截断到剩余额度
	if s.settingService != nil {
		if perInviteeCap := s.settingService.GetAffiliateRebatePerInviteeCap(ctx); perInviteeCap > 0 {
			existing, err := s.repo.GetAccruedRebateFromInvitee(ctx, *inviteeSummary.InviterID, inviteeUserID)
			if err != nil {
				return 0, err
			}
			if existing >= perInviteeCap {
				return 0, nil
			}
			if remaining := perInviteeCap - existing; rebate > remaining {
				rebate = roundTo(remaining, 8)
			}
		}
	}

	var freezeHours int
	if s.settingService != nil {
		freezeHours = s.settingService.GetAffiliateRebateFreezeHours(ctx)
	}
	if inviterSummary != nil && inviterSummary.AffFreezeHours != nil {
		freezeHours = *inviterSummary.AffFreezeHours
	}

	if sourceType == "" || sourceKey == "" {
		applied, err := s.repo.AccrueQuota(ctx, *inviteeSummary.InviterID, inviteeUserID, rebate, freezeHours, nil)
		if err != nil {
			return 0, err
		}
		if !applied {
			return 0, nil
		}
		return rebate, nil
	}

	var sourceIDPtr *int64
	if sourceID > 0 {
		sourceIDPtr = &sourceID
	}
	applied, err := s.repo.AccrueRebate(ctx, AffiliateAccrualParams{
		InviterID:    *inviteeSummary.InviterID,
		InviteeID:    inviteeUserID,
		SourceType:   sourceType,
		SourceID:     sourceIDPtr,
		SourceKey:    sourceKey,
		BaseAmount:   baseRechargeAmount,
		RatePercent:  rebateRatePercent,
		RebateAmount: rebate,
		FreezeHours:  freezeHours,
	})
	if err != nil {
		return 0, err
	}
	if !applied {
		return 0, nil
	}
	return rebate, nil
}

// resolveRebateRatePercent returns the inviter's exclusive rate when set,
// otherwise the global setting value (clamped to [Min, Max]).
func (s *AffiliateService) resolveRebateRatePercent(ctx context.Context, inviter *AffiliateSummary) float64 {
	if inviter != nil && inviter.AffRebateRatePercent != nil {
		v := *inviter.AffRebateRatePercent
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return s.globalRebateRatePercent(ctx)
		}
		return clampAffiliateRebateRate(v)
	}
	return s.globalRebateRatePercent(ctx)
}

// globalRebateRatePercent reads the system-wide rebate rate via SettingService,
// returning the documented default when SettingService is unavailable.
func (s *AffiliateService) globalRebateRatePercent(ctx context.Context) float64 {
	if s == nil || s.settingService == nil {
		return AffiliateRebateRateDefault
	}
	return s.settingService.GetAffiliateRebateRatePercent(ctx)
}

func (s *AffiliateService) TransferAffiliateQuota(ctx context.Context, userID int64) (float64, float64, error) {
	if s == nil || s.repo == nil {
		return 0, 0, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}

	transferred, balance, err := s.repo.TransferQuotaToBalance(ctx, userID)
	if err != nil {
		return 0, 0, err
	}
	if transferred > 0 {
		s.invalidateAffiliateCaches(ctx, userID)
	}
	return transferred, balance, nil
}

func (s *AffiliateService) listInvitees(ctx context.Context, inviterID int64) ([]AffiliateInvitee, error) {
	if s == nil || s.repo == nil {
		return nil, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	invitees, err := s.repo.ListInvitees(ctx, inviterID, affiliateInviteesLimit)
	if err != nil {
		return nil, err
	}
	for i := range invitees {
		invitees[i].Email = maskEmail(invitees[i].Email)
	}
	return invitees, nil
}

func roundTo(v float64, scale int) float64 {
	factor := math.Pow10(scale)
	return math.Round(v*factor) / factor
}

func maskEmail(email string) string {
	email = strings.TrimSpace(email)
	if email == "" {
		return ""
	}
	at := strings.Index(email, "@")
	if at <= 0 || at >= len(email)-1 {
		return "***"
	}

	local := email[:at]
	domain := email[at+1:]
	dot := strings.LastIndex(domain, ".")

	maskedLocal := maskSegment(local)
	if dot <= 0 || dot >= len(domain)-1 {
		return maskedLocal + "@" + maskSegment(domain)
	}

	domainName := domain[:dot]
	tld := domain[dot:]
	return maskedLocal + "@" + maskSegment(domainName) + tld
}

func maskSegment(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return "***"
	}
	if len(r) == 1 {
		return string(r[0]) + "***"
	}
	return string(r[0]) + "***"
}

func (s *AffiliateService) invalidateAffiliateCaches(ctx context.Context, userID int64) {
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, userID)
	}
	if s.billingCacheService != nil {
		if err := s.billingCacheService.InvalidateUserBalance(ctx, userID); err != nil {
			logger.LegacyPrintf("service.affiliate", "[Affiliate] Failed to invalidate billing cache for user %d: %v", userID, err)
		}
	}
}

// =========================
// Admin: 专属配置管理
// =========================

// validateExclusiveRate ensures a per-user override is finite and within
// [Min, Max]. nil is always valid (means "clear / fall back to global").
func validateExclusiveRate(ratePercent *float64) error {
	if ratePercent == nil {
		return nil
	}
	v := *ratePercent
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return infraerrors.BadRequest("INVALID_RATE", "invalid rebate rate")
	}
	if v < AffiliateRebateRateMin || v > AffiliateRebateRateMax {
		return infraerrors.BadRequest("INVALID_RATE", "rebate rate out of range")
	}
	return nil
}

// AdminUpdateUserAffCode 管理员改写用户的邀请码（专属邀请码）。
func (s *AffiliateService) AdminUpdateUserAffCode(ctx context.Context, userID int64, rawCode string) error {
	if s == nil || s.repo == nil {
		return infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	code := strings.ToUpper(strings.TrimSpace(rawCode))
	if !isValidAffiliateCodeFormat(code) {
		return ErrAffiliateCodeInvalid
	}
	return s.repo.UpdateUserAffCode(ctx, userID, code)
}

func (s *AffiliateService) AdminUpdateUserSettings(ctx context.Context, userID int64, rawCode *string, ratePercent *float64, clearRate bool) error {
	return s.AdminUpdateUserPolicy(ctx, userID, rawCode, ratePercent, clearRate, nil, false)
}

func (s *AffiliateService) AdminUpdateUserPolicy(ctx context.Context, userID int64, rawCode *string, ratePercent *float64, clearRate bool, freezeHours *int, clearFreeze bool) error {
	if s == nil || s.repo == nil {
		return infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	if userID <= 0 {
		return ErrUserNotFound
	}
	if freezeHours != nil && (*freezeHours < 0 || *freezeHours > AffiliateRebateFreezeHoursMax) {
		return infraerrors.BadRequest("INVALID_FREEZE_HOURS", "invalid freeze hours")
	}
	update := AffiliateUserSettingsUpdate{FreezeHours: freezeHours, UpdateFreeze: clearFreeze || freezeHours != nil}
	if clearFreeze {
		update.FreezeHours = nil
	}
	if rawCode != nil {
		code := strings.ToUpper(strings.TrimSpace(*rawCode))
		if !isValidAffiliateCodeFormat(code) {
			return ErrAffiliateCodeInvalid
		}
		update.AffCode = &code
	}
	if ratePercent != nil {
		if err := validateExclusiveRate(ratePercent); err != nil {
			return err
		}
	}
	if clearRate {
		update.UpdateRebateRate = true
	} else if ratePercent != nil {
		rate := *ratePercent
		update.UpdateRebateRate = true
		update.RebateRatePercent = &rate
	}
	if update.AffCode == nil && !update.UpdateFreeze && !update.UpdateRebateRate {
		return nil
	}
	if updater, ok := s.repo.(AffiliateUserSettingsUpdater); ok {
		return updater.UpdateUserSettings(ctx, userID, update)
	}
	if update.AffCode != nil {
		if err := s.repo.UpdateUserAffCode(ctx, userID, *update.AffCode); err != nil {
			return err
		}
	}
	if update.UpdateRebateRate {
		if err := s.repo.SetUserRebateRate(ctx, userID, update.RebateRatePercent); err != nil {
			return err
		}
	}
	return nil
}

// AdminResetUserAffCode 重置用户邀请码为系统随机码。
func (s *AffiliateService) AdminResetUserAffCode(ctx context.Context, userID int64) (string, error) {
	if s == nil || s.repo == nil {
		return "", infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	return s.repo.ResetUserAffCode(ctx, userID)
}

// AdminSetUserRebateRate 设置/清除用户专属返利比例。ratePercent==nil 表示清除。
func (s *AffiliateService) AdminSetUserRebateRate(ctx context.Context, userID int64, ratePercent *float64) error {
	if s == nil || s.repo == nil {
		return infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	if err := validateExclusiveRate(ratePercent); err != nil {
		return err
	}
	return s.repo.SetUserRebateRate(ctx, userID, ratePercent)
}

// AdminBatchSetUserRebateRate 批量设置/清除用户专属返利比例。
func (s *AffiliateService) AdminBatchSetUserRebateRate(ctx context.Context, userIDs []int64, ratePercent *float64) error {
	if s == nil || s.repo == nil {
		return infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	if err := validateExclusiveRate(ratePercent); err != nil {
		return err
	}
	cleaned := NormalizeAffiliateUserIDs(userIDs)
	if len(cleaned) == 0 {
		return nil
	}
	return s.repo.BatchSetUserRebateRate(ctx, cleaned, ratePercent)
}

// AdminWithdrawQuota 登记一笔已在站外打款的线下提现：从用户可提取返利额度
// 中扣除 amount，并写入 action=withdraw 的流水。冻结期内的额度不可扣除。
// 金额按返利流水精度保留 8 位小数，舍入后必须为正。
//
// idempotencyKey 标识一次登记且必填：同一个键只扣减一次，重复请求在用户与金额
// 一致时返回首次登记的结果，不一致时返回 ErrIdempotencyKeyConflict。
func (s *AffiliateService) AdminWithdrawQuota(ctx context.Context, userID int64, amount float64, idempotencyKey string) (*AffiliateWithdrawResult, error) {
	if userID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_USER", "invalid user")
	}
	if s == nil || s.repo == nil {
		return nil, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	key, err := NormalizeIdempotencyKey(idempotencyKey)
	if err != nil {
		return nil, err
	}
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return nil, ErrAffiliateWithdrawAmountInvalid
	}
	amount = roundTo(amount, 8)
	if amount <= 0 || math.IsInf(amount, 0) {
		return nil, ErrAffiliateWithdrawAmountInvalid
	}
	return s.repo.WithdrawQuota(ctx, userID, amount, affiliateWithdrawOperationID(key))
}

// affiliateWithdrawOperationID 把线下提现登记的幂等键映射为流水的 operation_id，
// 同一个键始终得到同一个值。
func affiliateWithdrawOperationID(idempotencyKey string) string {
	sum := sha256.Sum256([]byte("admin.affiliates.withdraw\x00" + idempotencyKey))
	return hex.EncodeToString(sum[:])
}

// AdminListCustomUsers 列出有专属配置的用户。
func (s *AffiliateService) AdminListCustomUsers(ctx context.Context, filter AffiliateAdminFilter) ([]AffiliateAdminEntry, int64, error) {
	if s == nil || s.repo == nil {
		return nil, 0, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	return s.repo.ListUsersWithCustomSettings(ctx, filter)
}

func (s *AffiliateService) AdminListInviteRecords(ctx context.Context, filter AffiliateRecordFilter) ([]AffiliateInviteRecord, int64, error) {
	if s == nil || s.repo == nil {
		return nil, 0, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	return s.repo.ListAffiliateInviteRecords(ctx, normalizeAffiliateRecordFilter(filter))
}

func (s *AffiliateService) AdminListRebateRecords(ctx context.Context, filter AffiliateRecordFilter) ([]AffiliateRebateRecord, int64, error) {
	if s == nil || s.repo == nil {
		return nil, 0, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	return s.repo.ListAffiliateRebateRecords(ctx, normalizeAffiliateRecordFilter(filter))
}

func (s *AffiliateService) UserListRebateRecords(ctx context.Context, userID int64, filter AffiliateRecordFilter) ([]AffiliateRebateRecord, int64, error) {
	if userID <= 0 {
		return nil, 0, infraerrors.BadRequest("INVALID_USER", "invalid user")
	}
	if s == nil || s.repo == nil {
		return nil, 0, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	filter.InviterID = &userID
	return s.repo.ListAffiliateRebateRecords(ctx, normalizeAffiliateRecordFilter(filter))
}

func (s *AffiliateService) AdminReverseRebate(ctx context.Context, rebateID int64, reason string, operatorID int64) (*AffiliateReverseResult, error) {
	if rebateID <= 0 {
		return nil, ErrAffiliateRebateNotFound
	}
	if s == nil || s.repo == nil {
		return nil, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, ErrAffiliateReverseReasonRequired
	}
	rebate, err := s.repo.GetAffiliateRebateByID(ctx, rebateID)
	if err != nil {
		return nil, err
	}
	result, err := s.repo.ReverseRebate(ctx, AffiliateReverseParams{
		RebateID:    rebateID,
		TargetTotal: rebate.RebateAmount,
		Reason:      reason,
		OperatorID:  operatorID,
	})
	if err != nil {
		return nil, err
	}
	if result.ReversedDelta > 0 && !result.Replayed {
		s.invalidateAffiliateCaches(ctx, rebate.InviterID)
	}
	return result, nil
}

func (s *AffiliateService) ReverseRebateForOrderRefund(ctx context.Context, orderID int64, cumulativeRefund, orderBaseAmount float64, operatorID int64) (float64, error) {
	if s == nil || s.repo == nil || orderID <= 0 || cumulativeRefund <= 0 {
		return 0, nil
	}
	rebate, err := s.repo.GetAffiliateRebateBySourceKey(ctx, fmt.Sprintf("topup:%d", orderID))
	if errors.Is(err, ErrAffiliateRebateNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if orderBaseAmount <= 0 {
		orderBaseAmount = rebate.BaseAmount
	}
	if orderBaseAmount <= 0 {
		return 0, nil
	}
	ratio := cumulativeRefund / orderBaseAmount
	if ratio <= 0 {
		return 0, nil
	}
	if ratio > 1 {
		ratio = 1
	}
	target := roundTo(rebate.RebateAmount*ratio, 8)
	if target > rebate.RebateAmount {
		target = rebate.RebateAmount
	}
	if target <= rebate.ReversedAmount {
		return 0, nil
	}
	result, err := s.repo.ReverseRebate(ctx, AffiliateReverseParams{
		RebateID:    rebate.ID,
		TargetTotal: target,
		Reason:      "payment refund",
		OperatorID:  operatorID,
	})
	if err != nil {
		return 0, err
	}
	if result.ReversedDelta > 0 && !result.Replayed {
		s.invalidateAffiliateCaches(ctx, rebate.InviterID)
	}
	return result.ReversedDelta, nil
}

func (s *AffiliateService) AdminListTransferRecords(ctx context.Context, filter AffiliateRecordFilter) ([]AffiliateTransferRecord, int64, error) {
	if s == nil || s.repo == nil {
		return nil, 0, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	return s.repo.ListAffiliateTransferRecords(ctx, normalizeAffiliateRecordFilter(filter))
}

func (s *AffiliateService) AdminGetUserOverview(ctx context.Context, userID int64) (*AffiliateUserOverview, error) {
	if userID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_USER", "invalid user")
	}
	if s == nil || s.repo == nil {
		return nil, infraerrors.ServiceUnavailable("SERVICE_UNAVAILABLE", "affiliate service unavailable")
	}
	overview, err := s.repo.GetAffiliateUserOverview(ctx, userID)
	if err != nil {
		return nil, err
	}
	if overview != nil {
		if !overview.RebateRateCustom {
			overview.RebateRatePercent = s.globalRebateRatePercent(ctx)
		}
		overview.RebateRatePercent = clampAffiliateRebateRate(overview.RebateRatePercent)
	}
	return overview, nil
}

func normalizeAffiliateRecordFilter(filter AffiliateRecordFilter) AffiliateRecordFilter {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}
	filter.Search = strings.TrimSpace(filter.Search)
	filter.SortBy = strings.TrimSpace(filter.SortBy)
	filter.SourceType = strings.TrimSpace(filter.SourceType)
	filter.Status = strings.TrimSpace(filter.Status)
	return filter
}

func (s *AffiliateService) StartSettlement(parent context.Context) func() {
	due := s.repo.(interface {
		ListDueAffiliateIDs(context.Context, int64) ([]int64, error)
	})
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			var after int64
			for ctx.Err() == nil {
				ids, err := due.ListDueAffiliateIDs(ctx, after)
				if err != nil {
					slog.Error("list due rebates", "error", err)
					break
				}
				if len(ids) == 0 {
					break
				}
				for _, id := range ids {
					if ctx.Err() != nil {
						return
					}
					attempt, stop := context.WithTimeout(ctx, 10*time.Second)
					_, err := s.repo.ThawFrozenQuota(attempt, id)
					stop()
					if err != nil {
						slog.Error("settle affiliate rebates", "user_id", id, "error", err)
					}
					after = id
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return func() { cancel(); <-done }
}
