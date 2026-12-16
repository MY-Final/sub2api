import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import ManualCreditWorkspace from '../components/ManualCreditWorkspace.vue'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'

const originalAdapter = apiClient.defaults.adapter
const originalCreateObjectURL = URL.createObjectURL
const originalRevokeObjectURL = URL.revokeObjectURL
const originalAnchorClick = HTMLAnchorElement.prototype.click

let requests: InternalAxiosRequestConfig[] = []
let downloadUrls: string[] = []
let exportFailure = false

function envelope<T>(data: T, headers: Record<string, string> = {}): AxiosResponse {
  return {
    data: { code: 0, message: 'success', data },
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(headers),
    config: {} as InternalAxiosRequestConfig,
  }
}

function credit(id: number, status: 'completed' | 'reversed' = 'completed') {
  return {
    id,
    user_id: 7,
    user_email: 'user@example.com',
    user_username: 'user',
    paid_amount: '10.00000000',
    bonus_amount: '2.00000000',
    total_amount: '12.00000000',
    reason: 'Offline transfer',
    reference: `BANK-${id}`,
    remark: '',
    idempotency_key: `key-${id}`,
    operator_id: 1,
    operator_username: 'admin',
    status,
    created_at: '2026-12-16T00:00:00Z',
    reversed_at: null,
    reversal_reason: '',
    reversal_operator_id: null,
    reversal_operator_username: '',
  }
}

function listResponse(page: number, ids: number[]) {
  return envelope({
    items: ids.map((id) => credit(id)),
    total: 45,
    page,
    page_size: 20,
    pages: 3,
    summary: {
      count: 12,
      paid_amount: '100.50000000',
      bonus_amount: '20.25000000',
      total_amount: '120.75000000',
    },
  })
}

const FormDialogStub = defineComponent({
  name: 'ManualCreditFormDialog',
  props: { show: Boolean },
  emits: ['close', 'success'],
  template: '<div data-test="form-dialog-stub" />',
})

const DetailDialogStub = defineComponent({
  name: 'ManualCreditDetailDialog',
  props: { show: Boolean, creditId: { type: Number, default: null }, reloadToken: Number },
  emits: ['close', 'reverse'],
  template: '<div data-test="detail-dialog-stub" />',
})

const ReverseDialogStub = defineComponent({
  name: 'ManualCreditReverseDialog',
  props: { show: Boolean, record: { type: Object, default: null } },
  emits: ['close', 'success', 'refresh'],
  template: '<div data-test="reverse-dialog-stub" />',
})

async function mountWorkspace() {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  const wrapper = mount(ManualCreditWorkspace, {
    global: {
      plugins: [pinia, i18n],
      stubs: {
        ManualCreditFormDialog: FormDialogStub,
        ManualCreditDetailDialog: DetailDialogStub,
        ManualCreditReverseDialog: ReverseDialogStub,
      },
    },
  })
  await flushPromises()
  return { wrapper, pinia }
}

beforeEach(() => {
  requests = []
  downloadUrls = []
  exportFailure = false
  URL.createObjectURL = vi.fn(() => {
    const url = `blob:test-${downloadUrls.length}`
    downloadUrls.push(url)
    return url
  }) as typeof URL.createObjectURL
  URL.revokeObjectURL = vi.fn() as typeof URL.revokeObjectURL
  HTMLAnchorElement.prototype.click = vi.fn()

  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.url === '/admin/finance/manual-credits') {
      const page = Number(config.params?.page ?? 1)
      const response = page === 2 ? listResponse(2, [10, 11]) : listResponse(1, [9])
      response.config = config
      return response
    }
    if (config.url === '/admin/finance/manual-credits/export') {
      if (exportFailure) {
        const error = new Error('export failed') as Error & Record<string, unknown>
        error.isAxiosError = true
        error.config = config
        error.response = {
          status: 500,
          statusText: 'ERROR',
          headers: new AxiosHeaders(),
          data: { code: 500, reason: 'EXPORT_FAILED', message: 'export failed' },
          config,
        }
        throw error
      }
      const response: AxiosResponse = {
        data: new Blob(['\uFEFFrecord_id\r\n'], { type: 'text/csv;charset=utf-8' }),
        status: 200,
        statusText: 'OK',
        headers: new AxiosHeaders({
          'Content-Type': 'text/csv; charset=utf-8',
          'Content-Disposition': 'attachment; filename=manual-credits-20261217-010203.csv',
        }),
        config,
      }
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

describe('ManualCreditWorkspace', () => {
  it('renders summary and rows, applies filters, paginates, refreshes, and exports', async () => {
    const { wrapper, pinia } = await mountWorkspace()

    expect(wrapper.get('[data-test="manual-credit-summary-count"]').text()).toBe('12')
    expect(wrapper.get('[data-test="manual-credit-summary-paid"]').text()).toBe('100.50')
    expect(wrapper.get('[data-test="manual-credit-summary-bonus"]').text()).toBe('20.25')
    expect(wrapper.get('[data-test="manual-credit-summary-total"]').text()).toBe('120.75')
    expect(wrapper.text()).toContain('user@example.com')
    expect(wrapper.text()).toContain('10.00')
    expect(wrapper.text()).toContain('Offline transfer')

    const state = (wrapper.vm as any).$.setupState
    state.filters.status = 'reversed'
    await wrapper.get('[data-test="manual-credit-keyword"]').setValue('alice')
    await wrapper.get('[data-test="manual-credit-user-id"]').setValue('7')
    await wrapper.get('[data-test="manual-credit-operator-id"]').setValue('1')
    await wrapper.get('[data-test="manual-credit-start-at"]').setValue('2026-12-01')
    await wrapper.get('[data-test="manual-credit-end-at"]').setValue('2026-12-02')
    await wrapper.get('[data-test="manual-credit-user-id"]').trigger('keyup.enter')
    await flushPromises()

    const filtered = requests.at(-1)
    expect(filtered?.params).toEqual({
      page: 1,
      page_size: 20,
      user_id: 7,
      operator_id: 1,
      keyword: 'alice',
      status: 'reversed',
      start_at: '2026-12-01',
      end_at: '2026-12-02',
      timezone: expect.any(String),
    })

    state.handlePageChange(2)
    await flushPromises()
    expect(requests.at(-1)?.params?.page).toBe(2)
    expect(wrapper.text()).toContain('#10')
    expect(wrapper.text()).toContain('#11')

    wrapper.findComponent(FormDialogStub).vm.$emit('success', {
      data: credit(12),
      replayed: false,
    })
    await flushPromises()
    expect(requests.at(-1)?.params?.page).toBe(1)
    const appStore = useAppStore(pinia)
    expect(appStore.toasts.some((toast) => toast.message === 'Manual credit created')).toBe(true)

    const requestCountBeforeExport = requests.length
    await wrapper.get('[data-test="manual-credit-export"]').trigger('click')
    await flushPromises()
    const exportRequest = requests[requestCountBeforeExport]
    expect(exportRequest?.url).toBe('/admin/finance/manual-credits/export')
    expect(exportRequest?.responseType).toBe('blob')
    expect(exportRequest?.params).toEqual({
      user_id: 7,
      operator_id: 1,
      keyword: 'alice',
      status: 'reversed',
      start_at: '2026-12-01',
      end_at: '2026-12-02',
      timezone: expect.any(String),
    })
    expect(downloadUrls).toHaveLength(1)
    expect(HTMLAnchorElement.prototype.click).toHaveBeenCalledTimes(1)
    expect(appStore.toasts.some((toast) => toast.message === 'Export completed')).toBe(true)
  })

  it('validates numeric and date filters before requesting data', async () => {
    const { wrapper } = await mountWorkspace()
    const initialRequestCount = requests.length
    await wrapper.get('[data-test="manual-credit-user-id"]').setValue('abc')
    await wrapper.get('[data-test="manual-credit-user-id"]').trigger('keyup.enter')
    await flushPromises()

    expect(wrapper.get('[data-test="manual-credit-filter-error"]').text()).toBe(
      'User ID must be a positive integer',
    )
    expect(requests).toHaveLength(initialRequestCount)

    await wrapper.get('[data-test="manual-credit-user-id"]').setValue('')
    const startInput = wrapper.get('[data-test="manual-credit-start-at"]')
    const endInput = wrapper.get('[data-test="manual-credit-end-at"]')
    ;(startInput.element as HTMLInputElement).value = '2026-12-05'
    await startInput.trigger('input')
    ;(endInput.element as HTMLInputElement).value = '2026-12-01'
    await endInput.trigger('input')
    await endInput.trigger('change')
    await flushPromises()

    expect(wrapper.get('[data-test="manual-credit-filter-error"]').text()).toBe(
      'Start date must not be after end date',
    )
    expect(requests).toHaveLength(initialRequestCount)
  })

  it('shows an export failure message without losing the list', async () => {
    exportFailure = true
    const { wrapper, pinia } = await mountWorkspace()

    await wrapper.get('[data-test="manual-credit-export"]').trigger('click')
    await flushPromises()

    const appStore = useAppStore(pinia)
    expect(appStore.toasts.some((toast) => toast.type === 'error' && toast.message === 'export failed')).toBe(
      true,
    )
    expect(wrapper.text()).toContain('user@example.com')
  })

  it('reloads the current page when a reversal reports a refresh', async () => {
    const { wrapper } = await mountWorkspace()
    const before = requests.length

    wrapper.findComponent(ReverseDialogStub).vm.$emit('refresh')
    await flushPromises()

    expect(requests).toHaveLength(before + 1)
    expect(requests.at(-1)?.params?.page).toBe(1)
  })
})
