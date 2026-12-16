import { describe, expect, it } from 'vitest'
import type { InviteCode } from '@/types/inviteCode'
import {
  buildInviteCodePayload,
  buildInviteCodeTogglePayload,
  createEmptyInviteCodeForm,
  createInviteCodeFormFromModel,
  formatInviteCodeReward,
  validateInviteCodeForm
} from '../inviteCodeForm'

const baseInviteCode: InviteCode = {
  id: 1,
  code: 'winter-2026',
  name: '冬季活动',
  campaign_tag: 'winter',
  remark: '备注',
  enabled: true,
  max_claims: 100,
  claimed_count: 10,
  remaining_claims: 90,
  unlimited: false,
  starts_at: '2026-12-18T02:00:00Z',
  ends_at: '2026-12-20T02:00:00Z',
  invitee_bonus_reward: '5.00000000',
  inviter_bonus_reward: '2.00000000',
  inviter_user_id: 3,
  inviter_username: 'helper',
  created_by: 1,
  created_by_username: 'admin',
  created_at: '2026-12-16T00:00:00Z',
  updated_at: '2026-12-16T00:00:00Z'
}

describe('invite code form validation', () => {
  it('rejects invalid name, code, limit, time range, inviter and reward values', () => {
    const form = createEmptyInviteCodeForm()
    form.code = 'Bad Code!'
    form.max_claims = '1000000001'
    form.inviter_user_id = '0'
    form.starts_at = '2026-12-20T10:00'
    form.ends_at = '2026-12-20T10:00'
    form.invitee_bonus_reward = '1.123456789'
    form.inviter_bonus_reward = '-1'

    const errors = validateInviteCodeForm(form, 'create')

    expect(errors.name).toBe('admin.inviteCodes.validation.nameRequired')
    expect(errors.code).toBe('admin.inviteCodes.validation.codeInvalid')
    expect(errors.max_claims).toBe('admin.inviteCodes.validation.maxClaimsInvalid')
    expect(errors.inviter_user_id).toBe('admin.inviteCodes.validation.inviterUserIdInvalid')
    expect(errors.ends_at).toBe('admin.inviteCodes.validation.timeRangeInvalid')
    expect(errors.invitee_bonus_reward).toBe('admin.inviteCodes.validation.rewardInvalid')
    expect(errors.inviter_bonus_reward).toBe('admin.inviteCodes.validation.rewardInvalid')
  })

  it('rejects a configured limit below the claimed count in edit mode but allows zero', () => {
    const form = createInviteCodeFormFromModel(baseInviteCode)
    form.max_claims = '9'

    expect(validateInviteCodeForm(form, 'edit', baseInviteCode).max_claims).toBe(
      'admin.inviteCodes.validation.maxClaimsBelowClaimed'
    )

    form.max_claims = '0'
    expect(validateInviteCodeForm(form, 'edit', baseInviteCode).max_claims).toBe('')
  })

  it('normalizes a valid create payload and converts local times to RFC3339', () => {
    const form = createEmptyInviteCodeForm()
    form.code = ' Winter-2026 '
    form.name = ' 冬季活动 '
    form.campaign_tag = ' winter '
    form.remark = ' 活动备注 '
    form.max_claims = '25'
    form.starts_at = '2026-12-18T10:00'
    form.ends_at = '2026-12-19T10:00'
    form.inviter_user_id = '9'
    form.invitee_bonus_reward = '5.00000000'
    form.inviter_bonus_reward = '2.5'

    const { errors, payload } = buildInviteCodePayload(form, 'create')

    expect(Object.values(errors).every((value) => value === '')).toBe(true)
    expect(payload).toMatchObject({
      code: 'winter-2026',
      name: '冬季活动',
      campaign_tag: 'winter',
      remark: '活动备注',
      enabled: true,
      max_claims: 25,
      inviter_user_id: 9,
      invitee_bonus_reward: '5.00000000',
      inviter_bonus_reward: '2.5'
    })
    expect(payload?.starts_at).toBe(new Date(2026, 11, 18, 10, 0, 0).toISOString())
    expect(payload?.ends_at).toBe(new Date(2026, 11, 19, 10, 0, 0).toISOString())
  })

  it('omits immutable and read-only fields when building an update payload', () => {
    const form = createInviteCodeFormFromModel(baseInviteCode)
    form.max_claims = '0'
    form.enabled = false

    const { errors, payload } = buildInviteCodePayload(form, 'edit', baseInviteCode)

    expect(Object.values(errors).every((value) => value === '')).toBe(true)
    expect(payload).not.toHaveProperty('code')
    expect(payload).not.toHaveProperty('claimed_count')
    expect(payload).toMatchObject({ max_claims: 0, enabled: false })
  })

  it('builds a full editable payload for enable or disable actions', () => {
    expect(buildInviteCodeTogglePayload(baseInviteCode, false)).toEqual({
      name: '冬季活动',
      campaign_tag: 'winter',
      remark: '备注',
      enabled: false,
      max_claims: 100,
      starts_at: '2026-12-18T02:00:00Z',
      ends_at: '2026-12-20T02:00:00Z',
      inviter_user_id: 3,
      invitee_bonus_reward: '5.00000000',
      inviter_bonus_reward: '2.00000000'
    })
  })

  it('formats reward amounts while preserving small fractional digits', () => {
    expect(formatInviteCodeReward('5.00000000')).toBe('$5.00')
    expect(formatInviteCodeReward('0.00000001')).toBe('$0.00000001')
  })
})
