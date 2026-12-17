import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, nextTick } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import RefundCenterWorkspace from '../components/RefundCenterWorkspace.vue'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'
import type { RefundBatch, RefundQueueItem } from '@/types/finance'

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

function refundBatch(overrides: Partial<RefundBatch> = {}): RefundBatch {
  return {
    id: 9,
    operator_id: 1,
    reason: 'Offline bank transfer',
    mode: 'cash',
    status: 'pending',
    idempotency_key: 'batch-key',
    total_count: 1,
    processed_count: 0,
    succeeded_count: 0,
    failed_count: 0,
    error_message: '',
    started_at: null,
    finished_at: null,
    created_at: '2026-12-17T00:00:00Z',
    updated_at: '2026-12-17T00:00:00Z',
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

const RefundBatchesStub = defineComponent({
  name: 'RefundBatches',
  emits: ['refresh'],
  template: '<div data-test="refund-batches-stub" />',
})

const RefundBatchCreateDialogStub = defineComponent({
  name: 'RefundBatchCreateDialog',
  props: {
    show: Boolean,
    items: { type: Array, default: () => [] },
  },
  emits: ['close', 'success', 'refresh'],
  template: `
    <div
      v-if="show"
      data-test="refund-batch-dialog-stub"
      :data-count="items.length"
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
        RefundBatches: RefundBatchesStub,
        RefundBatchCreateDialog: RefundBatchCreateDialogStub,
      },
    },
  })
  await flushPromises()
  return { wrapper, pinia }
}

beforeEach(() => {
  requests = []
  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.url === '/admin/finance/refunds/queue') {
      const page = Number(config.params?.page ?? 1)
      const response = envelope({
        items: page === 2
          ? [
              queueItem({ source_id: 103, amount: '20.00000000', paid_amount: '20.00000000', bonus_amount: '0' }),
              queueItem({ source_id: 104, amount: '30.00000000', paid_amount: '30.00000000', bonus_amount: '0' }),
            ]
          : [
              queueItem(),
              queueItem({
                source_type: 'manual_credit',
                source_id: 102,
                amount: '15.00000000',
                cash_eligible: false,
                cash_blocked_reason: 'REFUND_ALREADY_COMPLETED',
                refund_state: 'refunded',
              }),
            ],
        total: 4,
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
  it('loads the queue, restricts selection to cash-eligible rows, and keeps selection across pages', async () => {
    const { wrapper } = await mountWorkspace()

    expect(requests[0].params).toMatchObject({
      page: 1,
      page_size: 20,
      status: 'unrefunded',
    })
    expect(wrapper.get('[data-test="refund-queue-total"]').text()).toContain('4')
    expect(wrapper.text()).toContain('user@example.com')
    expect(wrapper.text()).toContain('TRADE-101')
    expect(wrapper.text()).toContain('12.00')

    const cashButtons = wrapper.findAll('[data-test="refund-cash-open"]')
    expect(cashButtons[0].attributes('disabled')).toBeUndefined()
    expect(cashButtons[1].attributes('disabled')).toBeDefined()

    const pageOneCheckboxes = wrapper.findAll<HTMLInputElement>('[data-test="select-row"]')
    expect(pageOneCheckboxes).toHaveLength(2)
    expect(pageOneCheckboxes[0].element.disabled).toBe(false)
    expect(pageOneCheckboxes[1].element.disabled).toBe(true)

    await pageOneCheckboxes[0].setValue(true)
    expect(wrapper.get('[data-test="refund-selection-count"]').text()).toContain('1 selected')
    expect(wrapper.get('[data-test="refund-selection-total"]').text()).toContain('12.00')

    const state = (wrapper.vm as any).$.setupState
    state.handlePageChange(2)
    await flushPromises()
    expect(requests.at(-1)?.params?.page).toBe(2)

    await wrapper.findAll<HTMLInputElement>('[data-test="select-row"]')[0].setValue(true)
    expect(wrapper.get('[data-test="refund-selection-count"]').text()).toContain('2 selected')
    expect(wrapper.get('[data-test="refund-selection-total"]').text()).toContain('32.00')

    state.handlePageChange(1)
    await flushPromises()
    expect(wrapper.findAll<HTMLInputElement>('[data-test="select-row"]')[0].element.checked).toBe(true)

    await wrapper.get('[data-test="refund-selection-clear"]').trigger('click')
    expect(state.selectedCount).toBe(0)

    await wrapper.findAll<HTMLInputElement>('[data-test="select-row"]')[0].setValue(true)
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
    expect(state.selectedCount).toBe(0)
  })

  it('caps selection at 200 refund sources', async () => {
    const { wrapper } = await mountWorkspace()
    const state = (wrapper.vm as any).$.setupState
    const rows = Array.from({ length: 201 }, (_, index) => queueItem({ source_id: index + 1 }))
    state.items = rows
    await nextTick()

    state.handleSelectionChange(rows.map((row: RefundQueueItem) => `${row.source_type}:${row.source_id}`))
    await nextTick()

    expect(state.selectedCount).toBe(200)
    expect(state.selectionLimitReached).toBe(true)
    expect(state.selectedKeys).toHaveLength(200)
    expect(state.selectedKeys).not.toContain('payment_order:201')
    expect(wrapper.findComponent({ name: 'RefundQueueTable' }).props('selectionLimitReached')).toBe(true)
  })

  it('opens the batch dialog for selected rows and switches to batches after creation', async () => {
    const { wrapper, pinia } = await mountWorkspace()
    await wrapper.findAll<HTMLInputElement>('[data-test="select-row"]')[0].setValue(true)

    await wrapper.get('[data-test="refund-batch-create-open"]').trigger('click')
    const dialog = wrapper.get('[data-test="refund-batch-dialog-stub"]')
    expect(dialog.attributes('data-count')).toBe('1')

    wrapper.findComponent(RefundBatchCreateDialogStub).vm.$emit('success', {
      data: refundBatch(),
      replayed: false,
    })
    await flushPromises()

    expect(wrapper.find('[data-test="refund-batch-dialog-stub"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="refund-batches-stub"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="refund-tab-batches"]').attributes('aria-selected')).toBe('true')
    expect((wrapper.vm as any).$.setupState.selectedCount).toBe(0)

    const appStore = useAppStore(pinia)
    expect(appStore.toasts.some((toast) => toast.message === 'Refund batch created')).toBe(true)
  })

  it('clears stale selection when the batch dialog requests a queue refresh', async () => {
    const { wrapper } = await mountWorkspace()
    await wrapper.findAll<HTMLInputElement>('[data-test="select-row"]')[0].setValue(true)
    await wrapper.get('[data-test="refund-batch-create-open"]').trigger('click')

    const requestCount = requests.length
    wrapper.findComponent(RefundBatchCreateDialogStub).vm.$emit('refresh')
    await flushPromises()

    expect((wrapper.vm as any).$.setupState.selectedCount).toBe(0)
    expect(requests).toHaveLength(requestCount + 1)
    expect(requests.at(-1)?.params?.page).toBe(1)
  })

  it('refreshes the queue and removes refunded rows after cash refund success', async () => {
    const { wrapper } = await mountWorkspace()
    await wrapper.findAll<HTMLInputElement>('[data-test="select-row"]')[0].setValue(true)
    await wrapper.findAll('[data-test="refund-cash-open"]')[0].trigger('click')
    expect(wrapper.get('[data-test="cash-dialog-stub"]').attributes('data-source-id')).toBe('101')

    wrapper.findComponent(CashDialogStub).vm.$emit('success', {
      replayed: false,
      data: {
        id: 55,
        source_type: 'payment_order',
        source_id: 101,
        user_id: 7,
        operator_id: 1,
        refund_amount: '12.00000000',
        paid_amount: '10.00000000',
        bonus_amount: '2.00000000',
        subscription_days: 0,
        currency: 'USD',
        reason: 'Offline bank transfer',
        external_refund_completed: true,
        created_at: '2026-12-17T00:00:00Z',
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-test="cash-dialog-stub"]').exists()).toBe(false)
    expect((wrapper.vm as any).$.setupState.selectedCount).toBe(0)
    expect(requests.at(-1)?.params?.page).toBe(1)
  })

  it('shows the batch workspace and refreshes the queue when batches report changes', async () => {
    const { wrapper } = await mountWorkspace()
    await wrapper.get('[data-test="refund-tab-batches"]').trigger('click')
    expect(wrapper.find('[data-test="refund-batches-stub"]').exists()).toBe(true)

    const requestCount = requests.length
    wrapper.findComponent(RefundBatchesStub).vm.$emit('refresh')
    await flushPromises()
    expect(requests).toHaveLength(requestCount + 1)
  })
})
