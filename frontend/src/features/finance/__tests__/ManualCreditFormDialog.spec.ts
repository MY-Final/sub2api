import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { AxiosHeaders, type AxiosResponse, type InternalAxiosRequestConfig } from 'axios'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import ManualCreditFormDialog from '../components/ManualCreditFormDialog.vue'
import { createFinanceTestI18n, createFinanceTestPinia } from './testI18n'

const originalAdapter = apiClient.defaults.adapter
let requests: InternalAxiosRequestConfig[] = []
let postHandler: (config: InternalAxiosRequestConfig) => Promise<AxiosResponse> = async () => {
  throw new Error('post handler not configured')
}

function envelope<T>(data: T, headers: Record<string, string> = {}): AxiosResponse {
  return {
    data: { code: 0, message: 'success', data },
    status: 200,
    statusText: 'OK',
    headers: new AxiosHeaders(headers),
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

function parseData(config: InternalAxiosRequestConfig): Record<string, unknown> {
  return typeof config.data === 'string' ? JSON.parse(config.data) : config.data
}

function createdCreditResponse(): AxiosResponse {
  return envelope({
    id: 9,
    user_id: 7,
    user_email: 'user@example.com',
    user_username: 'user',
    paid_amount: '10.50000000',
    bonus_amount: '2.25000000',
    total_amount: '12.75000000',
    reason: 'Offline transfer',
    reference: 'BANK-1',
    remark: 'note',
    idempotency_key: 'test-key',
    operator_id: 1,
    operator_username: 'admin',
    status: 'completed',
    created_at: '2026-12-16T00:00:00Z',
    reversed_at: null,
    reversal_reason: '',
    reversal_operator_id: null,
    reversal_operator_username: '',
  })
}

const BaseDialogStub = defineComponent({
  props: { show: Boolean, title: String },
  emits: ['close'],
  template: '<div v-if="show" data-test="base-dialog"><slot /><slot name="footer" /></div>',
})

async function mountDialog() {
  const pinia = createFinanceTestPinia()
  const i18n = createFinanceTestI18n()
  const wrapper = mount(ManualCreditFormDialog, {
    props: { show: false },
    global: {
      plugins: [pinia, i18n],
      stubs: {
        BaseDialog: BaseDialogStub,
        TotpStepUpDialog: true,
        Icon: true,
        Teleport: true,
      },
    },
  })
  await wrapper.setProps({ show: true })
  await flushPromises()
  return { wrapper, pinia }
}

async function selectUser(wrapper: VueWrapper) {
  await wrapper.get('[data-test="finance-user-select"] .select-trigger').trigger('click')
  await flushPromises()
  await wrapper.get('.select-option').trigger('click')
  await flushPromises()
}

async function fillValidForm(wrapper: VueWrapper) {
  await selectUser(wrapper)
  await wrapper.get('[data-test="manual-credit-paid"]').setValue('10.5')
  await wrapper.get('[data-test="manual-credit-bonus"]').setValue('2.25')
  await wrapper.get('[data-test="manual-credit-reason"]').setValue('Offline transfer')
  await wrapper.get('[data-test="manual-credit-reference"]').setValue('BANK-1')
  await wrapper.get('[data-test="manual-credit-remark"]').setValue('note')
  await wrapper.get('[data-test="manual-credit-next"]').trigger('click')
  await flushPromises()
}

beforeEach(() => {
  requests = []
  postHandler = async () => {
    throw new Error('post handler not configured')
  }
  apiClient.defaults.adapter = async (config) => {
    requests.push(config)
    if (config.url === '/admin/users') {
      const response = envelope({
        items: [
          {
            id: 7,
            email: 'user@example.com',
            username: 'user',
            role: 'user',
            status: 'active',
          },
        ],
        total: 1,
        page: 1,
        page_size: 20,
        pages: 1,
      })
      response.config = config
      return response
    }
    if (config.url === '/admin/finance/manual-credits') {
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

describe('ManualCreditFormDialog', () => {
  it('opens a user dropdown with available users without requiring a search query', async () => {
    const { wrapper } = await mountDialog()

    const trigger = wrapper.get('[data-test="finance-user-select"] .select-trigger')
    expect(trigger.attributes('aria-haspopup')).toBe('true')
    expect(wrapper.find('.select-dropdown-portal').exists()).toBe(false)

    await trigger.trigger('click')
    await flushPromises()

    const option = wrapper.get('.select-option')
    expect(option.text()).toContain('#7')
    expect(option.text()).toContain('user@example.com')
    expect(option.text()).toContain('(user)')
    expect(requests.filter((request) => request.url === '/admin/users')).toHaveLength(1)
  })

  it('shows paid and bonus deltas on confirmation and prevents duplicate submits', async () => {
    let resolvePost!: (response: AxiosResponse) => void
    postHandler = () =>
      new Promise<AxiosResponse>((resolve) => {
        resolvePost = resolve
      })

    const { wrapper } = await mountDialog()
    await fillValidForm(wrapper)

    expect(wrapper.find('[data-test="manual-credit-confirm"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="manual-credit-confirm-paid"]').text()).toBe('+10.50')
    expect(wrapper.get('[data-test="manual-credit-confirm-bonus"]').text()).toBe('+2.25')
    expect(wrapper.get('[data-test="manual-credit-confirm-total"]').text()).toBe('+12.75')
    expect(wrapper.get('[data-test="manual-credit-confirm-reason"]').text()).toBe('Offline transfer')

    const submit = wrapper.get('[data-test="manual-credit-submit"]')
    await submit.trigger('click')
    await flushPromises()
    expect(submit.attributes('disabled')).toBeDefined()
    await submit.trigger('click')
    await flushPromises()

    const postRequests = requests.filter((request) => request.method === 'post')
    expect(postRequests).toHaveLength(1)
    const payload = parseData(postRequests[0])
    expect(payload).toEqual({
      user_id: 7,
      paid_amount: '10.5',
      bonus_amount: '2.25',
      reason: 'Offline transfer',
      reference: 'BANK-1',
      remark: 'note',
    })
    const key = postRequests[0].headers.get('Idempotency-Key')
    expect(typeof key).toBe('string')
    expect(key).not.toBe('')

    resolvePost(createdCreditResponse())
    await flushPromises()

    expect(wrapper.emitted('success')).toHaveLength(1)
    expect(wrapper.emitted('success')?.[0]?.[0]).toMatchObject({ replayed: false })
  })

  it('reuses the idempotency key when retrying the same payload after a transient error', async () => {
    let attempts = 0
    postHandler = async (config) => {
      attempts += 1
      if (attempts === 1) {
        throw axiosError(config, 500, 'INTERNAL_ERROR', 'internal error')
      }
      return createdCreditResponse()
    }

    const { wrapper } = await mountDialog()
    await fillValidForm(wrapper)

    await wrapper.get('[data-test="manual-credit-submit"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="manual-credit-error"]').text()).toBe('internal error')

    await wrapper.get('[data-test="manual-credit-submit"]').trigger('click')
    await flushPromises()

    const postRequests = requests.filter((request) => request.method === 'post')
    expect(postRequests).toHaveLength(2)
    const firstKey = postRequests[0].headers.get('Idempotency-Key')
    const secondKey = postRequests[1].headers.get('Idempotency-Key')
    expect(firstKey).toBe(secondKey)
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('shows a clear conflict message and uses a new key after IDEMPOTENCY_KEY_CONFLICT', async () => {
    let attempts = 0
    postHandler = async (config) => {
      attempts += 1
      if (attempts === 1) {
        throw axiosError(
          config,
          409,
          'IDEMPOTENCY_KEY_CONFLICT',
          'idempotency key reused with different payload',
        )
      }
      return createdCreditResponse()
    }

    const { wrapper, pinia } = await mountDialog()
    await fillValidForm(wrapper)

    await wrapper.get('[data-test="manual-credit-submit"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-test="manual-credit-error"]').text()).toBe(
      'Idempotency key conflicts with a different request',
    )
    const appStore = useAppStore(pinia)
    expect(appStore.toasts.some((toast) => toast.type === 'error')).toBe(true)

    await wrapper.get('[data-test="manual-credit-submit"]').trigger('click')
    await flushPromises()

    const postRequests = requests.filter((request) => request.method === 'post')
    expect(postRequests).toHaveLength(2)
    expect(postRequests[0].headers.get('Idempotency-Key')).not.toBe(
      postRequests[1].headers.get('Idempotency-Key'),
    )
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('rejects a submission when both amounts are blank', async () => {
    const { wrapper } = await mountDialog()
    await selectUser(wrapper)
    await wrapper.get('[data-test="manual-credit-reason"]').setValue('Offline transfer')
    await wrapper.get('[data-test="manual-credit-next"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-test="manual-credit-confirm"]').exists()).toBe(false)
    expect(wrapper.get('[data-test="manual-credit-amount-error"]').text()).toBe(
      'At least one amount must be greater than zero',
    )
    expect(requests.filter((request) => request.method === 'post')).toHaveLength(0)
  })
})
