import { apiClient } from '../client'
import {
  buildCsvFilename,
  parseContentDispositionFilename,
} from '@/utils/csv'
import type {
  CreateManualCreditRequest,
  FinanceMutationResult,
  LedgerDailyUsagePage,
  LedgerListParams,
  LedgerSummary,
  LedgerTransactionPage,
  ManualCredit,
  ManualCreditDetail,
  ManualCreditExportResult,
  ManualCreditListParams,
  ManualCreditListResponse,
  CreateRefundBatchRequest,
  CashRefundRequest,
  RefundBatch,
  RefundBatchListParams,
  RefundBatchListResponse,
  RefundQueueList,
  RefundQueueParams,
  RefundRecord,
  RefundSourceDetail,
  RefundSourceType,
  ReverseManualCreditRequest,
} from '@/types/finance'
import { cleanLedgerListParams } from '@/utils/ledger'

function cleanListParams(
  params: ManualCreditListParams,
  includePagination: boolean,
): Record<string, string | number> {
  const cleaned: Record<string, string | number> = {}
  if (includePagination) {
    if (params.page !== undefined) cleaned.page = params.page
    if (params.page_size !== undefined) cleaned.page_size = params.page_size
  }
  if (params.user_id !== undefined) cleaned.user_id = params.user_id
  if (params.operator_id !== undefined) cleaned.operator_id = params.operator_id
  if (params.start_at) cleaned.start_at = params.start_at
  if (params.end_at) cleaned.end_at = params.end_at
  if (params.timezone) cleaned.timezone = params.timezone
  if (params.keyword?.trim()) cleaned.keyword = params.keyword.trim()
  if (params.status) cleaned.status = params.status
  return cleaned
}

function readHeader(headers: unknown, name: string): string {
  if (!headers || typeof headers !== 'object') return ''
  const withGet = headers as { get?: (headerName: string) => unknown }
  if (typeof withGet.get === 'function') {
    const value = withGet.get(name)
    if (typeof value === 'string') return value
  }
  const container = headers as Record<string, unknown>
  const direct = container[name] ?? container[name.toLowerCase()]
  if (typeof direct === 'string') return direct
  const wanted = name.toLowerCase()
  for (const [key, value] of Object.entries(container)) {
    if (key.toLowerCase() === wanted && typeof value === 'string') return value
  }
  return ''
}

function cleanRefundQueueParams(
  params: RefundQueueParams,
): Record<string, string | number> {
  const cleaned: Record<string, string | number> = {}
  if (params.page !== undefined) cleaned.page = params.page
  if (params.page_size !== undefined) cleaned.page_size = params.page_size
  if (params.user_id !== undefined) cleaned.user_id = params.user_id
  if (params.source_type) cleaned.source_type = params.source_type
  if (params.status) cleaned.status = params.status
  if (params.keyword?.trim()) cleaned.keyword = params.keyword.trim()
  if (params.start_at) cleaned.start_at = params.start_at
  if (params.end_at) cleaned.end_at = params.end_at
  if (params.timezone) cleaned.timezone = params.timezone
  return cleaned
}

function cleanRefundBatchParams(
  params: RefundBatchListParams,
): Record<string, string | number> {
  const cleaned: Record<string, string | number> = {}
  if (params.page !== undefined) cleaned.page = params.page
  if (params.page_size !== undefined) cleaned.page_size = params.page_size
  if (params.status) cleaned.status = params.status
  return cleaned
}

function mutationResult<T>(
  response: { data: T; headers: unknown },
): FinanceMutationResult<T> {
  return {
    data: response.data,
    replayed: readHeader(response.headers, 'x-idempotency-replayed').toLowerCase() === 'true',
  }
}

export async function listManualCredits(
  params: ManualCreditListParams = {},
): Promise<ManualCreditListResponse> {
  const { data } = await apiClient.get<ManualCreditListResponse>(
    '/admin/finance/manual-credits',
    { params: cleanListParams(params, true) },
  )
  return data
}

export async function getManualCredit(id: number): Promise<ManualCreditDetail> {
  const { data } = await apiClient.get<ManualCreditDetail>(
    `/admin/finance/manual-credits/${id}`,
  )
  return data
}

export async function createManualCredit(
  payload: CreateManualCreditRequest,
  idempotencyKey: string,
): Promise<FinanceMutationResult<ManualCredit>> {
  const response = await apiClient.post<ManualCredit>(
    '/admin/finance/manual-credits',
    payload,
    { headers: { 'Idempotency-Key': idempotencyKey } },
  )
  return {
    data: response.data,
    replayed: readHeader(response.headers, 'x-idempotency-replayed').toLowerCase() === 'true',
  }
}

export async function reverseManualCredit(
  id: number,
  payload: ReverseManualCreditRequest,
  idempotencyKey: string,
): Promise<FinanceMutationResult<ManualCreditDetail>> {
  const response = await apiClient.post<ManualCreditDetail>(
    `/admin/finance/manual-credits/${id}/reverse`,
    payload,
    { headers: { 'Idempotency-Key': idempotencyKey } },
  )
  return {
    data: response.data,
    replayed: readHeader(response.headers, 'x-idempotency-replayed').toLowerCase() === 'true',
  }
}

export async function exportManualCredits(
  params: ManualCreditListParams = {},
): Promise<ManualCreditExportResult> {
  const response = await apiClient.get<Blob>(
    '/admin/finance/manual-credits/export',
    {
      params: cleanListParams(params, false),
      responseType: 'blob',
    },
  )
  const headerFilename = parseContentDispositionFilename(
    readHeader(response.headers, 'content-disposition'),
  )
  return {
    blob: response.data,
    filename: headerFilename || buildCsvFilename('manual-credits'),
  }
}

export async function getLedgerSummary(
  params: LedgerListParams = {},
): Promise<LedgerSummary> {
  const { data } = await apiClient.get<LedgerSummary>(
    '/admin/finance/ledger/summary',
    { params: cleanLedgerListParams(params, false) },
  )
  return data
}

export async function listLedgerDailyUsage(
  params: LedgerListParams = {},
): Promise<LedgerDailyUsagePage> {
  const { data } = await apiClient.get<LedgerDailyUsagePage>(
    '/admin/finance/ledger/daily',
    { params: cleanLedgerListParams(params, true) },
  )
  return data
}

export async function listLedgerTransactions(
  params: LedgerListParams = {},
): Promise<LedgerTransactionPage> {
  const { data } = await apiClient.get<LedgerTransactionPage>(
    '/admin/finance/ledger/transactions',
    { params: cleanLedgerListParams(params, true) },
  )
  return data
}

export async function listRefundQueue(
  params: RefundQueueParams = {},
): Promise<RefundQueueList> {
  const { data } = await apiClient.get<RefundQueueList>(
    '/admin/finance/refunds/queue',
    { params: cleanRefundQueueParams(params) },
  )
  return data
}

export async function getRefundSource(
  sourceType: RefundSourceType,
  sourceId: number,
): Promise<RefundSourceDetail> {
  const { data } = await apiClient.get<RefundSourceDetail>(
    `/admin/finance/refunds/sources/${sourceType}/${sourceId}`,
  )
  return data
}

export async function cashRefundPaymentOrder(
  orderId: number,
  payload: CashRefundRequest,
  idempotencyKey: string,
): Promise<FinanceMutationResult<RefundRecord>> {
  const response = await apiClient.post<RefundRecord>(
    `/admin/finance/refunds/cash/payment-orders/${orderId}`,
    payload,
    { headers: { 'Idempotency-Key': idempotencyKey } },
  )
  return mutationResult(response)
}

export async function cashRefundManualCredit(
  creditId: number,
  payload: CashRefundRequest,
  idempotencyKey: string,
): Promise<FinanceMutationResult<RefundRecord>> {
  const response = await apiClient.post<RefundRecord>(
    `/admin/finance/refunds/cash/manual-credits/${creditId}`,
    payload,
    { headers: { 'Idempotency-Key': idempotencyKey } },
  )
  return mutationResult(response)
}

export async function createRefundBatch(
  payload: CreateRefundBatchRequest,
  idempotencyKey: string,
): Promise<FinanceMutationResult<RefundBatch>> {
  const response = await apiClient.post<RefundBatch>(
    '/admin/finance/refunds/batches',
    payload,
    { headers: { 'Idempotency-Key': idempotencyKey } },
  )
  return mutationResult(response)
}

export async function listRefundBatches(
  params: RefundBatchListParams = {},
): Promise<RefundBatchListResponse> {
  const { data } = await apiClient.get<RefundBatchListResponse>(
    '/admin/finance/refunds/batches',
    { params: cleanRefundBatchParams(params) },
  )
  return data
}

export async function getRefundBatch(id: number): Promise<RefundBatch> {
  const { data } = await apiClient.get<RefundBatch>(
    `/admin/finance/refunds/batches/${id}`,
  )
  return data
}

export async function retryRefundBatch(
  id: number,
  idempotencyKey: string,
): Promise<FinanceMutationResult<RefundBatch>> {
  const response = await apiClient.post<RefundBatch>(
    `/admin/finance/refunds/batches/${id}/retry`,
    {},
    { headers: { 'Idempotency-Key': idempotencyKey } },
  )
  return mutationResult(response)
}

export const financeAPI = {
  listManualCredits,
  getManualCredit,
  createManualCredit,
  reverseManualCredit,
  exportManualCredits,
  getLedgerSummary,
  listLedgerDailyUsage,
  listLedgerTransactions,
  listRefundQueue,
  getRefundSource,
  cashRefundPaymentOrder,
  cashRefundManualCredit,
  createRefundBatch,
  listRefundBatches,
  getRefundBatch,
  retryRefundBatch,
}

export default financeAPI
