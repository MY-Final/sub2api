import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import TicketComposer from '../components/TicketComposer.vue'

const api = vi.hoisted(() => ({
  userReply: vi.fn(),
  adminReply: vi.fn(),
  adminNote: vi.fn()
}))

vi.mock('@/api/tickets', () => ({
  userTicketsAPI: {
    reply: api.userReply
  },
  adminTicketsAPI: {
    reply: api.adminReply,
    addNote: api.adminNote
  }
}))

const successResult = {
  id: 100,
  ticket_version: 3,
  ticket_status: 'processing' as const
}

function mountComposer(overrides: Record<string, unknown> = {}) {
  return mount(TicketComposer, {
    props: {
      ticketId: 12,
      scope: 'admin' as const,
      actorRole: 'admin' as const,
      ticketStatus: 'pending' as const,
      ...overrides
    }
  })
}

describe('TicketComposer', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.userReply.mockResolvedValue(successResult)
    api.adminReply.mockResolvedValue(successResult)
    api.adminNote.mockResolvedValue(successResult)
  })

  it('管理员回复调用消息接口并携带幂等键', async () => {
    const wrapper = mountComposer()
    await wrapper.get('[data-testid="composer-textarea"]').setValue('  请联系技术支持  ')
    await wrapper.get('[data-testid="ticket-composer"]').trigger('submit')
    await flushPromises()

    expect(api.adminReply).toHaveBeenCalledTimes(1)
    const [ticketId, payload] = api.adminReply.mock.calls[0]
    expect(ticketId).toBe(12)
    expect(payload).toEqual({
      content: '请联系技术支持',
      request_key: expect.any(String),
      screenshots: []
    })
    expect(payload.request_key.length).toBeGreaterThan(0)
    expect(payload).not.toHaveProperty('resolve')
    expect(api.adminNote).not.toHaveBeenCalled()
    expect(wrapper.emitted('sent')?.[0]).toEqual([successResult, 'reply'])
    expect(
      (wrapper.get('[data-testid="composer-textarea"]').element as HTMLTextAreaElement).value
    ).toBe('')
  })

  it('备注模式只调用备注接口且不传递 resolve', async () => {
    const wrapper = mountComposer()
    await wrapper.get('[data-testid="composer-mode-note"]').trigger('click')
    await wrapper.get('[data-testid="composer-textarea"]').setValue('核对用户订单')
    await wrapper.get('[data-testid="ticket-composer"]').trigger('submit')
    await flushPromises()

    expect(api.adminNote).toHaveBeenCalledTimes(1)
    expect(api.adminReply).not.toHaveBeenCalled()
    const [ticketId, payload] = api.adminNote.mock.calls[0]
    expect(ticketId).toBe(12)
    expect(payload).toEqual({
      content: '核对用户订单',
      request_key: expect.any(String),
      screenshots: []
    })
    expect(payload).not.toHaveProperty('resolve')
    expect(wrapper.emitted('sent')?.[0]).toEqual([successResult, 'note'])
  })

  it('管理员可以回复并标记已解决', async () => {
    api.adminReply.mockResolvedValueOnce({
      id: 101,
      ticket_version: 4,
      ticket_status: 'resolved'
    })
    const wrapper = mountComposer()
    expect(wrapper.find('[data-testid="composer-resolve"]').exists()).toBe(true)
    await wrapper.get('[data-testid="composer-textarea"]').setValue('问题已修复')
    await wrapper.get('[data-testid="composer-resolve"]').trigger('click')
    await flushPromises()

    expect(api.adminReply).toHaveBeenCalledWith(12, {
      content: '问题已修复',
      request_key: expect.any(String),
      screenshots: [],
      resolve: true
    })
    expect(wrapper.emitted('sent')?.[0]?.[1]).toBe('reply')
  })

  it('用户界面不提供内部备注与解决操作', async () => {
    const wrapper = mountComposer({
      scope: 'user',
      actorRole: 'user',
      ticketStatus: 'waiting'
    })
    expect(wrapper.find('[data-testid="composer-mode-note"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="composer-resolve"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('恢复为待处理状态')

    await wrapper.get('[data-testid="composer-textarea"]').setValue('补充信息')
    await wrapper.get('[data-testid="ticket-composer"]').trigger('submit')
    await flushPromises()

    expect(api.userReply).toHaveBeenCalledWith(12, {
      content: '补充信息',
      request_key: expect.any(String),
      screenshots: []
    })
    expect(api.adminReply).not.toHaveBeenCalled()
  })

  it('版本冲突时提示刷新并在相同内容重试时复用幂等键', async () => {
    const wrapper = mountComposer()
    api.adminReply.mockRejectedValueOnce({ status: 409, reason: 'TICKET_CONFLICT' })
    await wrapper.get('[data-testid="composer-textarea"]').setValue('重复尝试')
    await wrapper.get('[data-testid="ticket-composer"]').trigger('submit')
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toContain('刷新后重试')
    expect(wrapper.emitted('conflict')).toHaveLength(1)
    expect(
      (wrapper.get('[data-testid="composer-textarea"]').element as HTMLTextAreaElement).value
    ).toBe('重复尝试')

    await wrapper.get('[data-testid="ticket-composer"]').trigger('submit')
    await flushPromises()

    expect(api.adminReply).toHaveBeenCalledTimes(2)
    expect(api.adminReply.mock.calls[0][1].request_key).toBe(
      api.adminReply.mock.calls[1][1].request_key
    )
  })

  it('非管理员角色在管理端界面不渲染编辑器', () => {
    const wrapper = mountComposer({ actorRole: 'user' })
    expect(wrapper.find('[data-testid="ticket-composer"]').exists()).toBe(false)
  })
})
