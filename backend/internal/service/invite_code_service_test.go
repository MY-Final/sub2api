//go:build unit

package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

type inviteCodeRepoFake struct {
	mu sync.Mutex

	items          map[int64]*domain.InviteCode
	nextID         int64
	claims         []domain.InviteCodeClaim
	nextClaimID    int64
	users          map[int64]bool
	getByCodeErr   error
	getByCodeCalls int
	reserveCalls   int
	applyCalls     int
	lastSourceIP   string
}

func newInviteCodeRepoFake() *inviteCodeRepoFake {
	return &inviteCodeRepoFake{
		items:       make(map[int64]*domain.InviteCode),
		nextID:      1,
		nextClaimID: 1,
		users:       make(map[int64]bool),
	}
}

func cloneInviteCode(item *domain.InviteCode) *domain.InviteCode {
	if item == nil {
		return nil
	}
	clone := *item
	if item.StartsAt != nil {
		value := *item.StartsAt
		clone.StartsAt = &value
	}
	if item.EndsAt != nil {
		value := *item.EndsAt
		clone.EndsAt = &value
	}
	if item.InviterUserID != nil {
		value := *item.InviterUserID
		clone.InviterUserID = &value
	}
	return &clone
}

func (r *inviteCodeRepoFake) Create(
	_ context.Context,
	input *domain.CreateInviteCodeInput,
	actorID int64,
) (*domain.InviteCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.items {
		if existing.Code == input.Code {
			return nil, domain.ErrInviteCodeExists
		}
	}
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	item := &domain.InviteCode{
		ID:                 r.nextID,
		Code:               input.Code,
		Name:               input.Name,
		CampaignTag:        input.CampaignTag,
		Remark:             input.Remark,
		Enabled:            input.Enabled,
		MaxClaims:          input.MaxClaims,
		StartsAt:           input.StartsAt,
		EndsAt:             input.EndsAt,
		InviteeBonusReward: input.InviteeBonusReward,
		InviterBonusReward: input.InviterBonusReward,
		InviterUserID:      input.InviterUserID,
		CreatedBy:          actorID,
		CreatedByUsername:  "admin",
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if input.InviterUserID != nil {
		item.InviterUsername = "helper"
	}
	r.nextID++
	r.items[item.ID] = cloneInviteCode(item)
	return item, nil
}

func (r *inviteCodeRepoFake) GetByID(_ context.Context, id int64) (*domain.InviteCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, domain.ErrInviteCodeNotFound
	}
	return cloneInviteCode(item), nil
}

func (r *inviteCodeRepoFake) GetByCode(_ context.Context, code string) (*domain.InviteCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.getByCodeCalls++
	if r.getByCodeErr != nil {
		return nil, r.getByCodeErr
	}
	for _, item := range r.items {
		if item.Code == domain.NormalizeInviteCode(code) {
			return cloneInviteCode(item), nil
		}
	}
	return nil, domain.ErrInviteCodeNotFound
}

func (r *inviteCodeRepoFake) List(
	_ context.Context,
	filter domain.InviteCodeListFilter,
	params pagination.PaginationParams,
) ([]domain.InviteCode, *pagination.PaginationResult, domain.InviteCodeSummary, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	items := make([]domain.InviteCode, 0, len(r.items))
	summary := domain.InviteCodeSummary{}
	keyword := strings.ToLower(strings.TrimSpace(filter.Keyword))
	for _, item := range r.items {
		if keyword != "" &&
			!strings.Contains(strings.ToLower(item.Code), keyword) &&
			!strings.Contains(strings.ToLower(item.Name), keyword) &&
			!strings.Contains(strings.ToLower(item.CampaignTag), keyword) {
			continue
		}
		if filter.Enabled != nil && item.Enabled != *filter.Enabled {
			continue
		}
		if filter.CampaignTag != "" && item.CampaignTag != filter.CampaignTag {
			continue
		}
		if filter.CreatedFrom != nil && item.CreatedAt.Before(*filter.CreatedFrom) {
			continue
		}
		if filter.CreatedTo != nil && item.CreatedAt.After(*filter.CreatedTo) {
			continue
		}
		items = append(items, *cloneInviteCode(item))
		summary.TotalCodes++
		if item.Enabled {
			summary.EnabledCount++
		}
		summary.TotalClaimed += item.ClaimedCount
		if item.MaxClaims == 0 {
			summary.UnlimitedCount++
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID > items[j].ID
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.Limit()
	offset := params.Offset()
	if offset > len(items) {
		offset = len(items)
	}
	end := offset + pageSize
	if end > len(items) {
		end = len(items)
	}
	pages := int((summary.TotalCodes + int64(pageSize) - 1) / int64(pageSize))
	if pages < 1 {
		pages = 1
	}
	return items[offset:end], &pagination.PaginationResult{
		Total:    summary.TotalCodes,
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
	}, summary, nil
}

func (r *inviteCodeRepoFake) Update(
	_ context.Context,
	id int64,
	input domain.UpdateInviteCodeInput,
) (*domain.InviteCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[id]
	if !ok {
		return nil, domain.ErrInviteCodeNotFound
	}
	if input.ClaimedCountProvided {
		return nil, domain.ErrInviteCodeClaimedCountReadOnly
	}
	if input.CodeProvided && domain.NormalizeInviteCode(input.Code) != item.Code {
		return nil, domain.ErrInviteCodeImmutable
	}
	if input.MaxClaims > 0 && input.MaxClaims < item.ClaimedCount {
		return nil, domain.ErrInviteCodeLimitBelowClaimed
	}
	item.Name = input.Name
	item.CampaignTag = input.CampaignTag
	item.Remark = input.Remark
	item.Enabled = input.Enabled
	item.MaxClaims = input.MaxClaims
	item.StartsAt = input.StartsAt
	item.EndsAt = input.EndsAt
	item.InviteeBonusReward = input.InviteeBonusReward
	item.InviterBonusReward = input.InviterBonusReward
	item.InviterUserID = input.InviterUserID
	item.UpdatedAt = item.UpdatedAt.Add(time.Minute)
	return cloneInviteCode(item), nil
}

func (r *inviteCodeRepoFake) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return domain.ErrInviteCodeNotFound
	}
	for _, claim := range r.claims {
		if claim.InviteCodeID == id {
			return domain.ErrInviteCodeHasClaims
		}
	}
	delete(r.items, id)
	return nil
}

func (r *inviteCodeRepoFake) ListClaims(
	_ context.Context,
	inviteCodeID int64,
	params pagination.PaginationParams,
) ([]domain.InviteCodeClaim, *pagination.PaginationResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[inviteCodeID]; !ok {
		return nil, nil, domain.ErrInviteCodeNotFound
	}
	items := make([]domain.InviteCodeClaim, 0)
	for _, claim := range r.claims {
		if claim.InviteCodeID == inviteCodeID {
			items = append(items, claim)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].ClaimedAt.Equal(items[j].ClaimedAt) {
			return items[i].ID > items[j].ID
		}
		return items[i].ClaimedAt.After(items[j].ClaimedAt)
	})
	total := int64(len(items))
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.Limit()
	offset := params.Offset()
	if offset > len(items) {
		offset = len(items)
	}
	end := offset + pageSize
	if end > len(items) {
		end = len(items)
	}
	pages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if pages < 1 {
		pages = 1
	}
	return items[offset:end], &pagination.PaginationResult{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Pages:    pages,
	}, nil
}

func (r *inviteCodeRepoFake) UserExists(_ context.Context, userID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.users[userID], nil
}

func (r *inviteCodeRepoFake) ReserveForRegistration(
	_ context.Context,
	code string,
	now time.Time,
) (*domain.InviteCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reserveCalls++
	for _, item := range r.items {
		if item.Code != code {
			continue
		}
		if err := item.ValidateForRegistration(now); err != nil {
			return nil, err
		}
		item.ClaimedCount++
		return cloneInviteCode(item), nil
	}
	return nil, domain.ErrInviteCodeInvalid
}

func (r *inviteCodeRepoFake) ApplyRegistrationClaim(
	_ context.Context,
	code *domain.InviteCode,
	userID int64,
	sourceIP string,
	now time.Time,
) (*domain.InviteCodeClaimOutcome, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.applyCalls++
	r.lastSourceIP = sourceIP
	inviterID := code.InviterUserID
	inviterReward := code.InviterBonusReward
	if inviterID != nil && !r.users[*inviterID] {
		inviterID = nil
		inviterReward = decimal.Zero
	}
	if inviterID == nil {
		inviterReward = decimal.Zero
	}
	status := domain.InviteCodeRewardStatusNoReward
	if code.InviteeBonusReward.IsPositive() || inviterReward.IsPositive() {
		status = domain.InviteCodeRewardStatusCredited
	}
	claim := domain.InviteCodeClaim{
		ID:                  r.nextClaimID,
		InviteCodeID:        code.ID,
		UserID:              userID,
		InviterUserID:       inviterID,
		ClaimedAt:           now,
		RewardStatus:        status,
		InviteeRewardAmount: code.InviteeBonusReward,
		InviterRewardAmount: inviterReward,
	}
	r.nextClaimID++
	r.claims = append(r.claims, claim)
	return &domain.InviteCodeClaimOutcome{
		ClaimID:             claim.ID,
		InviterUserID:       inviterID,
		RewardStatus:        status,
		InviteeRewardAmount: claim.InviteeRewardAmount,
		InviterRewardAmount: claim.InviterRewardAmount,
	}, nil
}

type inviteCodeAuthCacheInvalidator struct {
	userIDs []int64
}

func (s *inviteCodeAuthCacheInvalidator) InvalidateAuthCacheByKey(context.Context, string) {}
func (s *inviteCodeAuthCacheInvalidator) InvalidateAuthCacheByUserID(_ context.Context, userID int64) {
	s.userIDs = append(s.userIDs, userID)
}
func (s *inviteCodeAuthCacheInvalidator) InvalidateAuthCacheByGroupID(context.Context, int64) {}

type recordingInviteCodeApplier struct {
	delegate *InviteCodeService
	mu       sync.Mutex
	records  []struct {
		userID    int64
		inviterID *int64
	}
}

func (r *recordingInviteCodeApplier) ReserveRegistration(
	ctx context.Context,
	code string,
	now time.Time,
) (*domain.InviteCode, error) {
	return r.delegate.ReserveRegistration(ctx, code, now)
}

func (r *recordingInviteCodeApplier) ApplyRegistrationClaim(
	ctx context.Context,
	code *domain.InviteCode,
	userID int64,
	sourceIP string,
	now time.Time,
) (*domain.InviteCodeClaimOutcome, error) {
	return r.delegate.ApplyRegistrationClaim(ctx, code, userID, sourceIP, now)
}

func (r *recordingInviteCodeApplier) InvalidateRegistrationCaches(
	ctx context.Context,
	userID int64,
	inviterUserID *int64,
) {
	r.mu.Lock()
	var inviterCopy *int64
	if inviterUserID != nil {
		value := *inviterUserID
		inviterCopy = &value
	}
	r.records = append(r.records, struct {
		userID    int64
		inviterID *int64
	}{userID: userID, inviterID: inviterCopy})
	r.mu.Unlock()
	r.delegate.InvalidateRegistrationCaches(ctx, userID, inviterUserID)
}

func newInviteCodeSettingService(settings map[string]string) *SettingService {
	return NewSettingService(&settingRepoStub{values: settings}, nil)
}

func validInviteCodeCreateInput() *domain.CreateInviteCodeInput {
	return &domain.CreateInviteCodeInput{
		Code:               "winter-2026",
		Name:               "冬季活动",
		CampaignTag:        "winter",
		Enabled:            true,
		MaxClaims:          10,
		InviteeBonusReward: decimal.RequireFromString("5"),
		InviterBonusReward: decimal.RequireFromString("2"),
	}
}

func TestSettingService_InviteCodeFlags(t *testing.T) {
	ctx := context.Background()
	settings := newInviteCodeSettingService(map[string]string{
		"registration_invite_code_enabled":  "true",
		"registration_invite_code_required": " true ",
	})
	require.True(t, settings.IsRegistrationInviteCodeEnabled(ctx))
	require.True(t, settings.IsRegistrationInviteCodeRequired(ctx))

	disabled := newInviteCodeSettingService(map[string]string{
		"registration_invite_code_enabled":  "false",
		"registration_invite_code_required": "true",
	})
	require.False(t, disabled.IsRegistrationInviteCodeEnabled(ctx))
	require.True(t, disabled.IsRegistrationInviteCodeRequired(ctx))
	require.False(t, (*SettingService)(nil).IsRegistrationInviteCodeEnabled(ctx))
	require.False(t, NewSettingService(nil, nil).IsRegistrationInviteCodeRequired(ctx))
}

func TestInviteCodeService_GetPublicInfo(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	repo := newInviteCodeRepoFake()
	item := &domain.InviteCode{
		ID:                 1,
		Code:               "winter-2026",
		Name:               "冬季活动",
		CampaignTag:        "winter",
		Enabled:            true,
		MaxClaims:          10,
		ClaimedCount:       1,
		InviteeBonusReward: decimal.RequireFromString("5"),
		InviterBonusReward: decimal.RequireFromString("2"),
		InviterUserID:      inviteCodeInt64Pointer(9),
		CreatedBy:          1,
	}
	repo.items[item.ID] = cloneInviteCode(item)
	settings := newInviteCodeSettingService(map[string]string{
		"registration_invite_code_enabled":  "true",
		"registration_invite_code_required": "true",
	})
	svc := NewInviteCodeService(repo, settings, nil, nil)
	svc.now = func() time.Time { return now }

	available := svc.GetPublicInfo(ctx, "  WINTER-2026 ")
	require.True(t, available.Available)
	require.Equal(t, "winter-2026", available.Code)
	require.Equal(t, "冬季活动", available.Name)
	require.Equal(t, "winter", available.CampaignTag)
	require.True(t, available.Required)
	require.False(t, available.Unlimited)
	require.NotNil(t, available.RemainingClaims)
	require.Equal(t, int64(9), *available.RemainingClaims)
	require.Empty(t, available.ReasonCode)

	disabledItem := *item
	disabledItem.ID = 2
	disabledItem.Code = "disabled"
	disabledItem.Enabled = false
	repo.items[disabledItem.ID] = cloneInviteCode(&disabledItem)

	expiredItem := *item
	expiredItem.ID = 3
	expiredItem.Code = "expired"
	ended := now
	expiredItem.EndsAt = &ended
	repo.items[expiredItem.ID] = cloneInviteCode(&expiredItem)

	fullItem := *item
	fullItem.ID = 4
	fullItem.Code = "full"
	fullItem.ClaimedCount = fullItem.MaxClaims
	repo.items[fullItem.ID] = cloneInviteCode(&fullItem)

	unavailableCases := []string{
		"disabled",
		"expired",
		"full",
		"missing-code",
		"bad!",
	}
	for _, code := range unavailableCases {
		got := svc.GetPublicInfo(ctx, code)
		require.False(t, got.Available, code)
		require.Empty(t, got.Code, code)
		require.Empty(t, got.Name, code)
		require.Empty(t, got.CampaignTag, code)
		require.True(t, got.Required, code)
		require.False(t, got.Unlimited, code)
		require.Nil(t, got.RemainingClaims, code)
		require.Equal(t, domain.InviteCodeUnavailableReason, got.ReasonCode, code)
	}

	repo.getByCodeErr = errors.New("database unavailable")
	got := svc.GetPublicInfo(ctx, "winter-2026")
	require.False(t, got.Available)
	require.Equal(t, domain.InviteCodeUnavailableReason, got.ReasonCode)

	offSettings := newInviteCodeSettingService(map[string]string{
		"registration_invite_code_enabled":  "false",
		"registration_invite_code_required": "true",
	})
	offRepo := newInviteCodeRepoFake()
	offSvc := NewInviteCodeService(offRepo, offSettings, nil, nil)
	got = offSvc.GetPublicInfo(ctx, "winter-2026")
	require.False(t, got.Available)
	require.False(t, got.Required)
	require.Zero(t, offRepo.getByCodeCalls)
}

func TestInviteCodeService_Create(t *testing.T) {
	ctx := context.Background()
	repo := newInviteCodeRepoFake()
	svc := NewInviteCodeService(repo, nil, nil, nil)

	input := validInviteCodeCreateInput()
	input.Code = "  WINTER-2026 "
	created, err := svc.Create(ctx, input, 7)
	require.NoError(t, err)
	require.Equal(t, "winter-2026", created.Code)
	require.Equal(t, int64(7), created.CreatedBy)
	require.Equal(t, "admin", created.CreatedByUsername)

	_, err = svc.Create(ctx, validInviteCodeCreateInput(), 7)
	require.ErrorIs(t, err, ErrInviteCodeExists)

	generatedInput := validInviteCodeCreateInput()
	generatedInput.Code = "   "
	generated, err := svc.Create(ctx, generatedInput, 7)
	require.NoError(t, err)
	require.Len(t, generated.Code, domain.InviteCodeGeneratedLength)
	_, err = domain.ValidateInviteCode(generated.Code)
	require.NoError(t, err)

	duplicateGenerated := &domain.InviteCode{ID: 99, Code: "aaabbbcccddd1111"}
	repo.items[duplicateGenerated.ID] = duplicateGenerated
	attempts := 0
	svc.codeGenerator = func() (string, error) {
		attempts++
		if attempts == 1 {
			return "aaabbbcccddd1111", nil
		}
		return "zzzyyyxxxwww2222", nil
	}
	retriedInput := validInviteCodeCreateInput()
	retriedInput.Code = ""
	retried, err := svc.Create(ctx, retriedInput, 7)
	require.NoError(t, err)
	require.Equal(t, "zzzyyyxxxwww2222", retried.Code)
	require.Equal(t, 2, attempts)

	missingInviter := int64(77)
	inviterInput := validInviteCodeCreateInput()
	inviterInput.Code = "with-missing-inviter"
	inviterInput.InviterUserID = &missingInviter
	_, err = svc.Create(ctx, inviterInput, 7)
	require.ErrorIs(t, err, ErrInviteCodeInvalid)

	repo.users[88] = true
	existingInviter := int64(88)
	inviterInput.Code = "with-existing-inviter"
	inviterInput.InviterUserID = &existingInviter
	withInviter, err := svc.Create(ctx, inviterInput, 7)
	require.NoError(t, err)
	require.Equal(t, int64(88), *withInviter.InviterUserID)
	require.Equal(t, "helper", withInviter.InviterUsername)
}

func TestGenerateInviteCode(t *testing.T) {
	for i := 0; i < 20; i++ {
		code, err := generateInviteCode()
		require.NoError(t, err)
		require.Len(t, code, domain.InviteCodeGeneratedLength)
		normalized, err := domain.ValidateInviteCode(code)
		require.NoError(t, err)
		require.Equal(t, code, normalized)
	}
}

func TestInviteCodeService_Update(t *testing.T) {
	ctx := context.Background()
	repo := newInviteCodeRepoFake()
	repo.users[88] = true
	item := &domain.InviteCode{
		ID:                 1,
		Code:               "winter-2026",
		Name:               "旧名称",
		Enabled:            true,
		MaxClaims:          10,
		ClaimedCount:       3,
		InviteeBonusReward: decimal.Zero,
		InviterBonusReward: decimal.Zero,
		CreatedBy:          1,
	}
	repo.items[item.ID] = cloneInviteCode(item)
	svc := NewInviteCodeService(repo, nil, nil, nil)

	base := validInviteCodeUpdateInput()
	base.ClaimedCountProvided = true
	_, err := svc.Update(ctx, 1, base)
	require.ErrorIs(t, err, ErrInviteCodeClaimedCountReadOnly)

	immutable := validInviteCodeUpdateInput()
	immutable.CodeProvided = true
	immutable.Code = "spring-2026"
	_, err = svc.Update(ctx, 1, immutable)
	require.ErrorIs(t, err, ErrInviteCodeImmutable)

	belowClaimed := validInviteCodeUpdateInput()
	belowClaimed.MaxClaims = 2
	_, err = svc.Update(ctx, 1, belowClaimed)
	require.ErrorIs(t, err, ErrInviteCodeLimitBelowClaimed)

	sameCode := validInviteCodeUpdateInput()
	sameCode.CodeProvided = true
	sameCode.Code = " WINTER-2026 "
	sameCode.Name = "新名称"
	sameCode.MaxClaims = 3
	sameCode.InviterUserID = inviteCodeInt64Pointer(88)
	updated, err := svc.Update(ctx, 1, sameCode)
	require.NoError(t, err)
	require.Equal(t, "新名称", updated.Name)
	require.Equal(t, int64(3), updated.MaxClaims)
	require.Equal(t, int64(88), *updated.InviterUserID)
	require.Equal(t, int64(3), updated.ClaimedCount)
	require.Equal(t, "winter-2026", updated.Code)

	_, err = svc.Update(ctx, 999, validInviteCodeUpdateInput())
	require.ErrorIs(t, err, ErrInviteCodeNotFound)
}

func TestInviteCodeService_Delete(t *testing.T) {
	ctx := context.Background()
	repo := newInviteCodeRepoFake()
	repo.items[1] = &domain.InviteCode{ID: 1, Code: "with-claim"}
	repo.items[2] = &domain.InviteCode{ID: 2, Code: "without-claim"}
	repo.claims = append(repo.claims, domain.InviteCodeClaim{ID: 1, InviteCodeID: 1, UserID: 10})
	svc := NewInviteCodeService(repo, nil, nil, nil)

	require.ErrorIs(t, svc.Delete(ctx, 1), ErrInviteCodeHasClaims)
	require.NoError(t, svc.Delete(ctx, 2))
	require.ErrorIs(t, svc.Delete(ctx, 2), ErrInviteCodeNotFound)
	require.ErrorIs(t, svc.Delete(ctx, 0), ErrInviteCodeNotFound)
}

func TestInviteCodeService_InvalidateRegistrationCaches(t *testing.T) {
	invalidator := &inviteCodeAuthCacheInvalidator{}
	svc := NewInviteCodeService(newInviteCodeRepoFake(), nil, invalidator, nil)
	svc.InvalidateRegistrationCaches(context.Background(), 5, inviteCodeInt64Pointer(9))
	require.Equal(t, []int64{5, 9}, invalidator.userIDs)

	svc.InvalidateRegistrationCaches(context.Background(), 5, inviteCodeInt64Pointer(5))
	require.Equal(t, []int64{5, 9, 5}, invalidator.userIDs)
}

func TestAuthService_RegisterWithInviteCode_FeatureDisabledIgnoresInvalidCode(t *testing.T) {
	repo := newInviteCodeRepoFake()
	settings := map[string]string{
		SettingKeyRegistrationEnabled:       "true",
		"registration_invite_code_enabled":  "false",
		"registration_invite_code_required": "true",
	}
	auth := newAuthService(&userRepoStub{nextID: 501}, settings, nil, nil)
	inviteService := NewInviteCodeService(repo, auth.settingService, nil, nil)
	auth.SetInviteCodeService(inviteService)

	_, user, err := auth.RegisterWithInviteCode(
		context.Background(),
		"disabled-feature@example.com",
		"Password123!",
		"",
		"",
		"",
		"",
		"!!! not a valid code !!!",
		"203.0.113.1",
	)
	require.NoError(t, err)
	require.NotNil(t, user)
	require.Zero(t, repo.reserveCalls)
}

func TestAuthService_RegisterWithInviteCode_Required(t *testing.T) {
	repo := newInviteCodeRepoFake()
	userRepo := &userRepoStub{nextID: 501}
	settings := map[string]string{
		SettingKeyRegistrationEnabled:       "true",
		"registration_invite_code_enabled":  "true",
		"registration_invite_code_required": "true",
	}
	auth := newAuthService(userRepo, settings, nil, nil)
	auth.SetInviteCodeService(NewInviteCodeService(repo, auth.settingService, nil, nil))

	_, _, err := auth.RegisterWithInviteCode(
		context.Background(),
		"required@example.com",
		"Password123!",
		"",
		"",
		"",
		"",
		"   ",
		"203.0.113.2",
	)
	require.ErrorIs(t, err, ErrInviteCodeRequired)
	require.Empty(t, userRepo.created)
	require.Zero(t, repo.reserveCalls)
}

func TestAuthService_RegisterWithInviteCode_InvalidFormat(t *testing.T) {
	repo := newInviteCodeRepoFake()
	userRepo := &userRepoStub{nextID: 501}
	settings := map[string]string{
		SettingKeyRegistrationEnabled:      "true",
		"registration_invite_code_enabled": "true",
	}
	auth := newAuthService(userRepo, settings, nil, nil)
	auth.SetInviteCodeService(NewInviteCodeService(repo, auth.settingService, nil, nil))

	_, _, err := auth.RegisterWithInviteCode(
		context.Background(),
		"invalid@example.com",
		"Password123!",
		"",
		"",
		"",
		"",
		"bad code!",
		"203.0.113.3",
	)
	require.ErrorIs(t, err, ErrInviteCodeInvalid)
	require.Empty(t, userRepo.created)
	require.Zero(t, repo.reserveCalls)
}

func TestAuthService_RegisterWithInviteCode_RewardsAndSourceIP(t *testing.T) {
	repo := newInviteCodeRepoFake()
	repo.users[2] = true
	inviterID := int64(2)
	repo.items[1] = &domain.InviteCode{
		ID:                 1,
		Code:               "winter-2026",
		Name:               "冬季活动",
		Enabled:            true,
		MaxClaims:          10,
		InviteeBonusReward: decimal.RequireFromString("5"),
		InviterBonusReward: decimal.RequireFromString("2"),
		InviterUserID:      &inviterID,
	}
	userRepo := &userRepoStub{nextID: 501}
	settings := map[string]string{
		SettingKeyRegistrationEnabled:       "true",
		"registration_invite_code_enabled":  "true",
		"registration_invite_code_required": "true",
	}
	auth := newAuthService(userRepo, settings, nil, nil)
	recorder := &recordingInviteCodeApplier{delegate: NewInviteCodeService(repo, auth.settingService, nil, nil)}
	auth.SetInviteCodeService(recorder)

	_, user, err := auth.RegisterWithInviteCode(
		context.Background(),
		"rewards@example.com",
		"Password123!",
		"",
		"",
		"",
		"",
		"  WINTER-2026 ",
		"203.0.113.7",
	)
	require.NoError(t, err)
	require.Equal(t, int64(501), user.ID)
	require.InDelta(t, 8.5, user.Balance, 0.00000001)
	require.InDelta(t, 8.5, user.BonusBalance, 0.00000001)
	require.InDelta(t, 0, user.PaidBalance, 0.00000001)
	require.Equal(t, int64(1), repo.items[1].ClaimedCount)
	require.Equal(t, 1, repo.reserveCalls)
	require.Equal(t, 1, repo.applyCalls)
	require.Equal(t, "203.0.113.7", repo.lastSourceIP)
	require.Len(t, repo.claims, 1)
	claim := repo.claims[0]
	require.Equal(t, domain.InviteCodeRewardStatusCredited, claim.RewardStatus)
	require.True(t, claim.InviteeRewardAmount.Equal(decimal.RequireFromString("5")))
	require.True(t, claim.InviterRewardAmount.Equal(decimal.RequireFromString("2")))
	require.NotNil(t, claim.InviterUserID)
	require.Equal(t, int64(2), *claim.InviterUserID)

	require.Len(t, recorder.records, 1)
	require.Equal(t, int64(501), recorder.records[0].userID)
	require.NotNil(t, recorder.records[0].inviterID)
	require.Equal(t, int64(2), *recorder.records[0].inviterID)
}

func TestAuthService_RegisterWithInviteCode_NoRewardStatus(t *testing.T) {
	repo := newInviteCodeRepoFake()
	repo.users[2] = true
	inviterID := int64(2)
	repo.items[1] = &domain.InviteCode{
		ID:                 1,
		Code:               "no-reward",
		Name:               "零奖励",
		Enabled:            true,
		InviteeBonusReward: decimal.Zero,
		InviterBonusReward: decimal.Zero,
		InviterUserID:      &inviterID,
	}
	userRepo := &userRepoStub{nextID: 502}
	settings := map[string]string{
		SettingKeyRegistrationEnabled:      "true",
		"registration_invite_code_enabled": "true",
	}
	auth := newAuthService(userRepo, settings, nil, nil)
	recorder := &recordingInviteCodeApplier{delegate: NewInviteCodeService(repo, auth.settingService, nil, nil)}
	auth.SetInviteCodeService(recorder)

	_, user, err := auth.RegisterWithInviteCode(
		context.Background(),
		"noreward@example.com",
		"Password123!",
		"",
		"",
		"",
		"",
		"no-reward",
		"203.0.113.8",
	)
	require.NoError(t, err)
	require.InDelta(t, 3.5, user.Balance, 0.00000001)
	require.Len(t, repo.claims, 1)
	require.Equal(t, domain.InviteCodeRewardStatusNoReward, repo.claims[0].RewardStatus)
	require.Empty(t, recorder.records)
}

func TestAuthService_RegisterWithInviteCode_ErrorsRollbackBeforeUserCreation(t *testing.T) {
	tests := []struct {
		name string
		item *domain.InviteCode
		want error
	}{
		{
			name: "expired",
			item: &domain.InviteCode{
				ID:      1,
				Code:    "expired-code",
				Name:    "过期",
				Enabled: true,
				EndsAt:  inviteCodeTimePointer(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)),
			},
			want: ErrInviteCodeExpired,
		},
		{
			name: "limit reached",
			item: &domain.InviteCode{
				ID:           2,
				Code:         "full-code",
				Name:         "满额",
				Enabled:      true,
				MaxClaims:    1,
				ClaimedCount: 1,
			},
			want: ErrInviteCodeLimitReached,
		},
		{
			name: "disabled",
			item: &domain.InviteCode{
				ID:      3,
				Code:    "disabled-code",
				Name:    "停用",
				Enabled: false,
			},
			want: ErrInviteCodeInvalid,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newInviteCodeRepoFake()
			repo.items[tc.item.ID] = cloneInviteCode(tc.item)
			userRepo := &userRepoStub{nextID: 503}
			settings := map[string]string{
				SettingKeyRegistrationEnabled:      "true",
				"registration_invite_code_enabled": "true",
			}
			auth := newAuthService(userRepo, settings, nil, nil)
			auth.SetInviteCodeService(NewInviteCodeService(repo, auth.settingService, nil, nil))

			_, _, err := auth.RegisterWithInviteCode(
				context.Background(),
				tc.name+"@example.com",
				"Password123!",
				"",
				"",
				"",
				"",
				tc.item.Code,
				"203.0.113.9",
			)
			require.ErrorIs(t, err, tc.want)
			require.Empty(t, userRepo.created)
			require.Zero(t, repo.applyCalls)
		})
	}
}

func TestAuthService_RegisterWithVerification_PreservesLegacyEntry(t *testing.T) {
	repo := newInviteCodeRepoFake()
	userRepo := &userRepoStub{nextID: 504}
	settings := map[string]string{
		SettingKeyRegistrationEnabled:       "true",
		"registration_invite_code_enabled":  "false",
		"registration_invite_code_required": "true",
	}
	auth := newAuthService(userRepo, settings, nil, nil)
	auth.SetInviteCodeService(NewInviteCodeService(repo, auth.settingService, nil, nil))

	_, user, err := auth.RegisterWithVerification(
		context.Background(),
		"legacy@example.com",
		"Password123!",
		"",
		"",
		"",
		"",
	)
	require.NoError(t, err)
	require.NotNil(t, user)
	require.Zero(t, repo.reserveCalls)
}

func inviteCodeInt64Pointer(value int64) *int64 {
	return &value
}

func inviteCodeTimePointer(value time.Time) *time.Time {
	return &value
}

func validInviteCodeUpdateInput() domain.UpdateInviteCodeInput {
	return domain.UpdateInviteCodeInput{
		Name:               "更新名称",
		CampaignTag:        "winter",
		Enabled:            true,
		MaxClaims:          10,
		InviteeBonusReward: decimal.Zero,
		InviterBonusReward: decimal.Zero,
	}
}
