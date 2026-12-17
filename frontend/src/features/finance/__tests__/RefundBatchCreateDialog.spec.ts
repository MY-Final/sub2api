import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import RefundBatchCreateDialog from '../components/RefundBatchCreateDialog.vue'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'
import type { RefundBatch, RefundQueueItem } from '@/types/finance'

const originalAdapter = apiClient.defaults.adapter
let requests: InternalAxiosRequestConfig[] = []
let postError: Record<string, unknown> | null = null

function envelope<T>(data: T, headers: Record<string, string> = {}): AxiosResponse {
  return {
    data: { code: 0, message: 'success', data },
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(headers),
    config: {} as InternalAxiosRequestConfig,
  }
}

function queueItem(overrides: Partial<RefundQueueItem> = {}): RefundQueueItem {
  return {
    source_type: 'payment_order',
    source_id: 101,
    user_id: 7,
    user_email: 'user@example.com',
    user_username: 'alice',
    source_kind: 'balance',
    reference: 'TRADE-101',
    description: 'alipay',
    source_status: 'COMPLETED',
    refund_state: 'refundable',
    amount: '12.00000000',
    paid_amount: '10.00000000',
    bonus_amount: '2.00000000',
    subscription_days: 0,
    online_eligible: false,
    cash_eligible: true,
    online_blocked_reason: '',
    cash_blocked_reason: '',
    created_at: '2026-12-16T00:00:00Z',
    processed_at: null,
    ...overrides,
  }
}

function createdBatch(): RefundBatch {
  return {
    id: 21,
    operator_id: 1,
    reason: 'Offline bank transfer',
    mode: 'cash',
    status: 'pending',
    idempotency_key: 'batch-key',
    total_count: 2,
    processed_count: 0,
    succeeded_count: 0,
    failed_count: 0,
    error_message: '',
    created_at: '2026-12-17T00:00:00Z',
    updated_at: '2026-12-17T00:00:00Z',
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

const selectedItems = [
  queueItem(),
  queueItem({
    source_id: 303,
    source_kind: 'subscription',
    amount: '30.00000000',
    paid_amount: '0',
    bonus_amount: '0',
    subscription_days: 30,
  }),
]

async function mountDialog(items = selectedItems) {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  const wrapper = mount(RefundBatchCreateDialog, {
    props: { show: true, items },
    global: {
      plugins: [pinia, i18n],
      stubs: {
        BaseDialog: BaseDialogStub,
        TotpStepUpDialog: TotpStub,
      },
    },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  requests = []
  postError = null
  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.method === 'post' && config.url === '/admin/finance/refunds/batches') {
      if (postError) {
        const error = new Error('batch failed') as Error & Record<string, unknown>
        error.isAxiosError = true
        error.config = config
        error.response = {
          status: 409,
          statusText: 'CONFLICT',
          headers: new AxiosHeaders(),
          data: postError,
          config,
        }
        throw error
      }
      const response = envelope(createdBatch())
      response.config = config
      return response
    }
    throw new Error(`unexpected request ${config.method} ${config.url}`)
  }
})

afterEach(() => {
  apiClient.defaults.adapter = originalAdapter
})

describe('RefundBatchCreateDialog', () => {
  it('summarizes amounts, validates the reason and confirmation, and submits the batch payload', async () => {
    const wrapper = await mountDialog()

    expect(wrapper.get('[data-test="batch-create-count"]').text()).toBe('2')
    expect(wrapper.get('[data-test="batch-create-total"]').text()).toBe('42.00')
    expect(wrapper.get('[data-test="batch-create-paid"]').text()).toContain('10.00')
    expect(wrapper.get('[data-test="batch-create-bonus"]').text()).toContain('2.00')
    expect(wrapper.get('[data-test="batch-create-subscription-days"]').text()).toContain('30 days')

    const nextButton = wrapper.get('[data-test="refund-batch-next"]')
    expect(nextButton.attributes('disabled')).toBeDefined()

    await wrapper.get('[data-test="refund-batch-reason"]').setValue('a'.repeat(501))
    await wrapper.get('[data-test="refund-batch-external-confirm"]').setValue(true)
    expect(wrapper.get('[data-test="refund-batch-reason-error"]').text())
      .toContain('at most 500 characters')
    expect(nextButton.attributes('disabled')).toBeDefined()

    await wrapper.get('[data-test="refund-batch-reason"]').setValue('  Offline bank transfer  ')
    expect(nextButton.attributes('disabled')).toBeUndefined()

    await nextButton.trigger('click')
    expect(wrapper.get('[data-test="refund-batch-confirm-reason"]').text())
      .toBe('Offline bank transfer')

    await wrapper.get('[data-test="refund-batch-submit"]').trigger('click')
    await flushPromises()

    const post = requests.find((request) => request.method === 'post')!
    expect(post.headers?.['Idempotency-Key']).toBeTruthy()
    expect(JSON.parse(String(post.data))).toEqual({
      reason: 'Offline bank transfer',
      external_refund_completed: true,
      items: [
        { source_type: 'payment_order', source_id: 101 },
        { source_type: 'payment_order', source_id: 303 },
      ],
    })
    expect(wrapper.emitted('success')).toEqual([[{
      data: createdBatch(),
      replayed: false,
    }]])
  })

  it('shows batch errors and requests a refresh when a source is no longer available', async () => {
    postError = {
      code: 404,
      reason: 'REFUND_SOURCE_NOT_FOUND',
      message: 'refund source not found',
    }
    const wrapper = await mountDialog()

    await wrapper.get('[data-test="refund-batch-reason"]').setValue('Offline bank transfer')
    await wrapper.get('[data-test="refund-batch-external-confirm"]').setValue(true)
    await wrapper.get('[data-test="refund-batch-next"]').trigger('click')
    await wrapper.get('[data-test="refund-batch-submit"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-test="refund-batch-error"]').text())
      .toContain('Refund source not found')
    expect(wrapper.emitted('refresh')).toHaveLength(1)
    expect(wrapper.emitted('success')).toBeUndefined()
  })
})
