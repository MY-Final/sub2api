import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import type { AffiliateRebateRecord } from '@/api/admin/affiliates'
import { useAppStore } from '@/stores/app'
import AffiliateRebatesWorkspace from '../components/AffiliateRebatesWorkspace.vue'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'

const originalAdapter = apiClient.defaults.adapter
const originalCreateObjectURL = URL.createObjectURL
const originalRevokeObjectURL = URL.revokeObjectURL
const originalAnchorClick = HTMLAnchorElement.prototype.click

let requests: InternalAxiosRequestConfig[] = []
let downloadUrls: string[] = []

function envelope<T>(data: T): AxiosResponse {
  return {
    data: { code: 0, message: 'success', data },
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(),
    config: {} as InternalAxiosRequestConfig,
  }
}

function rebate(rebateId: number, overrides: Partial<AffiliateRebateRecord> = {}): AffiliateRebateRecord {
  return {
    rebate_id: rebateId,
    source_type: 'topup',
    source_id: rebateId,
    source_key: `source-${rebateId}`,
    base_amount: 100,
    rate_percent: 10,
    order_id: rebateId,
    out_trade_no: `ORD-${rebateId}`,
    inviter_id: 4,
    inviter_email: 'inviter@example.com',
    inviter_username: 'inviter',
    invitee_id: 5,
    invitee_email: 'invitee@example.com',
    invitee_username: 'invitee',
    order_amount: 100,
    pay_amount: 100,
    rebate_amount: 10,
    reversed_amount: 0,
    status: 'active',
    reversed_at: null,
    reverse_reason: '',
    payment_type: 'alipay',
    order_status: 'COMPLETED',
    created_at: '2026-12-16T00:00:00Z',
    ...overrides,
  }
}

const AppLayoutStub = defineComponent({
  template: '<div><slot /></div>',
})

const TablePageLayoutStub = defineComponent({
  template:
    '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>',
})

async function mountWorkspace() {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  const wrapper = mount(AffiliateRebatesWorkspace, {
    global: {
      plugins: [pinia, i18n],
      stubs: {
        AppLayout: AppLayoutStub,
        TablePageLayout: TablePageLayoutStub,
      },
    },
  })
  await flushPromises()
  return { wrapper, pinia }
}

beforeEach(() => {
  localStorage.clear()
  requests = []
  downloadUrls = []
  URL.createObjectURL = vi.fn(() => {
    const url = `blob:test-${downloadUrls.length}`
    downloadUrls.push(url)
    return url
  }) as typeof URL.createObjectURL
  URL.revokeObjectURL = vi.fn() as typeof URL.revokeObjectURL
  HTMLAnchorElement.prototype.click = vi.fn()

  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.url !== '/admin/affiliates/rebates') {
      throw new Error(`unexpected request ${config.method} ${config.url}`)
    }
    const page = Number(config.params?.page ?? 1)
    const pageSize = Number(config.params?.page_size ?? 20)
    let items: AffiliateRebateRecord[]
    let pages: number
    if (pageSize === 100) {
      items = page === 1 ? [rebate(1), rebate(2)] : [rebate(3)]
      pages = 2
    } else {
      items = page === 1 ? [rebate(1), rebate(2)] : []
      pages = 1
    }
    const response = envelope({
      items,
      total: 3,
      page,
      page_size: pageSize,
      pages,
    })
    response.config = config
    return response
  }
})

afterEach(() => {
  apiClient.defaults.adapter = originalAdapter
  URL.createObjectURL = originalCreateObjectURL
  URL.revokeObjectURL = originalRevokeObjectURL
  HTMLAnchorElement.prototype.click = originalAnchorClick
  localStorage.clear()
})

describe('AffiliateRebatesWorkspace', () => {
  it('loads the rebate table with existing filters and defaults', async () => {
    const { wrapper } = await mountWorkspace()

    expect(requests).toHaveLength(1)
    expect(requests[0].params).toEqual({
      page: 1,
      page_size: 20,
      search: '',
      sort_by: 'created_at',
      sort_order: 'desc',
      timezone: expect.any(String),
    })
    expect(wrapper.text()).toContain('ORD-1')
    expect(wrapper.text()).toContain('inviter@example.com')
    expect(wrapper.text()).toContain('invitee@example.com')
  })

  it('exports all pages using the active filters and sort order', async () => {
    const { wrapper, pinia } = await mountWorkspace()
    const state = (wrapper.vm as any).$.setupState

    await wrapper.get('[data-test="affiliate-rebates-search"]').setValue('alice')
    await wrapper.get('[data-test="affiliate-rebates-start-at"]').setValue('2026-12-01')
    await wrapper.get('[data-test="affiliate-rebates-end-at"]').setValue('2026-12-02')
    await wrapper.get('[data-test="affiliate-rebates-source"]').setValue('topup')
    await wrapper.get('[data-test="affiliate-rebates-status"]').setValue('active')
    state.handleSort('rebate_amount', 'asc')
    await flushPromises()
    await new Promise((resolve) => setTimeout(resolve, 360))
    await flushPromises()

    const requestCountBeforeExport = requests.length
    await wrapper.get('[data-test="affiliate-rebates-export"]').trigger('click')
    await flushPromises()

    const exportRequests = requests.slice(requestCountBeforeExport)
    expect(exportRequests).toHaveLength(2)
    expect(exportRequests[0].headers.get('X-Sub2API-Audit-Export')).toBe('rebates')
    expect(exportRequests[0].params).toEqual({
      page: 1,
      page_size: 100,
      search: 'alice',
      start_at: '2026-12-01',
      end_at: '2026-12-02',
      sort_by: 'rebate_amount',
      sort_order: 'asc',
      timezone: expect.any(String),
      source_type: 'topup',
      status: 'active',
    })
    expect(exportRequests[1].params).toEqual({
      ...exportRequests[0].params,
      page: 2,
    })
    expect(downloadUrls).toHaveLength(1)
    expect(HTMLAnchorElement.prototype.click).toHaveBeenCalledTimes(1)
    const appStore = useAppStore(pinia)
    expect(appStore.toasts.some((toast) => toast.message === 'Export completed')).toBe(true)
  })
})
