import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'

export const ADMIN_INVITE_CODE_ERROR_KEYS: Record<string, string> = {
  INVITE_CODE_EXISTS: 'admin.inviteCodes.errors.INVITE_CODE_EXISTS',
  INVITE_CODE_NOT_FOUND: 'admin.inviteCodes.errors.INVITE_CODE_NOT_FOUND',
  INVITE_CODE_IMMUTABLE: 'admin.inviteCodes.errors.INVITE_CODE_IMMUTABLE',
  INVITE_CODE_CLAIMED_COUNT_READ_ONLY:
    'admin.inviteCodes.errors.INVITE_CODE_CLAIMED_COUNT_READ_ONLY',
  INVITE_CODE_LIMIT_BELOW_CLAIMED:
    'admin.inviteCodes.errors.INVITE_CODE_LIMIT_BELOW_CLAIMED',
  INVITE_CODE_HAS_CLAIMS: 'admin.inviteCodes.errors.INVITE_CODE_HAS_CLAIMS'
}

export const REGISTRATION_INVITE_CODE_ERROR_KEYS: Record<string, string> = {
  INVITE_CODE_REQUIRED: 'auth.errors.INVITE_CODE_REQUIRED',
  INVITE_CODE_INVALID: 'auth.errors.INVITE_CODE_INVALID',
  INVITE_CODE_EXPIRED: 'auth.errors.INVITE_CODE_EXPIRED',
  INVITE_CODE_LIMIT_REACHED: 'auth.errors.INVITE_CODE_LIMIT_REACHED'
}

export function resolveAdminInviteCodeError(
  error: unknown,
  t: (key: string) => string,
  fallback: string
): string {
  const code = extractApiErrorCode(error)
  const key = code ? ADMIN_INVITE_CODE_ERROR_KEYS[code] : undefined
  if (key) {
    return t(key)
  }
  return extractApiErrorMessage(error, fallback)
}

export function isRegistrationInviteCodeErrorCode(code: string | undefined): boolean {
  return Boolean(code && REGISTRATION_INVITE_CODE_ERROR_KEYS[code])
}
