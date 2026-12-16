import { describe, expect, it } from 'vitest'
import type { AffiliateRebateRecord } from '@/api/admin/affiliates'
import type { AdminOrderExportRow } from '@/types/finance'
import {
  ORDER_CSV_HEADERS,
  REBATE_CSV_HEADERS,
  REFUND_CSV_HEADERS,
  buildAffiliateRebatesCsv,
  buildOrdersCsv,
  buildRefundsCsv,
  fetchAllPages,
  isRefundOrder,
  isRefundStatus,
  type PageResult,
} from '../export'

function makeOrder(overrides: Partial<AdminOrderExportRow> = {}): AdminOrderExportRow {
  return {
    id: 1,
    user_id: 2,
    amount: 10,
    pay_amount: 10,
    fee_rate: 0,
    payment_type: 'alipay',
    out_trade_no: 'ORD-1',
    status: 'COMPLETED',
    order_type: 'balance',
    created_at: '2026-12-16T00:00:00Z',
    expires_at: '2026-12-16T01:00:00Z',
    refund_amount: 0,
    ...overrides,
  }
}

function makeRebate(overrides: Partial<AffiliateRebateRecord> = {}): AffiliateRebateRecord {
  return {
    rebate_id: 7,
    source_type: 'admin_credit',
    source_id: 3,
    source_key: 'credit-3',
    base_amount: 100,
    rate_percent: 10,
    order_id: null,
    out_trade_no: '',
    inviter_id: 4,
    inviter_email: 'inviter@example.com',
    inviter_username: 'inviter',
    invitee_id: 5,
    invitee_email: 'invitee@example.com',
    invitee_username: 'invitee',
    order_amount: null,
    pay_amount: null,
    rebate_amount: 10,
    reversed_amount: 2,
    status: 'active',
    reversed_at: null,
    reverse_reason: 'manual reversal',
    payment_type: '',
    order_status: '',
    created_at: '2026-12-16T00:00:00Z',
    ...overrides,
  }
}

describe('finance exports', () => {
  it('fetches every page for the active filters', async () => {
    const pages: Record<number, PageResult<number>> = {
      1: { items: [1, 2], total: 5, page: 1, page_size: 2, pages: 3 },
      2: { items: [3, 4], total: 5, page: 2, page_size: 2, pages: 3 },
      3: { items: [5], total: 5, page: 3, page_size: 2, pages: 3 },
    }
    const calls: Array<[number, number]> = []

    const items = await fetchAllPages(async (page, pageSize) => {
      calls.push([page, pageSize])
      return pages[page]
    }, 2)

    expect(items).toEqual([1, 2, 3, 4, 5])
    expect(calls).toEqual([
      [1, 2],
      [2, 2],
      [3, 2],
    ])
  })

  it('uses the server page size when computing remaining pages', async () => {
    const calls: Array<[number, number]> = []
    const items = await fetchAllPages(async (page, pageSize) => {
      calls.push([page, pageSize])
      return {
        items: page === 1 ? [1, 2] : [3],
        total: 3,
        page,
        page_size: 2,
        pages: 2,
      }
    }, 100)

    expect(items).toEqual([1, 2, 3])
    expect(calls).toEqual([
      [1, 100],
      [2, 100],
    ])
  })

  it('stops when a page is empty', async () => {
    const calls: number[] = []
    const items = await fetchAllPages(async (page) => {
      calls.push(page)
      return page === 1
        ? { items: [1], total: 10, page: 1, page_size: 1, pages: 10 }
        : { items: [], total: 10, page: 2, page_size: 1, pages: 10 }
    }, 1)

    expect(items).toEqual([1])
    expect(calls).toEqual([1, 2])
  })

  it('returns an empty list when the first page has no rows', async () => {
    let calls = 0
    const items = await fetchAllPages(async () => {
      calls += 1
      return { items: [], total: 0, page: 1, page_size: 100, pages: 1 }
    })

    expect(items).toEqual([])
    expect(calls).toBe(1)
  })

  it('builds order rows with split amounts, refund metadata, and formula guards', () => {
    const csv = buildOrdersCsv([
      makeOrder({
        id: 11,
        user_id: 22,
        user_email: '=cmd@example.com',
        user_name: '  +SUM(A1)',
        out_trade_no: 'ORD,11',
        amount: 100,
        bonus_amount: 5,
        pay_amount: 95,
        refund_amount: 20,
        refund_reason: '@refund',
        refund_requested_by: 'admin-1',
      }),
    ])

    expect(csv.startsWith('\uFEFF')).toBe(true)
    expect(csv).toContain(ORDER_CSV_HEADERS.join(','))
    expect(csv).toContain("'=cmd@example.com")
    expect(csv).toContain("'  +SUM(A1)")
    expect(csv).toContain('"ORD,11"')
    expect(csv).toContain("'@refund")
    expect(csv).toContain('admin-1')
  })

  it('filters refund rows and keeps refund status records', () => {
    expect(isRefundStatus('REFUNDED')).toBe(true)
    expect(isRefundStatus('refund_requested')).toBe(true)
    expect(isRefundStatus('COMPLETED')).toBe(false)

    const regular = makeOrder({ id: 1, status: 'COMPLETED' })
    const statusOnly = makeOrder({ id: 2, status: 'REFUNDED', refund_amount: 0 })
    const partial = makeOrder({
      id: 3,
      status: 'COMPLETED',
      refund_amount: 5,
      refund_reason: '=HYPERLINK("http://example.test")',
    })
    expect(isRefundOrder(regular)).toBe(false)
    expect(isRefundOrder(statusOnly)).toBe(true)
    expect(isRefundOrder(partial)).toBe(true)

    const csv = buildRefundsCsv([regular, statusOnly, partial])
    expect(csv).toContain(REFUND_CSV_HEADERS.join(','))
    const lines = csv.slice(1).trimEnd().split('\r\n')
    expect(lines).toHaveLength(3)
    expect(lines[1]).toContain('2,')
    expect(lines[2]).toContain('3,')
    expect(lines[2]).toContain('\'=HYPERLINK(""http://example.test"")')
    expect(csv).not.toContain('\r\n1,')
  })

  it('builds affiliate rebate rows with amounts, reason, and formula guards', () => {
    const csv = buildAffiliateRebatesCsv([
      makeRebate({
        source_key: '=source',
        reverse_reason: '@reverse',
      }),
    ])

    expect(csv).toContain(REBATE_CSV_HEADERS.join(','))
    expect(csv).toContain("'=source")
    expect(csv).toContain("'@reverse")
    expect(csv).toContain('inviter@example.com')
    expect(csv).toContain('invitee@example.com')
    expect(csv).toContain(',10,')
  })
})
