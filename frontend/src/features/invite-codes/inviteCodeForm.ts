import type {
  CreateInviteCodeRequest,
  InviteCode,
  UpdateInviteCodeRequest
} from '@/types/inviteCode'
import {
  INVITE_CODE_MAX_CLAIMS,
  INVITE_CODE_MAX_LENGTH,
  INVITE_CODE_MIN_LENGTH,
  INVITE_CODE_PATTERN,
  normalizeInviteCode
} from './inviteCode'

export type InviteCodeFormMode = 'create' | 'edit'

export interface InviteCodeFormState {
  code: string
  name: string
  campaign_tag: string
  remark: string
  enabled: boolean
  max_claims: string
  starts_at: string
  ends_at: string
  inviter_user_id: string
  invitee_bonus_reward: string
  inviter_bonus_reward: string
}

export type InviteCodeFormErrors = Record<keyof InviteCodeFormState, string>

export type InviteCodeFormPayload = CreateInviteCodeRequest | UpdateInviteCodeRequest

export function createEmptyInviteCodeForm(): InviteCodeFormState {
  return {
    code: '',
    name: '',
    campaign_tag: '',
    remark: '',
    enabled: true,
    max_claims: '100',
    starts_at: '',
    ends_at: '',
    inviter_user_id: '',
    invitee_bonus_reward: '0',
    inviter_bonus_reward: '0'
  }
}

export function createInviteCodeFormFromModel(model: InviteCode): InviteCodeFormState {
  return {
    code: model.code,
    name: model.name,
    campaign_tag: model.campaign_tag,
    remark: model.remark,
    enabled: model.enabled,
    max_claims: String(model.max_claims),
    starts_at: toDateTimeLocalInput(model.starts_at),
    ends_at: toDateTimeLocalInput(model.ends_at),
    inviter_user_id: model.inviter_user_id === null ? '' : String(model.inviter_user_id),
    invitee_bonus_reward: model.invitee_bonus_reward || '0',
    inviter_bonus_reward: model.inviter_bonus_reward || '0'
  }
}

function emptyErrors(): InviteCodeFormErrors {
  return {
    code: '',
    name: '',
    campaign_tag: '',
    remark: '',
    enabled: '',
    max_claims: '',
    starts_at: '',
    ends_at: '',
    inviter_user_id: '',
    invitee_bonus_reward: '',
    inviter_bonus_reward: ''
  }
}

export function createEmptyInviteCodeFormErrors(): InviteCodeFormErrors {
  return emptyErrors()
}

function characterLength(value: string): number {
  return Array.from(value).length
}

function asString(value: unknown): string {
  return value === null || value === undefined ? '' : String(value)
}

function isValidRewardAmount(value: string): boolean {
  const match = /^(\d+)(?:\.(\d{1,8}))?$/.exec(asString(value).trim())
  if (!match) {
    return false
  }
  const integerPart = match[1].replace(/^0+(?=\d)/, '')
  return integerPart.length <= 12
}

function parseDateTimeLocalValue(value: string): number | null {
  const normalized = asString(value).trim()
  if (!normalized) {
    return null
  }
  const match = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})(?::(\d{2}))?$/.exec(normalized)
  if (!match) {
    return null
  }
  const year = Number(match[1])
  const month = Number(match[2])
  const day = Number(match[3])
  const hours = Number(match[4])
  const minutes = Number(match[5])
  const seconds = match[6] ? Number(match[6]) : 0
  const date = new Date(year, month - 1, day, hours, minutes, seconds, 0)
  if (year >= 0 && year < 100) {
    date.setFullYear(year)
  }
  if (
    date.getFullYear() !== year ||
    date.getMonth() !== month - 1 ||
    date.getDate() !== day ||
    date.getHours() !== hours ||
    date.getMinutes() !== minutes ||
    date.getSeconds() !== seconds
  ) {
    return null
  }
  return date.getTime()
}

function toDateTimeLocalInput(value: string | null): string {
  if (!value) {
    return ''
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  const pad = (part: number) => String(part).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(
    date.getHours()
  )}:${pad(date.getMinutes())}`
}

function toIsoDateTimeOrNull(value: string): string | null {
  const milliseconds = parseDateTimeLocalValue(value)
  return milliseconds === null ? null : new Date(milliseconds).toISOString()
}

export function validateInviteCodeForm(
  form: InviteCodeFormState,
  mode: InviteCodeFormMode,
  model?: InviteCode | null
): InviteCodeFormErrors {
  const errors = emptyErrors()
  const name = asString(form.name).trim()
  if (!name) {
    errors.name = 'admin.inviteCodes.validation.nameRequired'
  } else if (characterLength(name) > 100) {
    errors.name = 'admin.inviteCodes.validation.nameTooLong'
  }

  const code = normalizeInviteCode(asString(form.code))
  if (
    mode === 'create' &&
    code &&
    (code.length < INVITE_CODE_MIN_LENGTH ||
      code.length > INVITE_CODE_MAX_LENGTH ||
      !INVITE_CODE_PATTERN.test(code))
  ) {
    errors.code = 'admin.inviteCodes.validation.codeInvalid'
  }

  if (characterLength(asString(form.campaign_tag).trim()) > 50) {
    errors.campaign_tag = 'admin.inviteCodes.validation.campaignTagTooLong'
  }
  if (characterLength(asString(form.remark).trim()) > 500) {
    errors.remark = 'admin.inviteCodes.validation.remarkTooLong'
  }

  const maxClaimsRaw = asString(form.max_claims).trim()
  if (!/^\d+$/.test(maxClaimsRaw)) {
    errors.max_claims = 'admin.inviteCodes.validation.maxClaimsInvalid'
  } else {
    const maxClaims = Number(maxClaimsRaw)
    if (!Number.isSafeInteger(maxClaims) || maxClaims > INVITE_CODE_MAX_CLAIMS) {
      errors.max_claims = 'admin.inviteCodes.validation.maxClaimsInvalid'
    } else if (
      mode === 'edit' &&
      model &&
      maxClaims > 0 &&
      maxClaims < model.claimed_count
    ) {
      errors.max_claims = 'admin.inviteCodes.validation.maxClaimsBelowClaimed'
    }
  }

  const startsAtRaw = asString(form.starts_at)
  const endsAtRaw = asString(form.ends_at)
  const startsAt = parseDateTimeLocalValue(startsAtRaw)
  const endsAt = parseDateTimeLocalValue(endsAtRaw)
  if (startsAtRaw.trim() && startsAt === null) {
    errors.starts_at = 'admin.inviteCodes.validation.startsAtInvalid'
  }
  if (endsAtRaw.trim() && endsAt === null) {
    errors.ends_at = 'admin.inviteCodes.validation.endsAtInvalid'
  }
  if (startsAt !== null && endsAt !== null && startsAt >= endsAt) {
    errors.ends_at = 'admin.inviteCodes.validation.timeRangeInvalid'
  }

  const inviterUserIdRaw = asString(form.inviter_user_id).trim()
  if (inviterUserIdRaw) {
    const inviterUserId = Number(inviterUserIdRaw)
    if (
      !/^[1-9]\d*$/.test(inviterUserIdRaw) ||
      !Number.isSafeInteger(inviterUserId)
    ) {
      errors.inviter_user_id = 'admin.inviteCodes.validation.inviterUserIdInvalid'
    }
  }

  if (!isValidRewardAmount(asString(form.invitee_bonus_reward))) {
    errors.invitee_bonus_reward = 'admin.inviteCodes.validation.rewardInvalid'
  }
  if (!isValidRewardAmount(asString(form.inviter_bonus_reward))) {
    errors.inviter_bonus_reward = 'admin.inviteCodes.validation.rewardInvalid'
  }

  return errors
}

export function hasInviteCodeFormErrors(errors: InviteCodeFormErrors): boolean {
  return Object.values(errors).some((value) => value.length > 0)
}

export function buildInviteCodePayload(
  form: InviteCodeFormState,
  mode: InviteCodeFormMode,
  model?: InviteCode | null
): { errors: InviteCodeFormErrors; payload: InviteCodeFormPayload | null } {
  const errors = validateInviteCodeForm(form, mode, model)
  if (hasInviteCodeFormErrors(errors)) {
    return { errors, payload: null }
  }

  const shared: UpdateInviteCodeRequest = {
    name: asString(form.name).trim(),
    campaign_tag: asString(form.campaign_tag).trim(),
    remark: asString(form.remark).trim(),
    enabled: form.enabled,
    max_claims: Number(asString(form.max_claims).trim()),
    starts_at: toIsoDateTimeOrNull(asString(form.starts_at)),
    ends_at: toIsoDateTimeOrNull(asString(form.ends_at)),
    inviter_user_id: asString(form.inviter_user_id).trim()
      ? Number(asString(form.inviter_user_id).trim())
      : null,
    invitee_bonus_reward: asString(form.invitee_bonus_reward).trim(),
    inviter_bonus_reward: asString(form.inviter_bonus_reward).trim()
  }

  if (mode === 'create') {
    return {
      errors,
      payload: {
        code: normalizeInviteCode(asString(form.code)),
        ...shared
      }
    }
  }

  return { errors, payload: shared }
}

export function buildInviteCodeTogglePayload(
  model: InviteCode,
  enabled: boolean
): UpdateInviteCodeRequest {
  return {
    name: model.name,
    campaign_tag: model.campaign_tag,
    remark: model.remark,
    enabled,
    max_claims: model.max_claims,
    starts_at: model.starts_at,
    ends_at: model.ends_at,
    inviter_user_id: model.inviter_user_id,
    invitee_bonus_reward: model.invitee_bonus_reward,
    inviter_bonus_reward: model.inviter_bonus_reward
  }
}

export function formatInviteCodeReward(value: string | null | undefined): string {
  const raw = (value ?? '0').trim()
  const match = /^(\d+)(?:\.(\d+))?$/.exec(raw)
  if (!match) {
    return `$${raw || '0'}`
  }
  const integer = match[1].replace(/^0+(?=\d)/, '') || '0'
  let fraction = (match[2] ?? '').replace(/0+$/, '')
  if (fraction.length < 2) {
    fraction = fraction.padEnd(2, '0')
  }
  return `$${integer}.${fraction}`
}
