import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import ManualCreditReverseDialog from '../components/ManualCreditReverseDialog.vue'
import type { ManualCredit } from '@/types/finance'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'

const originalAdapter = apiClient.defaults.adapter
let requests: InternalAxiosRequestConfig[] = []
let postHandler: (config: InternalAxiosRequestConfig) => Promise<AxiosResponse> = async () => {
  throw new Error('post handler not configured')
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

function axiosError(
  config: InternalAxiosRequestConfig,
  status: number,
  reason: string,
  message: string,
) {
  const error = new Error(message) as Error & Record<string, unknown>
  error.isAxiosError = true
  error.config = config
  error.response = {
    status,
    statusText: 'ERROR',
    headers: new AxiosHeaders(),
    data: { code: status, reason, message },
    config,
  }
  return error
}

function makeCredit(overrides: Partial<ManualCredit> = {}): ManualCredit {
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
    ...overrides,
  }
}

function reversedDetail(record: ManualCredit) {
  return {
    record,
    before: { balance: '0.00000000', paid_balance: '0.00000000', bonus_balance: '0.00000000' },
    after: { balance: '12.00000000', paid_balance: '10.00000000', bonus_balance: '2.00000000' },
    operations: [],
  }
}

const BaseDialogStub = defineComponent({
  props: { show: Boolean, title: String },
  emits: ['close'],
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
})

async function mountDialog(record: ManualCredit = makeCredit()) {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  const wrapper = mount(ManualCreditReverseDialog, {
    props: { show: false, record },
    global: {
      plugins: [pinia, i18n],
      stubs: {
        BaseDialog: BaseDialogStub,
        TotpStepUpDialog: true,
        Icon: true,
      },
    },
  })
  await wrapper.setProps({ show: true })
  await flushPromises()
  return { wrapper, pinia }
}

async function enterConfirmStep(wrapper: Awaited<ReturnType<typeof mountDialog>>['wrapper']) {
  await wrapper.get('[data-test="manual-credit-reverse-reason"]').setValue('Duplicate entry')
  await wrapper.get('[data-test="manual-credit-reverse-next"]').trigger('click')
  await flushPromises()
}

beforeEach(() => {
  requests = []
  postHandler = async () => {
    throw new Error('post handler not configured')
  }
  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.url === '/admin/finance/manual-credits/9/reverse') {
      const response = await postHandler(config)
      response.config = config
      return response
    }
    throw new Error(`unexpected request ${config.method} ${config.url}`)
  }
})

afterEach(() => {
  apiClient.defaults.adapter = originalAdapter
})

describe('ManualCreditReverseDialog', () => {
  it('confirms the deducted balances and prevents duplicate submits', async () => {
    let resolvePost!: (response: AxiosResponse) => void
    postHandler = () =>
      new Promise<AxiosResponse>((resolve) => {
        resolvePost = resolve
      })
    const record = makeCredit()

    const { wrapper } = await mountDialog(record)
    await enterConfirmStep(wrapper)

    expect(wrapper.find('[data-test="manual-credit-reverse-confirm"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="manual-credit-reverse-deduct-paid"]').text()).toBe('-10.00')
    expect(wrapper.get('[data-test="manual-credit-reverse-deduct-bonus"]').text()).toBe('-2.00')

    const submit = wrapper.get('[data-test="manual-credit-reverse-submit"]')
    await submit.trigger('click')
    await flushPromises()
    expect(submit.attributes('disabled')).toBeDefined()
    await submit.trigger('click')
    await flushPromises()

    const postRequests = requests.filter((request) => request.method === 'post')
    expect(postRequests).toHaveLength(1)
    expect(typeof postRequests[0].headers.get('Idempotency-Key')).toBe('string')
    expect(postRequests[0].headers.get('Idempotency-Key')).not.toBe('')
    const body =
      typeof postRequests[0].data === 'string' ? JSON.parse(postRequests[0].data) : postRequests[0].data
    expect(body).toEqual({ reason: 'Duplicate entry' })

    resolvePost(envelope(reversedDetail({ ...record, status: 'reversed' })))
    await flushPromises()
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('shows explicit messages for insufficient balance and already reversed errors', async () => {
    let attempts = 0
    postHandler = async (config) => {
      attempts += 1
      if (attempts === 1) {
        throw axiosError(
          config,
          409,
          'INSUFFICIENT_BALANCE_FOR_REVERSAL',
          'insufficient balance for reversal',
        )
      }
      throw axiosError(config, 409, 'MANUAL_CREDIT_ALREADY_REVERSED', 'already reversed')
    }

    const { wrapper, pinia } = await mountDialog()
    await enterConfirmStep(wrapper)

    await wrapper.get('[data-test="manual-credit-reverse-submit"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="manual-credit-reverse-error"]').text()).toBe(
      'Insufficient balance for reversal',
    )
    expect(wrapper.emitted('refresh')).toHaveLength(1)

    await wrapper.get('[data-test="manual-credit-reverse-submit"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="manual-credit-reverse-error"]').text()).toBe(
      'Manual credit has already been reversed',
    )
    expect(wrapper.emitted('refresh')).toHaveLength(2)

    const postRequests = requests.filter((request) => request.method === 'post')
    expect(postRequests).toHaveLength(2)
    expect(postRequests[0].headers.get('Idempotency-Key')).toBe(
      postRequests[1].headers.get('Idempotency-Key'),
    )
    const appStore = useAppStore(pinia)
    expect(appStore.toasts.filter((toast) => toast.type === 'error')).toHaveLength(2)
  })
})
