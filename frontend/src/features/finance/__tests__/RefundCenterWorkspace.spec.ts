import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import RefundCenterWorkspace from '../components/RefundCenterWorkspace.vue'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'
import type { RefundQueueItem } from '@/types/finance'

const originalAdapter = apiClient.defaults.adapter
let requests: InternalAxiosRequestConfig[] = []

function envelope<T>(data: T): AxiosResponse {
  return {
    data: { code: 0, message: 'success', data },
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(),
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
    online_blocked_reason: 'REFUND_DISABLED',
    cash_blocked_reason: '',
    created_at: '2026-12-16T00:00:00Z',
    processed_at: null,
    ...overrides,
  }
}

const CashDialogStub = defineComponent({
  name: 'CashRefundDialog',
  props: {
    show: Boolean,
    source: { type: Object, default: null },
  },
  emits: ['close', 'success', 'refresh'],
  template: `
    <div
      v-if="show"
      data-test="cash-dialog-stub"
      :data-source-id="source?.source_id"
    />
  `,
})

async function mountWorkspace() {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  const wrapper = mount(RefundCenterWorkspace, {
    global: {
      plugins: [pinia, i18n],
      stubs: {
        CashRefundDialog: CashDialogStub,
      },
    },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  requests = []
  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.url === '/admin/finance/refunds/queue') {
      const page = Number(config.params?.page ?? 1)
      const response = envelope({
        items: page === 2
          ? [queueItem({ source_type: 'manual_credit', source_id: 202, cash_eligible: false, cash_blocked_reason: 'REFUND_ALREADY_COMPLETED', refund_state: 'refunded' })]
          : [
              queueItem(),
              queueItem({
                source_type: 'manual_credit',
                source_id: 102,
                cash_eligible: false,
                cash_blocked_reason: 'REFUND_ALREADY_COMPLETED',
                refund_state: 'refunded',
              }),
            ],
        total: 3,
        page,
        page_size: 20,
        pages: 2,
      })
      response.config = config
      return response
    }
    throw new Error(`unexpected request ${config.method} ${config.url}`)
  }
})

afterEach(() => {
  apiClient.defaults.adapter = originalAdapter
})

describe('RefundCenterWorkspace', () => {
  it('loads the unrefunded queue, applies filters, paginates, and opens eligible cash refunds', async () => {
    const wrapper = await mountWorkspace()

    expect(requests[0].params).toMatchObject({
      page: 1,
      page_size: 20,
      status: 'unrefunded',
    })
    expect(wrapper.get('[data-test="refund-queue-total"]').text()).toContain('3')
    expect(wrapper.text()).toContain('user@example.com')
    expect(wrapper.text()).toContain('TRADE-101')
    expect(wrapper.text()).toContain('12.00')

    const buttons = wrapper.findAll('[data-test="refund-cash-open"]')
    expect(buttons[0].attributes('disabled')).toBeUndefined()
    expect(buttons[1].attributes('disabled')).toBeDefined()

    await buttons[0].trigger('click')
    const dialog = wrapper.get('[data-test="cash-dialog-stub"]')
    expect(dialog.attributes('data-source-id')).toBe('101')

    const state = (wrapper.vm as any).$.setupState
    state.filters.status = 'refunded'
    state.filters.source_type = 'manual_credit'
    state.filters.keyword = 'alice'
    state.reloadFromFirstPage()
    await flushPromises()

    const filtered = requests.at(-1)!
    expect(filtered.params).toMatchObject({
      page: 1,
      status: 'refunded',
      source_type: 'manual_credit',
      keyword: 'alice',
    })

    state.handlePageChange(2)
    await flushPromises()
    expect(requests.at(-1)!.params?.page).toBe(2)
  })
})
