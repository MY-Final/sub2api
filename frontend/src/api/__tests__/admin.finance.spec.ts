import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import {
  createManualCredit,
  exportManualCredits,
  getManualCredit,
  listManualCredits,
  reverseManualCredit,
} from '@/api/admin/finance'
import type { ManualCredit, ManualCreditDetail, ManualCreditListResponse } from '@/types/finance'

type AdapterResponder = (
  config: InternalAxiosRequestConfig,
) => AxiosResponse | Promise<AxiosResponse>

const originalAdapter = apiClient.defaults.adapter
let lastConfig: InternalAxiosRequestConfig | null = null
let responder: AdapterResponder = () => {
  throw new Error('adapter responder not configured')
}

function envelope<T>(data: T, headers: Record<string, string> = {}): AxiosResponse {
  return {
    data: { code: 0, message: 'success', data },
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(headers),
    config: {} as InternalAxiosRequestConfig,
  }
}

function rawResponse(data: unknown, headers: Record<string, string> = {}): AxiosResponse {
  return {
    data,
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(headers),
    config: {} as InternalAxiosRequestConfig,
  }
}

function makeCredit(): ManualCredit {
  return {
    id: 9,
    user_id: 7,
    user_email: 'user@example.com',
    user_username: 'user',
    paid_amount: '10.00000000',
    bonus_amount: '2.00000000',
    total_amount: '12.00000000',
    reason: 'Offline transfer',
    reference: 'BANK-9',
    remark: '',
    idempotency_key: 'key-9',
    operator_id: 1,
    operator_username: 'admin',
    status: 'completed',
    created_at: '2026-12-16T00:00:00Z',
    reversed_at: null,
    reversal_reason: '',
    reversal_operator_id: null,
    reversal_operator_username: '',
  }
}

function requestData(config: InternalAxiosRequestConfig): unknown {
  if (typeof config.data === 'string') return JSON.parse(config.data)
  return config.data
}

beforeEach(() => {
  lastConfig = null
  apiClient.defaults.adapter = async (config) => {
    lastConfig = config
    const response = await responder(config)
    response.config = config
    return response
  }
})

afterEach(() => {
  apiClient.defaults.adapter = originalAdapter
})

describe('admin finance api', () => {
  it('lists manual credits with cleaned query parameters', async () => {
    const payload: ManualCreditListResponse = {
      items: [makeCredit()],
      total: 1,
      page: 2,
      page_size: 50,
      pages: 1,
      summary: {
        count: 1,
        paid_amount: '10.00000000',
        bonus_amount: '2.00000000',
        total_amount: '12.00000000',
      },
    }
    responder = () => envelope(payload)

    const result = await listManualCredits({
      page: 2,
      page_size: 50,
      user_id: 7,
      operator_id: undefined,
      keyword: '  alice  ',
      status: 'completed',
      start_at: '2026-12-01',
      end_at: '2026-12-02',
      timezone: 'Asia/Shanghai',
    })

    expect(result).toEqual(payload)
    expect(lastConfig?.method).toBe('get')
    expect(lastConfig?.url).toBe('/admin/finance/manual-credits')
    expect(lastConfig?.params).toEqual({
      page: 2,
      page_size: 50,
      user_id: 7,
      keyword: 'alice',
      status: 'completed',
      start_at: '2026-12-01',
      end_at: '2026-12-02',
      timezone: expect.any(String),
    })
    expect(lastConfig?.params).not.toHaveProperty('operator_id')
  })

  it('omits blank list filters', async () => {
    responder = () =>
      envelope({
        items: [],
        total: 0,
        page: 1,
        page_size: 20,
        pages: 1,
        summary: {
          count: 0,
          paid_amount: '0.00000000',
          bonus_amount: '0.00000000',
          total_amount: '0.00000000',
        },
      })

    await listManualCredits({ page: 1, page_size: 20, keyword: '   ', status: '' })

    expect(lastConfig?.params).toEqual({
      page: 1,
      page_size: 20,
      timezone: expect.any(String),
    })
  })

  it('loads a manual credit detail by id', async () => {
    const record = makeCredit()
    const detail: ManualCreditDetail = {
      record,
      before: { balance: '0.00', paid_balance: '0.00', bonus_balance: '0.00' },
      after: { balance: '12.00', paid_balance: '10.00', bonus_balance: '2.00' },
      operations: [],
    }
    responder = () => envelope(detail)

    const result = await getManualCredit(9)

    expect(result).toEqual(detail)
    expect(lastConfig?.method).toBe('get')
    expect(lastConfig?.url).toBe('/admin/finance/manual-credits/9')
  })

  it('creates a manual credit with an idempotency key and reads replay status', async () => {
    const record = makeCredit()
    responder = () => envelope(record, { 'X-Idempotency-Replayed': 'true' })
    const payload = {
      user_id: 7,
      paid_amount: '10',
      bonus_amount: '2',
      reason: 'Offline transfer',
      reference: 'BANK-9',
      remark: '',
    }

    const result = await createManualCredit(payload, 'create-key-1')

    expect(result).toEqual({ data: record, replayed: true })
    expect(lastConfig?.method).toBe('post')
    expect(lastConfig?.url).toBe('/admin/finance/manual-credits')
    expect(requestData(lastConfig!)).toEqual(payload)
    expect(lastConfig?.headers.get('Idempotency-Key')).toBe('create-key-1')
  })

  it('reverses a manual credit with an idempotency key', async () => {
    const detail: ManualCreditDetail = {
      record: { ...makeCredit(), status: 'reversed' },
      before: { balance: '0.00', paid_balance: '0.00', bonus_balance: '0.00' },
      after: { balance: '12.00', paid_balance: '10.00', bonus_balance: '2.00' },
      operations: [],
    }
    responder = () => envelope(detail)

    const result = await reverseManualCredit(9, { reason: 'Duplicate entry' }, 'reverse-key-1')

    expect(result).toEqual({ data: detail, replayed: false })
    expect(lastConfig?.method).toBe('post')
    expect(lastConfig?.url).toBe('/admin/finance/manual-credits/9/reverse')
    expect(requestData(lastConfig!)).toEqual({ reason: 'Duplicate entry' })
    expect(lastConfig?.headers.get('Idempotency-Key')).toBe('reverse-key-1')
  })

  it('exports manual credits as a blob using the server filename', async () => {
    const blob = new Blob(['\uFEFFrecord_id\r\n'], { type: 'text/csv;charset=utf-8' })
    responder = () =>
      rawResponse(blob, {
        'Content-Type': 'text/csv; charset=utf-8',
        'Content-Disposition': 'attachment; filename=manual-credits-20261217-010203.csv',
      })

    const result = await exportManualCredits({
      page: 9,
      page_size: 20,
      user_id: 7,
      operator_id: 1,
      keyword: '  alice ',
      status: 'reversed',
      start_at: '2026-12-01',
    })

    expect(result.blob).toBe(blob)
    expect(result.filename).toBe('manual-credits-20261217-010203.csv')
    expect(lastConfig?.method).toBe('get')
    expect(lastConfig?.url).toBe('/admin/finance/manual-credits/export')
    expect(lastConfig?.responseType).toBe('blob')
    expect(lastConfig?.params).toEqual({
      user_id: 7,
      operator_id: 1,
      keyword: 'alice',
      status: 'reversed',
      start_at: '2026-12-01',
      timezone: expect.any(String),
    })
    expect(lastConfig?.params).not.toHaveProperty('page')
    expect(lastConfig?.params).not.toHaveProperty('page_size')
  })

  it('falls back to a timestamped manual credit filename when no header is exposed', async () => {
    const blob = new Blob(['data'], { type: 'text/csv' })
    responder = () => rawResponse(blob)

    const result = await exportManualCredits({})

    expect(result.blob).toBe(blob)
    expect(result.filename).toMatch(/^manual-credits-\d{8}-\d{6}\.csv$/)
  })
})
