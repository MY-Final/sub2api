import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  Ticket,
  TicketChangeInput,
  TicketDetail,
  TicketStatus
} from '@/api/tickets'
import TicketDetailPanel from '../components/TicketDetailPanel.vue'

const api = vi.hoisted(() => ({
  adminGet: vi.fn(),
  adminMarkRead: vi.fn(),
  adminChange: vi.fn(),
  adminReply: vi.fn(),
  adminNote: vi.fn(),
  adminAttachment: vi.fn(),
  userGet: vi.fn(),
  userMarkRead: vi.fn(),
  userChange: vi.fn(),
  userReply: vi.fn(),
  userAttachment: vi.fn()
}))

vi.mock('@/api/tickets', () => ({
  adminTicketsAPI: {
    get: api.adminGet,
    markRead: api.adminMarkRead,
    change: api.adminChange,
    reply: api.adminReply,
    addNote: api.adminNote,
    getAttachment: api.adminAttachment
  },
  userTicketsAPI: {
    get: api.userGet,
    markRead: api.userMarkRead,
    change: api.userChange,
    reply: api.userReply,
    getAttachment: api.userAttachment
  }
}))

function ticket(overrides: Partial<Ticket> = {}): Ticket {
  return {
    id: 5,
    user_id: 7,
    title: '扣费异常',
    category: 'payment',
    request_id: '',
    order_number: 'ORDER-100',
    model_name: '',
    occurred_at: 1700000500,
    status: 'pending',
    assignee_id: 0,
    version: 2,
    closed_at: 0,
    created_at: 1700000000,
    updated_at: 1700000100,
    unread: true,
    user_name: 'alice',
    assignee_name: '',
    ...overrides
  }
}

function detail(item = ticket()): TicketDetail {
  return {
    ticket: item,
    requester: { id: 7, username: 'alice', email: 'alice@example.com' },
    messages: [
      {
        id: 1,
        sender_id: 7,
        sender_type: 'user',
        sender_name: 'alice',
        content: '订单已支付但额度未到账',
        attachments: [],
        created_at: 1700000000
      },
      {
        id: 2,
        sender_id: 9,
        sender_type: 'admin',
        sender_name: 'support',
        content: '正在核对订单',
        attachments: [],
        created_at: 1700000100
      }
    ],
    events: [
      {
        id: 1,
        actor_id: 9,
        action: 'status_changed',
        from_status: 'pending',
        to_status: 'processing',
        assignee_id: 0,
        created_at: 1700000100
      }
    ],
    has_more: false
  }
}

function mountPanel(overrides: Record<string, unknown> = {}) {
  return mount(TicketDetailPanel, {
    props: {
      ticketId: 5,
      scope: 'admin' as const,
      actorRole: 'admin' as const,
      assignees: [{ id: 9, username: 'support' }],
      showBack: true,
      ...overrides
    },
    global: {
      stubs: {
        teleport: true
      }
    }
  })
}

describe('TicketDetailPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.adminMarkRead.mockResolvedValue({ message: 'ok' })
    api.userMarkRead.mockResolvedValue({ message: 'ok' })
  })

  it('加载管理员详情、标记已读并更新状态与处理人', async () => {
    let state = ticket()
    api.adminGet.mockImplementation(async () => detail({ ...state }))
    api.adminChange.mockImplementation(async (_id: number, input: TicketChangeInput) => {
      const { version: _version, ...fields } = input
      state = { ...state, ...fields, version: state.version + 1 }
      return { ...state }
    })

    const wrapper = mountPanel()
    await flushPromises()

    expect(api.adminGet).toHaveBeenCalledWith(5, 0)
    expect(api.adminMarkRead).toHaveBeenCalledWith(5, 2)
    expect(wrapper.text()).toContain('#5 · 扣费异常')
    expect(wrapper.text()).toContain('alice@example.com')
    expect(wrapper.text()).toContain('ORDER-100')
    expect(wrapper.find('[data-testid="ticket-admin-controls"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid="ticket-message"]')).toHaveLength(2)

    await wrapper.get('#ticket-status-select').setValue('processing')
    await flushPromises()
    expect(api.adminChange).toHaveBeenCalledWith(5, {
      status: 'processing',
      version: 2
    })
    expect(wrapper.get('[data-testid="ticket-status-badge"]').text()).toContain('处理中')

    await wrapper.get('#ticket-assignee-select').setValue('9')
    await flushPromises()
    expect(api.adminChange).toHaveBeenCalledWith(5, {
      assignee_id: 9,
      version: 3
    })
  })

  it('状态变更遇到 409 时展示刷新提示并可重新加载', async () => {
    api.adminGet.mockResolvedValue(detail())
    api.adminChange.mockRejectedValueOnce({ status: 409, reason: 'TICKET_CONFLICT' })
    const wrapper = mountPanel()
    await flushPromises()
    api.adminGet.mockClear()

    await wrapper.get('#ticket-status-select').setValue('resolved')
    await flushPromises()

    const banner = wrapper.get('[data-testid="ticket-conflict-banner"]')
    expect(banner.text()).toContain('请刷新')
    await banner.get('button').trigger('click')
    await flushPromises()
    expect(api.adminGet).toHaveBeenCalledWith(5, 0)
    expect(wrapper.find('[data-testid="ticket-conflict-banner"]').exists()).toBe(false)
  })

  it('用户可以关闭并重新打开工单，且不显示管理操作', async () => {
    let state = ticket({ status: 'pending', unread: false })
    api.userGet.mockImplementation(async () => detail({ ...state }))
    api.userChange.mockImplementation(async (_id: number, input: TicketChangeInput) => {
      const { version: _version, ...fields } = input
      state = {
        ...state,
        ...fields,
        status: (fields.status ?? state.status) as TicketStatus,
        version: state.version + 1
      }
      return { ...state }
    })
    const wrapper = mountPanel({ scope: 'user', actorRole: 'user', assignees: [] })
    await flushPromises()

    expect(wrapper.find('[data-testid="ticket-admin-controls"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('alice@example.com')

    await wrapper.get('[data-testid="ticket-user-close"]').trigger('click')
    await wrapper.get('[data-testid="ticket-confirm-close"]').trigger('click')
    await flushPromises()
    expect(api.userChange).toHaveBeenCalledWith(5, { status: 'closed', version: 2 })
    expect(wrapper.find('[data-testid="ticket-user-reopen"]').exists()).toBe(true)

    await wrapper.get('[data-testid="ticket-user-reopen"]').trigger('click')
    await flushPromises()
    expect(api.userChange).toHaveBeenCalledWith(5, { status: 'pending', version: 3 })
  })

  it('历史消息按钮按首条消息编号加载更早记录', async () => {
    const firstPage = { ...detail(), has_more: true }
    api.adminGet.mockResolvedValueOnce(firstPage).mockResolvedValueOnce({
      ...detail(),
      has_more: false
    })
    const wrapper = mountPanel()
    await flushPromises()

    await wrapper.get('[data-testid="ticket-load-older"]').trigger('click')
    await flushPromises()
    expect(api.adminGet).toHaveBeenLastCalledWith(5, 1)
    expect(wrapper.find('[data-testid="ticket-load-latest"]').exists()).toBe(true)
  })
})
