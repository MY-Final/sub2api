import { afterEach, describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import ManualCreditDetailDialog from '../components/ManualCreditDetailDialog.vue'
import type { ManualCreditDetail } from '@/types/finance'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'

const originalAdapter = apiClient.defaults.adapter

function envelope<T>(data: T): AxiosResponse {
  return {
    data: { code: 0, message: 'success', data },
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(),
    config: {} as InternalAxiosRequestConfig,
  }
}

function makeDetail(reversed: boolean): ManualCreditDetail {
  return {
    record: {
      id: 9,
      user_id: 7,
      user_email: 'user@example.com',
      user_username: 'user',
      paid_amount: '10.00000000',
      bonus_amount: '2.00000000',
      total_amount: '12.00000000',
      reason: 'Offline transfer with a long reason',
      reference: 'BANK-9',
      remark: 'remark text',
      idempotency_key: 'key-9',
      operator_id: 1,
      operator_username: 'admin',
      status: reversed ? 'reversed' : 'completed',
      created_at: '2026-12-16T00:00:00Z',
      reversed_at: reversed ? '2026-12-16T02:00:00Z' : null,
      reversal_reason: reversed ? 'Duplicate entry' : '',
      reversal_operator_id: reversed ? 2 : null,
      reversal_operator_username: reversed ? 'admin2' : '',
    },
    before: {
      balance: '5.00000000',
      paid_balance: '4.00000000',
      bonus_balance: '1.00000000',
    },
    after: {
      balance: '17.00000000',
      paid_balance: '14.00000000',
      bonus_balance: '3.00000000',
    },
    operations: [
      {
        id: 21,
        operation_type: 'manual_credit',
        operator_id: 1,
        operator_username: 'admin',
        target_user_id: 7,
        manual_credit_id: 9,
        reversal_id: null,
        paid_delta: '10.00000000',
        bonus_delta: '2.00000000',
        paid_before: '4.00000000',
        bonus_before: '1.00000000',
        paid_after: '14.00000000',
        bonus_after: '3.00000000',
        reason: 'Offline transfer with a long reason',
        created_at: '2026-12-16T00:00:00Z',
      },
      ...(reversed
        ? [
            {
              id: 22,
              operation_type: 'manual_credit_reversal' as const,
              operator_id: 2,
              operator_username: 'admin2',
              target_user_id: 7,
              manual_credit_id: 9,
              reversal_id: 5,
              paid_delta: '-10.00000000',
              bonus_delta: '-2.00000000',
              paid_before: '14.00000000',
              bonus_before: '3.00000000',
              paid_after: '4.00000000',
              bonus_after: '1.00000000',
              reason: 'Duplicate entry',
              created_at: '2026-12-16T02:00:00Z',
            },
          ]
        : []),
    ],
  }
}

const BaseDialogStub = defineComponent({
  props: { show: Boolean, title: String, width: String },
  emits: ['close'],
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
})

async function mountDialog(detail: ManualCreditDetail) {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  apiClient.defaults.adapter = async (config) => {
    if (config.url === '/admin/finance/manual-credits/9') {
      const response = envelope(detail)
      response.config = config
      return response
    }
    throw new Error(`unexpected request ${config.method} ${config.url}`)
  }
  const wrapper = mount(ManualCreditDetailDialog, {
    props: { show: true, creditId: 9 },
    global: {
      plugins: [pinia, i18n],
      stubs: {
        BaseDialog: BaseDialogStub,
        Icon: true,
      },
    },
  })
  await flushPromises()
  return wrapper
}

afterEach(() => {
  apiClient.defaults.adapter = originalAdapter
})

describe('ManualCreditDetailDialog', () => {
  it('shows full record metadata, balance snapshots, and creation operation', async () => {
    const wrapper = await mountDialog(makeDetail(false))

    expect(wrapper.find('[data-test="manual-credit-detail"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="manual-credit-detail-reason"]').text()).toBe(
      'Offline transfer with a long reason',
    )
    expect(wrapper.get('[data-test="manual-credit-detail-idempotency"]').text()).toBe('key-9')
    expect(wrapper.get('[data-test="manual-credit-detail-reference"]').text()).toBe('BANK-9')
    expect(wrapper.get('[data-test="manual-credit-before-paid"]').text()).toBe('4.00')
    expect(wrapper.get('[data-test="manual-credit-before-bonus"]').text()).toBe('1.00')
    expect(wrapper.get('[data-test="manual-credit-after-paid"]').text()).toBe('14.00')
    expect(wrapper.get('[data-test="manual-credit-after-bonus"]').text()).toBe('3.00')
    expect(wrapper.find('[data-test="manual-credit-operation-manual_credit"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('+10.00')
    expect(wrapper.text()).toContain('+2.00')
    expect(wrapper.find('[data-test="manual-credit-detail-reverse"]').exists()).toBe(true)

    await wrapper.get('[data-test="manual-credit-detail-reverse"]').trigger('click')
    expect(wrapper.emitted('reverse')).toHaveLength(1)
  })

  it('shows reversal metadata, linked reversal operation, and hides the reverse action', async () => {
    const wrapper = await mountDialog(makeDetail(true))

    expect(wrapper.find('[data-test="manual-credit-detail-reversal"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Duplicate entry')
    expect(wrapper.text()).toContain('admin2')
    expect(wrapper.find('[data-test="manual-credit-operation-manual_credit_reversal"]').exists()).toBe(
      true,
    )
    expect(wrapper.get('[data-test="manual-credit-operation-reversal-id"]').text()).toContain('#5')
    expect(wrapper.find('[data-test="manual-credit-detail-reverse"]').exists()).toBe(false)
  })
})
