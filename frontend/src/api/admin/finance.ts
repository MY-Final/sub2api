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

export const financeAPI = {
  listManualCredits,
  getManualCredit,
  createManualCredit,
  reverseManualCredit,
  exportManualCredits,
  getLedgerSummary,
  listLedgerDailyUsage,
  listLedgerTransactions,
}

export default financeAPI
