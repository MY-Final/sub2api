import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import TicketCreateDialog from '../components/TicketCreateDialog.vue'

const api = vi.hoisted(() => ({
  create: vi.fn()
}))

vi.mock('@/api/tickets', () => ({
  userTicketsAPI: {
    create: api.create
  }
}))

function mountDialog() {
  return mount(TicketCreateDialog, {
    props: { show: true },
    global: { stubs: { teleport: true } }
  })
}

describe('TicketCreateDialog', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.create.mockResolvedValue({ id: 77 })
  })

  it('按分类提交相关字段与幂等请求标识', async () => {
    const wrapper = mountDialog()
    await wrapper.get('#ticket-create-category').setValue('api')
    await wrapper.get('#ticket-create-title').setValue(' 请求报错 ')
    await wrapper.get('#ticket-create-content').setValue('  多次重试仍然失败  ')
    await wrapper.get('#ticket-create-request-id').setValue('req-abc')
    await wrapper.get('#ticket-create-model').setValue('gpt-5')
    await wrapper.get('[data-testid="ticket-create-form"]').trigger('submit')
    await flushPromises()

    expect(api.create).toHaveBeenCalledTimes(1)
    const payload = api.create.mock.calls[0][0]
    expect(payload).toEqual({
      title: '请求报错',
      category: 'api',
      content: '多次重试仍然失败',
      request_id: 'req-abc',
      order_number: '',
      model_name: 'gpt-5',
      occurred_at: 0,
      request_key: expect.any(String),
      screenshots: []
    })
    expect(payload.request_key.length).toBeGreaterThan(0)
    expect(wrapper.emitted('created')?.[0]).toEqual([77])
  })

  it('支付分类展示订单号并校验必填项', async () => {
    const wrapper = mountDialog()
    await wrapper.get('#ticket-create-category').setValue('payment')
    expect(wrapper.find('#ticket-create-order').exists()).toBe(true)
    expect(wrapper.find('#ticket-create-request-id').exists()).toBe(false)

    await wrapper.get('[data-testid="ticket-create-form"]').trigger('submit')
    await flushPromises()
    expect(api.create).not.toHaveBeenCalled()
    expect(wrapper.get('[role="alert"]').text()).toContain('标题')

    await wrapper.get('#ticket-create-title').setValue('订单问题')
    await wrapper.get('#ticket-create-content').setValue('支付成功后额度未增加')
    await wrapper.get('#ticket-create-order').setValue('ORDER-9')
    await wrapper.get('[data-testid="ticket-create-form"]').trigger('submit')
    await flushPromises()
    expect(api.create).toHaveBeenCalledWith(
      expect.objectContaining({
        category: 'payment',
        order_number: 'ORDER-9',
        request_id: '',
        model_name: ''
      })
    )
  })
})
