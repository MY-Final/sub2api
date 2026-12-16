import type { AffiliateRebateRecord } from '@/api/admin/affiliates'
import type { AdminOrderExportRow } from '@/types/finance'
import { buildCsvContent } from '@/utils/csv'

export interface PageResult<T> {
  items: T[]
  total?: number
  pages?: number
  page?: number
  page_size?: number
}

export async function fetchAllPages<T>(
  fetchPage: (page: number, pageSize: number) => Promise<PageResult<T>>,
  pageSize = 100,
): Promise<T[]> {
  const first = await fetchPage(1, pageSize)
  const items: T[] = [...(first.items ?? [])]
  if (items.length === 0) return items

  const effectivePageSize = Number(first.page_size) > 0 ? Number(first.page_size) : pageSize
  const total = Number(first.total)
  const pages = Number(first.pages) > 0
    ? Number(first.pages)
    : Number.isFinite(total) && total > 0
      ? Math.ceil(total / effectivePageSize)
      : 1

  for (let page = 2; page <= pages; page += 1) {
    const next = await fetchPage(page, pageSize)
    if (!next.items?.length) break
    items.push(...next.items)
  }
  return items
}

export const ORDER_CSV_HEADERS = [
  'record_id',
  'user_id',
  'user_email',
  'user_name',
  'order_no',
  'order_type',
  'status',
  'amount',
  'bonus_amount',
  'pay_amount',
  'currency',
  'payment_type',
  'fee_rate',
  'created_at',
  'paid_at',
  'completed_at',
  'expires_at',
  'refund_amount',
  'refund_reason',
  'refund_requested_at',
  'refund_requested_by',
  'refund_request_reason',
  'refund_at',
  'plan_id',
  'provider_instance_id',
] as const

export function buildOrdersCsv(orders: AdminOrderExportRow[]): string {
  const rows = orders.map((order) => [
    order.id,
    order.user_id,
    order.user_email ?? '',
    order.user_name ?? '',
    order.out_trade_no ?? '',
    order.order_type ?? '',
    order.status ?? '',
    order.amount ?? '',
    order.bonus_amount ?? 0,
    order.pay_amount ?? '',
    order.currency ?? '',
    order.payment_type ?? '',
    order.fee_rate ?? '',
    order.created_at ?? '',
    order.paid_at ?? '',
    order.completed_at ?? '',
    order.expires_at ?? '',
    order.refund_amount ?? 0,
    order.refund_reason ?? '',
    order.refund_requested_at ?? '',
    order.refund_requested_by ?? '',
    order.refund_request_reason ?? '',
    order.refund_at ?? '',
    order.plan_id ?? '',
    order.provider_instance_id ?? '',
  ])
  return buildCsvContent(ORDER_CSV_HEADERS, rows)
}

const REFUND_STATUSES = new Set([
  'REFUND_REQUESTED',
  'REFUNDING',
  'REFUND_PENDING',
  'REFUND_FAILED',
  'REFUNDED',
  'PARTIALLY_REFUNDED',
])

export function isRefundStatus(status: string | null | undefined): boolean {
  return REFUND_STATUSES.has(String(status ?? '').toUpperCase())
}

export function isRefundOrder(order: AdminOrderExportRow): boolean {
  const status = String(order.status ?? '').toUpperCase()
  if (isRefundStatus(status)) return true
  if (Number(order.refund_amount ?? 0) > 0) return true
  return Boolean(
    order.refund_requested_at ||
    order.refund_at ||
    order.refund_reason ||
    order.refund_request_reason,
  )
}

export const REFUND_CSV_HEADERS = [
  'record_id',
  'order_no',
  'user_id',
  'user_email',
  'user_name',
  'order_type',
  'status',
  'amount',
  'pay_amount',
  'currency',
  'payment_type',
  'refund_amount',
  'refund_reason',
  'refund_requested_at',
  'refund_requested_by',
  'refund_request_reason',
  'refund_at',
  'created_at',
  'paid_at',
  'completed_at',
] as const

export function buildRefundsCsv(orders: AdminOrderExportRow[]): string {
  const rows = orders.filter(isRefundOrder).map((order) => [
    order.id,
    order.out_trade_no ?? '',
    order.user_id,
    order.user_email ?? '',
    order.user_name ?? '',
    order.order_type ?? '',
    order.status ?? '',
    order.amount ?? '',
    order.pay_amount ?? '',
    order.currency ?? '',
    order.payment_type ?? '',
    order.refund_amount ?? 0,
    order.refund_reason ?? '',
    order.refund_requested_at ?? '',
    order.refund_requested_by ?? '',
    order.refund_request_reason ?? '',
    order.refund_at ?? '',
    order.created_at ?? '',
    order.paid_at ?? '',
    order.completed_at ?? '',
  ])
  return buildCsvContent(REFUND_CSV_HEADERS, rows)
}

export const REBATE_CSV_HEADERS = [
  'rebate_id',
  'source_type',
  'source_id',
  'source_key',
  'order_id',
  'order_no',
  'inviter_id',
  'inviter_email',
  'inviter_username',
  'invitee_id',
  'invitee_email',
  'invitee_username',
  'base_amount',
  'rate_percent',
  'order_amount',
  'pay_amount',
  'rebate_amount',
  'reversed_amount',
  'status',
  'reverse_reason',
  'reversed_at',
  'payment_type',
  'order_status',
  'created_at',
] as const

export function buildAffiliateRebatesCsv(records: AffiliateRebateRecord[]): string {
  const rows = records.map((record) => [
    record.rebate_id ?? '',
    record.source_type ?? '',
    record.source_id ?? '',
    record.source_key ?? '',
    record.order_id ?? '',
    record.out_trade_no ?? '',
    record.inviter_id,
    record.inviter_email ?? '',
    record.inviter_username ?? '',
    record.invitee_id ?? '',
    record.invitee_email ?? '',
    record.invitee_username ?? '',
    record.base_amount ?? '',
    record.rate_percent ?? '',
    record.order_amount ?? '',
    record.pay_amount ?? '',
    record.rebate_amount ?? '',
    record.reversed_amount ?? '',
    record.status ?? '',
    record.reverse_reason ?? '',
    record.reversed_at ?? '',
    record.payment_type ?? '',
    record.order_status ?? '',
    record.created_at ?? '',
  ])
  return buildCsvContent(REBATE_CSV_HEADERS, rows)
}
