package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

const (
	inviteCodeGeneratedRetryLimit = 8
	inviteCodeAlphabet            = "abcdefghijklmnopqrstuvwxyz0123456789"
)

type InviteCodeRepository interface {
	Create(ctx context.Context, input *domain.CreateInviteCodeInput, actorID int64) (*domain.InviteCode, error)
	GetByID(ctx context.Context, id int64) (*domain.InviteCode, error)
	GetByCode(ctx context.Context, code string) (*domain.InviteCode, error)
	List(
		ctx context.Context,
		filter domain.InviteCodeListFilter,
		params pagination.PaginationParams,
	) ([]domain.InviteCode, *pagination.PaginationResult, domain.InviteCodeSummary, error)
	Update(ctx context.Context, id int64, input domain.UpdateInviteCodeInput) (*domain.InviteCode, error)
	Delete(ctx context.Context, id int64) error
	ListClaims(
		ctx context.Context,
		inviteCodeID int64,
		params pagination.PaginationParams,
	) ([]domain.InviteCodeClaim, *pagination.PaginationResult, error)
	UserExists(ctx context.Context, userID int64) (bool, error)
	ReserveForRegistration(ctx context.Context, code string, now time.Time) (*domain.InviteCode, error)
	ApplyRegistrationClaim(
		ctx context.Context,
		code *domain.InviteCode,
		userID int64,
		sourceIP string,
		now time.Time,
	) (*domain.InviteCodeClaimOutcome, error)
}

type RegistrationInviteCodeApplier interface {
	ReserveRegistration(ctx context.Context, code string, now time.Time) (*domain.InviteCode, error)
	ApplyRegistrationClaim(
		ctx context.Context,
		code *domain.InviteCode,
		userID int64,
		sourceIP string,
		now time.Time,
	) (*domain.InviteCodeClaimOutcome, error)
	InvalidateRegistrationCaches(ctx context.Context, userID int64, inviterUserID *int64)
}

type InviteCodeService struct {
	repo                 InviteCodeRepository
	settingService       *SettingService
	authCacheInvalidator APIKeyAuthCacheInvalidator
	billingCacheService  *BillingCacheService
	codeGenerator        func() (string, error)
	now                  func() time.Time
}

func NewInviteCodeService(
	repo InviteCodeRepository,
	settingService *SettingService,
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	billingCacheService *BillingCacheService,
) *InviteCodeService {
	return &InviteCodeService{
		repo:                 repo,
		settingService:       settingService,
		authCacheInvalidator: authCacheInvalidator,
		billingCacheService:  billingCacheService,
		codeGenerator:        generateInviteCode,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

func (s *InviteCodeService) SetCacheInvalidators(
	authCacheInvalidator APIKeyAuthCacheInvalidator,
	billingCacheService *BillingCacheService,
) {
	if s == nil {
		return
	}
	s.authCacheInvalidator = authCacheInvalidator
	s.billingCacheService = billingCacheService
}

func (s *InviteCodeService) List(
	ctx context.Context,
	filter domain.InviteCodeListFilter,
	params pagination.PaginationParams,
) ([]domain.InviteCode, *pagination.PaginationResult, domain.InviteCodeSummary, error) {
	if s == nil || s.repo == nil {
		return nil, nil, domain.InviteCodeSummary{}, ErrServiceUnavailable
	}
	return s.repo.List(ctx, filter, params)
}

func (s *InviteCodeService) Create(
	ctx context.Context,
	input *domain.CreateInviteCodeInput,
	actorID int64,
) (*domain.InviteCode, error) {
	if s == nil || s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	if input == nil || actorID <= 0 {
		return nil, domain.ErrInviteCodeInvalid
	}
	normalized, err := input.NormalizeAndValidate()
	if err != nil {
		return nil, err
	}
	if err := s.ensureInviterExists(ctx, normalized.InviterUserID); err != nil {
		return nil, err
	}
	if normalized.Code != "" {
		return s.repo.Create(ctx, &normalized, actorID)
	}

	for attempt := 0; attempt < inviteCodeGeneratedRetryLimit; attempt++ {
		generated, genErr := s.generateCode()
		if genErr != nil {
			return nil, fmt.Errorf("generate invite code: %w", genErr)
		}
		normalized.Code = generated
		created, createErr := s.repo.Create(ctx, &normalized, actorID)
		if createErr == nil {
			return created, nil
		}
		if !errors.Is(createErr, domain.ErrInviteCodeExists) {
			return nil, createErr
		}
	}
	return nil, domain.ErrInviteCodeExists
}

func (s *InviteCodeService) GetByID(ctx context.Context, id int64) (*domain.InviteCode, error) {
	if s == nil || s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	if id <= 0 {
		return nil, domain.ErrInviteCodeNotFound
	}
	return s.repo.GetByID(ctx, id)
}

func (s *InviteCodeService) Update(
	ctx context.Context,
	id int64,
	input domain.UpdateInviteCodeInput,
) (*domain.InviteCode, error) {
	if s == nil || s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	if input.ClaimedCountProvided {
		return nil, domain.ErrInviteCodeClaimedCountReadOnly
	}
	if id <= 0 {
		return nil, domain.ErrInviteCodeNotFound
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.CodeProvided && domain.NormalizeInviteCode(input.Code) != existing.Code {
		return nil, domain.ErrInviteCodeImmutable
	}
	normalized, err := input.NormalizeAndValidate()
	if err != nil {
		return nil, err
	}
	if normalized.MaxClaims > 0 && normalized.MaxClaims < existing.ClaimedCount {
		return nil, domain.ErrInviteCodeLimitBelowClaimed
	}
	if err := s.ensureInviterExists(ctx, normalized.InviterUserID); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, normalized)
}

func (s *InviteCodeService) Delete(ctx context.Context, id int64) error {
	if s == nil || s.repo == nil {
		return ErrServiceUnavailable
	}
	if id <= 0 {
		return domain.ErrInviteCodeNotFound
	}
	return s.repo.Delete(ctx, id)
}

func (s *InviteCodeService) ListClaims(
	ctx context.Context,
	inviteCodeID int64,
	params pagination.PaginationParams,
) ([]domain.InviteCodeClaim, *pagination.PaginationResult, error) {
	if s == nil || s.repo == nil {
		return nil, nil, ErrServiceUnavailable
	}
	if inviteCodeID <= 0 {
		return nil, nil, domain.ErrInviteCodeNotFound
	}
	return s.repo.ListClaims(ctx, inviteCodeID, params)
}

func (s *InviteCodeService) GetPublicInfo(ctx context.Context, code string) *domain.PublicInviteCodeInfo {
	if s == nil || s.settingService == nil || !s.settingService.IsRegistrationInviteCodeEnabled(ctx) {
		return domain.UnavailablePublicInviteCode(false)
	}
	required := s.settingService.IsRegistrationInviteCodeRequired(ctx)
	unavailable := domain.UnavailablePublicInviteCode(required)
	if s.repo == nil {
		return unavailable
	}
	normalized, err := domain.ValidateInviteCode(code)
	if err != nil {
		return unavailable
	}
	item, err := s.repo.GetByCode(ctx, normalized)
	if err != nil {
		if !errors.Is(err, domain.ErrInviteCodeNotFound) {
			logger.LegacyPrintf("service.invite_code", "[InviteCode] public lookup failed: %v", err)
		}
		return unavailable
	}
	if err := item.ValidateForRegistration(s.currentTime()); err != nil {
		return unavailable
	}
	return domain.AvailablePublicInviteCode(item, required)
}

func (s *InviteCodeService) ReserveRegistration(
	ctx context.Context,
	code string,
	now time.Time,
) (*domain.InviteCode, error) {
	if s == nil || s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	normalized, err := domain.ValidateInviteCode(code)
	if err != nil {
		return nil, err
	}
	return s.repo.ReserveForRegistration(ctx, normalized, now)
}

func (s *InviteCodeService) ApplyRegistrationClaim(
	ctx context.Context,
	code *domain.InviteCode,
	userID int64,
	sourceIP string,
	now time.Time,
) (*domain.InviteCodeClaimOutcome, error) {
	if s == nil || s.repo == nil {
		return nil, ErrServiceUnavailable
	}
	return s.repo.ApplyRegistrationClaim(ctx, code, userID, sourceIP, now)
}

func (s *InviteCodeService) InvalidateRegistrationCaches(
	ctx context.Context,
	userID int64,
	inviterUserID *int64,
) {
	if s == nil {
		return
	}
	userIDs := make([]int64, 0, 2)
	if userID > 0 {
		userIDs = append(userIDs, userID)
	}
	if inviterUserID != nil && *inviterUserID > 0 && *inviterUserID != userID {
		userIDs = append(userIDs, *inviterUserID)
	}
	for _, id := range userIDs {
		if s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(ctx, id)
		}
		if s.billingCacheService != nil {
			cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			if err := s.billingCacheService.InvalidateUserBalance(cacheCtx, id); err != nil {
				logger.LegacyPrintf("service.invite_code", "[InviteCode] failed to invalidate balance cache for user %d: %v", id, err)
			}
			cancel()
		}
	}
}

func (s *InviteCodeService) ensureInviterExists(ctx context.Context, inviterID *int64) error {
	if inviterID == nil {
		return nil
	}
	exists, err := s.repo.UserExists(ctx, *inviterID)
	if err != nil {
		return err
	}
	if !exists {
		return domain.ErrInviteCodeInvalid
	}
	return nil
}

func (s *InviteCodeService) generateCode() (string, error) {
	if s != nil && s.codeGenerator != nil {
		return s.codeGenerator()
	}
	return generateInviteCode()
}

func (s *InviteCodeService) currentTime() time.Time {
	if s != nil && s.now != nil {
		return s.now()
	}
	return time.Now().UTC()
}

func generateInviteCode() (string, error) {
	result := make([]byte, domain.InviteCodeGeneratedLength)
	buffer := make([]byte, 32)
	filled := 0
	for filled < len(result) {
		if _, err := rand.Read(buffer); err != nil {
			return "", err
		}
		for _, value := range buffer {
			if int(value) >= 252 {
				continue
			}
			result[filled] = inviteCodeAlphabet[int(value)%len(inviteCodeAlphabet)]
			filled++
			if filled == len(result) {
				break
			}
		}
	}
	return string(result), nil
}
