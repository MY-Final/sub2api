import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import RefundBatches from '../components/RefundBatches.vue'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'
import type {
  RefundBatch,
  RefundBatchItem,
  RefundBatchStatus,
} from '@/types/finance'

const originalAdapter = apiClient.defaults.adapter
let requests: InternalAxiosRequestConfig[] = []
let listBatches: RefundBatch[] = []
let details: Record<number, RefundBatch> = {}
let retryError: Record<string, unknown> | null = null
let wrappers: Array<{ unmount: () => void }> = []

function envelope<T>(data: T, headers: Record<string, string> = {}): AxiosResponse {
  return {
    data: { code: 0, message: 'success', data },
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(headers),
    config: {} as InternalAxiosRequestConfig,
  }
}

function refundBatch(
  id: number,
  status: RefundBatchStatus,
  overrides: Partial<RefundBatch> = {},
): RefundBatch {
  const succeeded = status === 'succeeded' ? 1 : status === 'failed' ? 1 : 0
  const failed = status === 'failed' ? 1 : 0
  const processed = status === 'pending' ? 0 : 1
  return {
    id,
    operator_id: 1,
    reason: status === 'failed' ? 'Failed batch reason' : `Batch reason ${id}`,
    mode: 'cash',
    status,
    idempotency_key: `batch-key-${id}`,
    total_count: 2,
    processed_count: processed,
    succeeded_count: succeeded,
    failed_count: failed,
    error_message: '',
    started_at: status === 'pending' ? null : '2026-12-17T00:00:00Z',
    finished_at: status === 'pending' || status === 'running' ? null : '2026-12-17T00:01:00Z',
    created_at: '2026-12-17T00:00:00Z',
    updated_at: '2026-12-17T00:01:00Z',
    ...overrides,
  }
}

function batchItem(overrides: Partial<RefundBatchItem> = {}): RefundBatchItem {
  return {
    id: 1,
    batch_id: 12,
    sequence_no: 1,
    source_type: 'payment_order',
    source_id: 101,
    user_id: 7,
    user_email: 'user@example.com',
    user_username: 'alice',
    reference: 'TRADE-101',
    description: 'alipay',
    refund_amount: '12.00000000',
    paid_amount: '10.00000000',
    bonus_amount: '2.00000000',
    subscription_days: 0,
    status: 'succeeded',
    error_code: '',
    error_message: '',
    refund_record_id: 501,
    processed_at: '2026-12-17T00:00:30Z',
    created_at: '2026-12-17T00:00:00Z',
    updated_at: '2026-12-17T00:00:30Z',
    ...overrides,
  }
}

const BaseDialogStub = defineComponent({
  name: 'BaseDialog',
  props: { show: Boolean, title: String },
  emits: ['close'],
  template: `
    <div v-if="show" data-test="base-dialog">
      <h2 data-test="dialog-title">{{ title }}</h2>
      <slot />
      <slot name="footer" />
    </div>
  `,
})

const TotpStub = defineComponent({
  name: 'TotpStepUpDialog',
  template: '<div data-test="totp-stub" />',
})

async function mountBatches() {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  const wrapper = mount(RefundBatches, {
    global: {
      plugins: [pinia, i18n],
      stubs: {
        BaseDialog: BaseDialogStub,
        TotpStepUpDialog: TotpStub,
      },
    },
  })
  wrappers.push(wrapper)
  await flushPromises()
  return { wrapper, pinia }
}

beforeEach(() => {
  requests = []
  wrappers = []
  retryError = null
  listBatches = [
    refundBatch(11, 'running', { reason: 'Running batch reason' }),
    refundBatch(12, 'failed', { reason: 'Failed batch reason' }),
    refundBatch(13, 'succeeded', { reason: 'Succeeded batch reason' }),
  ]
  details = {
    11: { ...listBatches[0], items: [batchItem({ batch_id: 11 })] },
    12: {
      ...listBatches[1],
      items: [
        batchItem(),
        batchItem({
          id: 2,
          sequence_no: 2,
          source_id: 202,
          source_type: 'manual_credit',
          status: 'failed',
          error_code: 'REFUND_INSUFFICIENT_BALANCE',
          error_message: 'current wallet balance is insufficient',
          refund_record_id: null,
        }),
      ],
    },
    13: { ...listBatches[2], items: [batchItem({ batch_id: 13, refund_record_id: 502 })] },
  }

  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.method === 'get' && config.url === '/admin/finance/refunds/batches') {
      const status = String(config.params?.status ?? '')
      const page = Number(config.params?.page ?? 1)
      const pageSize = Number(config.params?.page_size ?? 10)
      const filtered = status
        ? listBatches.filter((batch) => batch.status === status)
        : listBatches
      const items = status
        ? filtered
        : pageSize >= 20
          ? listBatches
          : page === 2
            ? listBatches.slice(2)
            : listBatches.slice(0, 2)
      const response = envelope({
        items,
        total: status ? filtered.length : 12,
        page,
        page_size: pageSize,
        pages: status ? 1 : 2,
      })
      response.config = config
      return response
    }
    const detailMatch = config.url?.match(/^\/admin\/finance\/refunds\/batches\/(\d+)$/)
    if (config.method === 'get' && detailMatch) {
      const response = envelope(details[Number(detailMatch[1])])
      response.config = config
      return response
    }
    const retryMatch = config.url?.match(/^\/admin\/finance\/refunds\/batches\/(\d+)\/retry$/)
    if (config.method === 'post' && retryMatch) {
      if (retryError) {
        const error = new Error('retry failed') as Error & Record<string, unknown>
        error.isAxiosError = true
        error.config = config
        error.response = {
          status: 409,
          statusText: 'CONFLICT',
          headers: new AxiosHeaders(),
          data: retryError,
          config,
        }
        throw error
      }
      const response = envelope(refundBatch(21, 'pending', { reason: 'Failed batch reason' }))
      response.config = config
      return response
    }
    throw new Error(`unexpected request ${config.method} ${config.url}`)
  }
})

afterEach(() => {
  for (const wrapper of wrappers) wrapper.unmount()
  apiClient.defaults.adapter = originalAdapter
  vi.restoreAllMocks()
})

describe('RefundBatches', () => {
  it('loads batches, filters by status, paginates, and changes page size', async () => {
    const intervalSpy = vi.spyOn(globalThis, 'setInterval')
    const { wrapper } = await mountBatches()

    expect(requests[0].params).toMatchObject({ page: 1, page_size: 10 })
    expect(wrapper.get('[data-test="refund-batches-total"]').text()).toContain('12')
    expect(wrapper.get('[data-test="refund-batch-card-11"]').text()).toContain('Running batch reason')
    expect(wrapper.get('[data-test="refund-batch-card-11"] [data-test="refund-batch-status"]').text())
      .toBe('Processing')
    expect(wrapper.get('[data-test="refund-batch-card-12"] [data-test="refund-batch-status"]').text())
      .toBe('Partially Failed')
    expect(intervalSpy.mock.calls.some(([, delay]) => delay === 2500)).toBe(true)

    const state = (wrapper.vm as any).$.setupState
    state.filters.status = 'failed'
    state.reloadFromFirstPage()
    await flushPromises()
    expect(requests.at(-1)?.params).toMatchObject({
      page: 1,
      page_size: 10,
      status: 'failed',
    })
    expect(wrapper.text()).toContain('Failed batch reason')
    expect(wrapper.text()).not.toContain('Running batch reason')

    state.filters.status = ''
    state.reloadFromFirstPage()
    await flushPromises()
    state.handlePageChange(2)
    await flushPromises()
    expect(requests.at(-1)?.params).toMatchObject({ page: 2, page_size: 10 })
    expect(wrapper.text()).toContain('Succeeded batch reason')

    state.handlePageSizeChange(20)
    await flushPromises()
    expect(requests.at(-1)?.params).toMatchObject({ page: 1, page_size: 20 })
  })

  it('polls active batches and updates the displayed status', async () => {
    const { wrapper } = await mountBatches()
    const state = (wrapper.vm as any).$.setupState
    const before = requests.length

    listBatches[0] = refundBatch(11, 'succeeded', {
      reason: 'Running batch reason',
      processed_count: 2,
      succeeded_count: 2,
      failed_count: 0,
    })
    await state.poll()
    await flushPromises()

    expect(requests.length).toBe(before + 1)
    expect(wrapper.get('[data-test="refund-batch-card-11"] [data-test="refund-batch-status"]').text())
      .toBe('Succeeded')
  })

  it('shows batch item results and retries unfinished items with an idempotency key', async () => {
    const { wrapper, pinia } = await mountBatches()

    await wrapper.get('[data-test="refund-batch-card-12"] [data-test="refund-batch-view"]').trigger('click')
    await flushPromises()

    expect(requests.at(-1)?.url).toBe('/admin/finance/refunds/batches/12')
    const dialog = wrapper.get('[data-test="base-dialog"]')
    expect(dialog.text()).toContain('Refund Batch Results #12')
    expect(dialog.text()).toContain('Failed batch reason')
    expect(dialog.text()).toContain('#501')
    expect(dialog.text()).toContain('The current balance is insufficient for this offline refund')

    await wrapper.get('[data-test="refund-batch-retry"]').trigger('click')
    await flushPromises()

    const retry = requests.find((request) => request.method === 'post')!
    expect(retry.url).toBe('/admin/finance/refunds/batches/12/retry')
    expect(retry.headers?.['Idempotency-Key']).toBeTruthy()
    expect(wrapper.find('[data-test="base-dialog"]').exists()).toBe(false)
    expect(wrapper.emitted('refresh')).toHaveLength(1)

    const appStore = useAppStore(pinia)
    expect(appStore.toasts.some((toast) => toast.message === 'Retry batch created')).toBe(true)
  })
})
