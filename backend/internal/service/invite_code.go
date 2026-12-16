package service

import "github.com/Wei-Shaw/sub2api/internal/domain"

const (
	InviteCodeRewardStatusCredited = domain.InviteCodeRewardStatusCredited
	InviteCodeRewardStatusNoReward = domain.InviteCodeRewardStatusNoReward
)

var (
	ErrInviteCodeRequired             = domain.ErrInviteCodeRequired
	ErrInviteCodeInvalid              = domain.ErrInviteCodeInvalid
	ErrInviteCodeExpired              = domain.ErrInviteCodeExpired
	ErrInviteCodeLimitReached         = domain.ErrInviteCodeLimitReached
	ErrInviteCodeExists               = domain.ErrInviteCodeExists
	ErrInviteCodeNotFound             = domain.ErrInviteCodeNotFound
	ErrInviteCodeImmutable            = domain.ErrInviteCodeImmutable
	ErrInviteCodeClaimedCountReadOnly = domain.ErrInviteCodeClaimedCountReadOnly
	ErrInviteCodeLimitBelowClaimed    = domain.ErrInviteCodeLimitBelowClaimed
	ErrInviteCodeHasClaims            = domain.ErrInviteCodeHasClaims
)

type InviteCode = domain.InviteCode
type InviteCodeClaim = domain.InviteCodeClaim
type InviteCodeSummary = domain.InviteCodeSummary
type PublicInviteCodeInfo = domain.PublicInviteCodeInfo
type InviteCodeListFilter = domain.InviteCodeListFilter
type CreateInviteCodeInput = domain.CreateInviteCodeInput
type UpdateInviteCodeInput = domain.UpdateInviteCodeInput
type InviteCodeClaimOutcome = domain.InviteCodeClaimOutcome
