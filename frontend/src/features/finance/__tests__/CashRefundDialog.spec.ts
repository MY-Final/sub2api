import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { defineComponent } from 'vue'
import { apiClient } from '@/api/client'
import CashRefundDialog from '../components/CashRefundDialog.vue'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'
import type { RefundQueueItem, RefundSourceDetail } from '@/types/finance'

const originalAdapter = apiClient.defaults.adapter
let requests: InternalAxiosRequestConfig[] = []
let detailOverride: Partial<RefundSourceDetail> | null = null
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

function queueSource(overrides: Partial<RefundQueueItem> = {}): RefundQueueItem {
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

function sourceDetail(overrides: Partial<RefundSourceDetail> = {}): RefundSourceDetail {
  return {
    ...queueSource(),
    pay_amount: '12.00000000',
    currency: 'USD',
    provider_key: 'alipay',
    subscription_days: 0,
    current_balance: '30.00000000',
    current_paid_balance: '20.00000000',
    current_bonus_balance: '10.00000000',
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

async function mountDialog(source: RefundQueueItem = queueSource()) {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  const wrapper = mount(CashRefundDialog, {
    props: { show: true, source },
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
  detailOverride = null
  postError = null
  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.method === 'get' && config.url === '/admin/finance/refunds/sources/payment_order/101') {
      const response = envelope(sourceDetail(detailOverride ?? {}))
      response.config = config
      return response
    }
    if (config.method === 'get' && config.url === '/admin/finance/refunds/sources/payment_order/303') {
      const response = envelope(sourceDetail({
        source_id: 303,
        source_kind: 'subscription',
        amount: '30.00000000',
        paid_amount: '30.00000000',
        bonus_amount: '0',
        subscription_days: 30,
        ...(detailOverride ?? {}),
      }))
      response.config = config
      return response
    }
    if (config.method === 'post' && config.url === '/admin/finance/refunds/cash/payment-orders/101') {
      if (postError) {
        const error = new Error('refund failed') as Error & Record<string, unknown>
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
      const response = envelope({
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
      })
      response.config = config
      return response
    }
    if (config.method === 'post' && config.url === '/admin/finance/refunds/cash/manual-credits/404') {
      const response = envelope({ id: 56 })
      response.config = config
      return response
    }
    throw new Error(`unexpected request ${config.method} ${config.url}`)
  }
})

afterEach(() => {
  apiClient.defaults.adapter = originalAdapter
})

describe('CashRefundDialog', () => {
  it('shows the balance impact and requires confirmation before submitting', async () => {
    const wrapper = await mountDialog()

    expect(wrapper.get('[data-test="cash-refund-amount"]').text()).toContain('12.00')
    expect(wrapper.get('[data-test="cash-refund-paid-deduction"]').text()).toContain('10.00')
    expect(wrapper.get('[data-test="cash-refund-bonus-deduction"]').text()).toContain('2.00')
    expect(wrapper.get('[data-test="cash-refund-after-balance"]').text()).toBe('18.00')

    const nextButton = wrapper.get('[data-test="cash-refund-next"]')
    expect(nextButton.attributes('disabled')).toBeDefined()

    await wrapper.get('[data-test="cash-refund-reason"]').setValue('Offline bank transfer')
    expect(nextButton.attributes('disabled')).toBeDefined()

    await wrapper.get('[data-test="cash-refund-external-confirm"]').setValue(true)
    expect(nextButton.attributes('disabled')).toBeUndefined()

    await nextButton.trigger('click')
    expect(wrapper.get('[data-test="cash-refund-confirm-reason"]').text()).toBe('Offline bank transfer')

    await wrapper.get('[data-test="cash-refund-submit"]').trigger('click')
    await flushPromises()

    const post = requests.find((request) => request.method === 'post')!
    expect(post.url).toBe('/admin/finance/refunds/cash/payment-orders/101')
    expect(post.headers?.['Idempotency-Key']).toBeTruthy()
    expect(JSON.parse(String(post.data))).toEqual({
      reason: 'Offline bank transfer',
      external_refund_completed: true,
    })
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('blocks submission when the wallet balance is insufficient', async () => {
    detailOverride = { current_balance: '5.00000000', current_paid_balance: '5.00000000', current_bonus_balance: '0' }
    const wrapper = await mountDialog()

    expect(wrapper.find('[data-test="cash-refund-insufficient"]').exists()).toBe(true)
    await wrapper.get('[data-test="cash-refund-reason"]').setValue('Insufficient')
    await wrapper.get('[data-test="cash-refund-external-confirm"]').setValue(true)
    expect(wrapper.get('[data-test="cash-refund-next"]').attributes('disabled')).toBeDefined()
    expect(requests.some((request) => request.method === 'post')).toBe(false)
  })

  it('shows subscription day deduction for subscription orders', async () => {
    const wrapper = await mountDialog(queueSource({
      source_id: 303,
      source_kind: 'subscription',
      amount: '30.00000000',
      paid_amount: '30.00000000',
      bonus_amount: '0',
      subscription_days: 30,
    }))

    expect(wrapper.get('[data-test="cash-refund-subscription-days"]').text()).toContain('30')
    expect(wrapper.find('[data-test="cash-refund-paid-deduction"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="cash-refund-insufficient"]').exists()).toBe(false)
  })

  it('surfaces refund errors and requests a queue refresh', async () => {
    postError = {
      code: 409,
      reason: 'REFUND_INSUFFICIENT_BALANCE',
      message: 'current wallet balance is insufficient for cash refund',
    }
    const wrapper = await mountDialog()

    await wrapper.get('[data-test="cash-refund-reason"]').setValue('Offline bank transfer')
    await wrapper.get('[data-test="cash-refund-external-confirm"]').setValue(true)
    await wrapper.get('[data-test="cash-refund-next"]').trigger('click')
    await wrapper.get('[data-test="cash-refund-submit"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-test="cash-refund-error"]').text())
      .toContain('The current balance is insufficient for this offline refund')
    expect(wrapper.emitted('refresh')).toHaveLength(1)
    expect(wrapper.emitted('success')).toBeUndefined()
  })
})
