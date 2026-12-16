import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import AdminOrdersView from '../AdminOrdersView.vue'
import { createFinanceTestI18n, createFinanceTestPinia } from '@/features/finance/__tests__/testI18n'

const originalAdapter = apiClient.defaults.adapter
const originalCreateObjectURL = URL.createObjectURL
const originalRevokeObjectURL = URL.revokeObjectURL
const originalAnchorClick = HTMLAnchorElement.prototype.click

let requests: InternalAxiosRequestConfig[] = []
let downloadedBlobs: Blob[] = []

interface OrderRow {
  id: number
  user_id: number
  user_email: string
  user_name: string
  amount: number
  bonus_amount: number
  pay_amount: number
  currency: string
  fee_rate: number
  payment_type: string
  out_trade_no: string
  status: string
  order_type: string
  created_at: string
  expires_at: string
  refund_amount: number
  refund_reason?: string
  refund_requested_at?: string
  refund_requested_by?: string
  refund_request_reason?: string
}

const allOrders: OrderRow[] = [
  {
    id: 1,
    user_id: 7,
    user_email: 'bob@example.com',
    user_name: 'Bob',
    amount: 100,
    bonus_amount: 5,
    pay_amount: 95,
    currency: 'USD',
    fee_rate: 0,
    payment_type: 'alipay',
    out_trade_no: 'ORD-1',
    status: 'COMPLETED',
    order_type: 'balance',
    created_at: '2026-12-16T00:00:00Z',
    expires_at: '2026-12-16T01:00:00Z',
    refund_amount: 0,
  },
  {
    id: 2,
    user_id: 8,
    user_email: 'carol@example.com',
    user_name: 'Carol',
    amount: 50,
    bonus_amount: 0,
    pay_amount: 50,
    currency: 'USD',
    fee_rate: 0,
    payment_type: 'alipay',
    out_trade_no: 'ORD-2',
    status: 'REFUND_REQUESTED',
    order_type: 'balance',
    created_at: '2026-12-16T00:00:00Z',
    expires_at: '2026-12-16T01:00:00Z',
    refund_amount: 0,
    refund_requested_at: '2026-12-16T00:30:00Z',
    refund_requested_by: '7',
    refund_request_reason: '=requested',
  },
  {
    id: 3,
    user_id: 9,
    user_email: 'dave@example.com',
    user_name: 'Dave',
    amount: 80,
    bonus_amount: 0,
    pay_amount: 80,
    currency: 'USD',
    fee_rate: 0,
    payment_type: 'alipay',
    out_trade_no: 'ORD-3',
    status: 'COMPLETED',
    order_type: 'balance',
    created_at: '2026-12-16T00:00:00Z',
    expires_at: '2026-12-16T01:00:00Z',
    refund_amount: 20,
    refund_reason: '=bad formula',
    refund_requested_by: '7',
  },
  {
    id: 4,
    user_id: 10,
    user_email: 'erin@example.com',
    user_name: 'Erin',
    amount: 30,
    bonus_amount: 0,
    pay_amount: 30,
    currency: 'USD',
    fee_rate: 0,
    payment_type: 'alipay',
    out_trade_no: 'ORD-4',
    status: 'REFUNDED',
    order_type: 'balance',
    created_at: '2026-12-16T00:00:00Z',
    expires_at: '2026-12-16T01:00:00Z',
    refund_amount: 30,
    refund_reason: 'requested by user',
    refund_requested_by: '7',
  },
]

for (let id = 5; id <= 107; id += 1) {
  allOrders.push({
    id,
    user_id: id + 100,
    user_email: `user${id}@example.com`,
    user_name: `User ${id}`,
    amount: 10,
    bonus_amount: 0,
    pay_amount: 10,
    currency: 'USD',
    fee_rate: 0,
    payment_type: 'alipay',
    out_trade_no: `ORD-${id}`,
    status: 'PAID',
    order_type: 'balance',
    created_at: '2026-12-16T00:00:00Z',
    expires_at: '2026-12-16T01:00:00Z',
    refund_amount: 0,
  })
}

function envelope<T>(data: T): AxiosResponse {
  return {
    data: { code: 0, message: 'success', data },
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(),
    config: {} as InternalAxiosRequestConfig,
  }
}

function paginate(config: InternalAxiosRequestConfig): AxiosResponse {
  const page = Number(config.params?.page ?? 1)
  const pageSize = Number(config.params?.page_size ?? 20)
  const status = String(config.params?.status ?? '')
  const filtered = status ? allOrders.filter((order) => order.status === status) : allOrders
  const pages = Math.max(1, Math.ceil(filtered.length / pageSize))
  const start = (page - 1) * pageSize
  return envelope({
    items: filtered.slice(start, start + pageSize),
    total: filtered.length,
    page,
    page_size: pageSize,
    pages,
  })
}

async function readBlob(blob: Blob): Promise<string> {
  if (typeof blob.text === 'function') return blob.text()
  return await new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result ?? ''))
    reader.onerror = () => reject(reader.error)
    reader.readAsText(blob)
  })
}

const AppLayoutStub = defineComponent({
  template: '<div><slot /></div>',
})

const OrderTableStub = defineComponent({
  props: ['orders', 'loading', 'showUser'],
  template: '<div data-test="order-table">{{ orders.length }}</div>',
})

const BaseDialogStub = defineComponent({
  props: ['show', 'title', 'width'],
  emits: ['close'],
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
})

const ManualCreditWorkspaceStub = defineComponent({
  template: '<div data-test="manual-credit-workspace" />',
})

async function mountView() {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  const wrapper = mount(AdminOrdersView, {
    global: {
      plugins: [pinia, i18n],
      stubs: {
        AppLayout: AppLayoutStub,
        OrderTable: OrderTableStub,
        BaseDialog: BaseDialogStub,
        AdminRefundDialog: true,
        OrderStatusBadge: true,
        Select: true,
        ManualCreditWorkspace: ManualCreditWorkspaceStub,
      },
    },
  })
  await flushPromises()
  return { wrapper, pinia }
}

beforeEach(() => {
  requests = []
  downloadedBlobs = []
  URL.createObjectURL = vi.fn((blob: Blob) => {
    downloadedBlobs.push(blob)
    return `blob:test-${downloadedBlobs.length}`
  }) as typeof URL.createObjectURL
  URL.revokeObjectURL = vi.fn() as typeof URL.revokeObjectURL
  HTMLAnchorElement.prototype.click = vi.fn()

  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.url === '/admin/payment/orders') {
      const response = paginate(config)
      response.config = config
      return response
    }
    throw new Error(`unexpected request ${config.method} ${config.url}`)
  }
})

afterEach(() => {
  apiClient.defaults.adapter = originalAdapter
  URL.createObjectURL = originalCreateObjectURL
  URL.revokeObjectURL = originalRevokeObjectURL
  HTMLAnchorElement.prototype.click = originalAnchorClick
})

describe('AdminOrdersView', () => {
  it('switches between order and manual-credit tabs', async () => {
    const { wrapper } = await mountView()

    expect(wrapper.find('[data-test="order-table"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="manual-credit-workspace"]').exists()).toBe(false)

    await wrapper.get('[data-test="manual-credits-tab"]').trigger('click')
    expect(wrapper.find('[data-test="order-table"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="manual-credit-workspace"]').exists()).toBe(true)

    await wrapper.get('[data-test="admin-orders-tab"]').trigger('click')
    expect(wrapper.find('[data-test="order-table"]').exists()).toBe(true)
  })

  it('exports every order page using the active order filters', async () => {
    const { wrapper, pinia } = await mountView()
    const state = (wrapper.vm as any).$.setupState
    state.orderSearch = 'bob'
    state.orderFilters.payment_type = 'alipay'
    state.orderFilters.order_type = 'balance'

    const beforeExport = requests.length
    await wrapper.get('[data-test="orders-export"]').trigger('click')
    await flushPromises()

    const exportRequests = requests.slice(beforeExport)
    expect(exportRequests).toHaveLength(2)
    expect(exportRequests[0].headers.get('X-Sub2API-Audit-Export')).toBe('orders')
    expect(exportRequests[0].params).toEqual({
      keyword: 'bob',
      status: undefined,
      payment_type: 'alipay',
      order_type: 'balance',
      page: 1,
      page_size: 100,
      timezone: expect.any(String),
    })
    expect(exportRequests[1].params).toEqual({
      keyword: 'bob',
      status: undefined,
      payment_type: 'alipay',
      order_type: 'balance',
      page: 2,
      page_size: 100,
      timezone: expect.any(String),
    })

    expect(downloadedBlobs).toHaveLength(1)
    const content = await readBlob(downloadedBlobs[0])
    expect(content).toContain('ORD-1')
    expect(content).toContain('ORD-2')
    expect(content).toContain('ORD-4')
    expect(content).toContain('ORD-107')
    expect(content).toContain("'=requested")
    const appStore = useAppStore(pinia)
    expect(appStore.toasts.some((toast) => toast.message === 'Export completed')).toBe(true)
  })

  it('exports refunds across all pages while preserving the current status filter', async () => {
    const { wrapper } = await mountView()
    const state = (wrapper.vm as any).$.setupState
    state.orderSearch = 'bob'
    state.orderFilters.status = 'COMPLETED'

    const beforeExport = requests.length
    await wrapper.get('[data-test="refunds-export"]').trigger('click')
    await flushPromises()

    const exportRequests = requests.slice(beforeExport)
    expect(exportRequests).toHaveLength(1)
    expect(exportRequests[0].headers.get('X-Sub2API-Audit-Export')).toBe('refunds')
    expect(exportRequests[0].params).toEqual({
      keyword: 'bob',
      status: 'COMPLETED',
      payment_type: undefined,
      order_type: undefined,
      page: 1,
      page_size: 100,
      timezone: expect.any(String),
    })

    expect(downloadedBlobs).toHaveLength(1)
    const content = await readBlob(downloadedBlobs[0])
    expect(content).toContain('ORD-3')
    expect(content).toContain("'=bad formula")
    expect(content).not.toContain('ORD-1')
  })
})
