import type { LedgerListParams } from '@/types/finance'

export type LedgerOperationKey =
  | 'manualCredit'
  | 'manualCreditReversal'
  | 'checkin'
  | 'redeem'
  | 'refund'
  | 'refundRestore'
  | 'promo'
  | 'inviteReward'
  | 'adminAdd'
  | 'adminSet'
  | 'adminSubtract'
  | 'debit'
  | 'credit'
  | 'bonus'
  | 'reserve'
  | 'settle'
  | 'import'
  | 'initial'
  | 'other'

export interface LedgerOperationOption {
  value: string
  key: LedgerOperationKey
}

const LEDGER_OPERATION_KEY_MAP: Record<string, LedgerOperationKey> = {
  manual_credit: 'manualCredit',
  manual_credit_reversal: 'manualCreditReversal',
  checkin: 'checkin',
  redeem: 'redeem',
  refund: 'refund',
  refund_restore: 'refundRestore',
  promo: 'promo',
  invite_code_reward: 'inviteReward',
  admin_add: 'adminAdd',
  admin_set: 'adminSet',
  admin_subtract: 'adminSubtract',
  debit: 'debit',
  credit: 'credit',
  bonus: 'bonus',
  reserve: 'reserve',
  settle: 'settle',
  import: 'import',
  initial: 'initial',
}

export const LEDGER_OPERATION_OPTIONS: LedgerOperationOption[] = [
  { value: 'manual_credit', key: 'manualCredit' },
  { value: 'manual_credit_reversal', key: 'manualCreditReversal' },
  { value: 'checkin', key: 'checkin' },
  { value: 'redeem', key: 'redeem' },
  { value: 'refund', key: 'refund' },
  { value: 'refund_restore', key: 'refundRestore' },
  { value: 'promo', key: 'promo' },
  { value: 'invite_code_reward', key: 'inviteReward' },
  { value: 'admin_add', key: 'adminAdd' },
  { value: 'admin_set', key: 'adminSet' },
  { value: 'admin_subtract', key: 'adminSubtract' },
  { value: 'debit', key: 'debit' },
  { value: 'credit', key: 'credit' },
  { value: 'bonus', key: 'bonus' },
  { value: 'reserve', key: 'reserve' },
  { value: 'settle', key: 'settle' },
  { value: 'import', key: 'import' },
  { value: 'initial', key: 'initial' }
]

export function ledgerOperationKey(operation: string): LedgerOperationKey {
  return LEDGER_OPERATION_KEY_MAP[operation.trim()] ?? 'other'
}

export function cleanLedgerListParams(
  params: LedgerListParams,
  includePagination = true
): Record<string, string | number> {
  const cleaned: Record<string, string | number> = {}
  if (includePagination) {
    if (params.page !== undefined) cleaned.page = params.page
    if (params.page_size !== undefined) cleaned.page_size = params.page_size
  }
  if (params.user_id !== undefined) cleaned.user_id = params.user_id
  if (params.operator_id !== undefined) cleaned.operator_id = params.operator_id
  if (params.operation?.trim()) cleaned.operation = params.operation.trim()
  if (params.keyword?.trim()) cleaned.keyword = params.keyword.trim()
  if (params.start_at) cleaned.start_at = params.start_at
  if (params.end_at) cleaned.end_at = params.end_at
  if (params.timezone) cleaned.timezone = params.timezone
  return cleaned
}

export function formatLedgerDateInput(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

export function resolveLedgerTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

export type LedgerDatePreset = 'today' | '7d' | '30d'

export function resolveLedgerDatePreset(
  preset: LedgerDatePreset,
  now = new Date()
): { start: string; end: string } {
  const end = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  const offsetDays = preset === 'today' ? 0 : preset === '7d' ? 6 : 29
  const start = new Date(end.getFullYear(), end.getMonth(), end.getDate() - offsetDays)
  return {
    start: formatLedgerDateInput(start),
    end: formatLedgerDateInput(end)
  }
}

export function isLedgerDateRangeValid(start: string, end: string): boolean {
  if (!start || !end) return true
  return start <= end
}
