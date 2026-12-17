import { describe, expect, it } from 'vitest'
import {
  LEDGER_OPERATION_OPTIONS,
  cleanLedgerListParams,
  formatLedgerDateInput,
  isLedgerDateRangeValid,
  ledgerOperationKey,
  resolveLedgerDatePreset,
} from '../ledger'

describe('ledger utils', () => {
  it('maps known operations and falls back to other', () => {
    expect(ledgerOperationKey('manual_credit')).toBe('manualCredit')
    expect(ledgerOperationKey('  checkin  ')).toBe('checkin')
    expect(ledgerOperationKey('refund_restore')).toBe('refundRestore')
    expect(ledgerOperationKey('unknown_operation')).toBe('other')
    expect(ledgerOperationKey('')).toBe('other')
  })

  it('exposes unique operation option values', () => {
    const values = LEDGER_OPERATION_OPTIONS.map((option) => option.value)
    expect(new Set(values).size).toBe(values.length)
    expect(values).toContain('manual_credit')
    expect(values).toContain('checkin')
  })

  it('cleans list params and omits blank values', () => {
    expect(
      cleanLedgerListParams({
        page: 1,
        page_size: 20,
        user_id: 7,
        operator_id: 3,
        operation: ' manual_credit ',
        keyword: '  user@example.com ',
        start_at: '2026-12-17',
        end_at: '',
        timezone: 'Asia/Shanghai',
      })
    ).toEqual({
      page: 1,
      page_size: 20,
      user_id: 7,
      operator_id: 3,
      operation: 'manual_credit',
      keyword: 'user@example.com',
      start_at: '2026-12-17',
      timezone: 'Asia/Shanghai',
    })
    expect(
      cleanLedgerListParams({ page: 2, page_size: 50, user_id: 7 }, false)
    ).toEqual({ user_id: 7 })
  })

  it('formats dates and resolves presets in local time', () => {
    const now = new Date(2026, 11, 17, 15, 30, 0)
    expect(formatLedgerDateInput(now)).toBe('2026-12-17')
    expect(resolveLedgerDatePreset('today', now)).toEqual({
      start: '2026-12-17',
      end: '2026-12-17',
    })
    expect(resolveLedgerDatePreset('7d', now)).toEqual({
      start: '2026-12-11',
      end: '2026-12-17',
    })
    expect(resolveLedgerDatePreset('30d', now)).toEqual({
      start: '2026-11-18',
      end: '2026-12-17',
    })
  })

  it('validates date ranges only when both ends are present', () => {
    expect(isLedgerDateRangeValid('', '')).toBe(true)
    expect(isLedgerDateRangeValid('', '2026-12-17')).toBe(true)
    expect(isLedgerDateRangeValid('2026-12-17', '2026-12-17')).toBe(true)
    expect(isLedgerDateRangeValid('2026-12-16', '2026-12-17')).toBe(true)
    expect(isLedgerDateRangeValid('2026-12-18', '2026-12-17')).toBe(false)
  })
})
