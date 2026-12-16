export const INVITE_CODE_MIN_LENGTH = 3
export const INVITE_CODE_MAX_LENGTH = 64
export const INVITE_CODE_PATTERN = /^[a-z0-9][a-z0-9_-]{2,63}$/
export const INVITE_CODE_MAX_CLAIMS = 1_000_000_000

export function normalizeInviteCode(value: string): string {
  return value.trim().toLowerCase()
}

export function normalizeInviteCodePrefill(value: string): string {
  return value.trim()
}

export function isInviteCodeFormatValid(value: string): boolean {
  const normalized = normalizeInviteCode(value)
  return (
    normalized.length >= INVITE_CODE_MIN_LENGTH &&
    normalized.length <= INVITE_CODE_MAX_LENGTH &&
    INVITE_CODE_PATTERN.test(normalized)
  )
}

export function readInviteCodeQueryValue(value: unknown): string {
  if (typeof value === 'string') {
    return normalizeInviteCodePrefill(value)
  }
  if (Array.isArray(value)) {
    const first = value.find(
      (item): item is string => typeof item === 'string' && item.trim().length > 0
    )
    return first ? normalizeInviteCodePrefill(first) : ''
  }
  return ''
}
