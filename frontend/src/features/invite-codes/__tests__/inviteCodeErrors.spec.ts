import { describe, expect, it } from 'vitest'
import {
  ADMIN_INVITE_CODE_ERROR_KEYS,
  isRegistrationInviteCodeErrorCode,
  resolveAdminInviteCodeError
} from '../inviteCodeErrors'

describe('invite code errors', () => {
  it('maps every administrator invite code error to an explicit message key', () => {
    for (const code of Object.keys(ADMIN_INVITE_CODE_ERROR_KEYS)) {
      expect(
        resolveAdminInviteCodeError(
          { reason: code, message: 'server message' },
          (key) => key,
          'fallback'
        )
      ).toBe(`admin.inviteCodes.errors.${code}`)
    }
  })

  it('falls back to the server message and then the provided fallback', () => {
    expect(
      resolveAdminInviteCodeError({ reason: 'UNKNOWN', message: 'server message' }, (key) => key, 'fallback')
    ).toBe('server message')
    expect(resolveAdminInviteCodeError({}, (key) => key, 'fallback')).toBe('fallback')
  })

  it('recognizes registration invite code errors', () => {
    expect(isRegistrationInviteCodeErrorCode('INVITE_CODE_REQUIRED')).toBe(true)
    expect(isRegistrationInviteCodeErrorCode('INVITE_CODE_INVALID')).toBe(true)
    expect(isRegistrationInviteCodeErrorCode('INVITE_CODE_EXPIRED')).toBe(true)
    expect(isRegistrationInviteCodeErrorCode('INVITE_CODE_LIMIT_REACHED')).toBe(true)
    expect(isRegistrationInviteCodeErrorCode('EMAIL_BLOCKED')).toBe(false)
  })
})
