import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Ticket, TicketDetail, TicketStats } from '@/api/tickets'
import TicketInbox from '../components/TicketInbox.vue'

const api = vi.hoisted(() => ({
  list: vi.fn(),
  stats: vi.fn(),
  listAssignees: vi.fn(),
  get: vi.fn(),
  markRead: vi.fn(),
  change: vi.fn(),
  reply: vi.fn(),
  addNote: vi.fn(),
  getAttachment: vi.fn(),
  getStorage: vi.fn(),
  updateStorage: vi.fn(),
  cleanup: vi.fn()
}))

vi.mock('@/api/tickets', () => ({
  adminTicketsAPI: {
    list: api.list,
    stats: api.stats,
    listAssignees: api.listAssignees,
    get: api.get,
    markRead: api.markRead,
    change: api.change,
    reply: api.reply,
    addNote: api.addNote,
    getAttachment: api.getAttachment,
    getStorage: api.getStorage,
    updateStorage: api.updateStorage,
    cleanup: api.cleanup
  },
  userTicketsAPI: {}
}))

const statsFixture: TicketStats = {
  pending: 3,
  processing: 2,
  waiting: 1,
  resolved: 4,
  closed: 5,
  all: 15,
  unread: 2
}

function ticket(overrides: Partial<Ticket> = {}): Ticket {
  return {
    id: 42,
    user_id: 7,
    title: '请求持续超时',
    category: 'api',
    request_id: 'req-1',
    order_number: '',
    model_name: 'gpt-5',
    occurred_at: 0,
    status: 'pending',
    assignee_id: 0,
    version: 2,
    closed_at: 0,
    created_at: 1700000000,
    updated_at: 1700000100,
    unread: true,
    user_name: 'alice',
    assignee_name: '',
    preview: '已收到反馈，正在排查',
    preview_sender_type: 'admin',
    ...overrides
  }
}

function detailFixture(item = ticket()): TicketDetail {
  return {
    ticket: item,
    requester: { id: 7, username: 'alice', email: 'alice@example.com' },
    messages: [
      {
        id: 1,
        sender_id: 7,
        sender_type: 'user',
        sender_name: 'alice',
        content: '请求一直超时',
        attachments: [],
        created_at: 1700000000
      }
    ],
    events: [],
    has_more: false
  }
}

const dialogStub = (name: string) => ({
  name,
  props: ['show'],
  template: `<div data-testid="${name}-stub" :data-show="String(show)" />`
})

function mountInbox(role: 'admin' | 'user' = 'admin') {
  return mount(TicketInbox, {
    props: { role },
    global: {
      stubs: {
        TicketStorageSettingsDialog: dialogStub('TicketStorageSettingsDialog'),
        TicketCleanupDialog: dialogStub('TicketCleanupDialog')
      }
    }
  })
}

describe('TicketInbox', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.stats.mockResolvedValue(statsFixture)
    api.list.mockResolvedValue({
      items: [
        ticket(),
        ticket({
          id: 43,
          title: '订单未到账',
          category: 'payment',
          unread: false,
          preview: '已核实订单号',
          preview_sender_type: 'note',
          user_name: 'bob',
          user_id: 8
        })
      ],
      total: 2,
      page: 1,
      page_size: 20,
      pages: 1
    })
    api.listAssignees.mockResolvedValue([{ id: 9, username: 'support' }])
    api.get.mockResolvedValue(detailFixture())
    api.markRead.mockResolvedValue({ message: 'ok' })
    api.getStorage.mockResolvedValue({
      ticket_enabled: true,
      notify_emails: '',
      enabled: false,
      endpoint: '',
      bucket: '',
      region: 'auto',
      retention_days: 30,
      credentials_configured: false
    })
  })

  it('展示状态文件夹、筛选列表摘要与管理端详情', async () => {
    const wrapper = mountInbox('admin')
    await flushPromises()

    expect(api.list).toHaveBeenCalledWith({
      status: 'pending',
      unread: undefined,
      category: undefined,
      keyword: '',
      page: 1,
      page_size: 20
    })
    expect(wrapper.get('[data-testid="ticket-folder-pending"]').text()).toContain('3')
    expect(wrapper.get('[data-testid="ticket-folder-unread"]').text()).toContain('2')

    const firstItem = wrapper.get('[data-testid="ticket-item-42"]')
    expect(firstItem.text()).toContain('请求持续超时')
    expect(firstItem.text()).toContain('alice (#7)')
    expect(firstItem.text()).toContain('客服：')
    expect(firstItem.text()).toContain('已收到反馈')
    expect(firstItem.text()).toContain('未读')
    expect(wrapper.get('[data-testid="ticket-item-43"]').text()).toContain('内部备注：')

    await wrapper.get('[data-testid="ticket-item-42"]').trigger('click')
    await flushPromises()

    expect(api.get).toHaveBeenCalledWith(42, 0)
    expect(api.markRead).toHaveBeenCalledWith(42, 2)
    expect(wrapper.get('[data-testid="ticket-detail-panel"]').text()).toContain('#42 · 请求持续超时')
    expect(wrapper.get('[data-testid="ticket-detail-panel"]').text()).toContain('alice@example.com')
    expect(wrapper.find('[data-testid="ticket-admin-controls"]').exists()).toBe(true)

    await wrapper.get('[data-testid="ticket-detail-panel"] [aria-label="返回工单列表"]').trigger('click')
    expect(wrapper.find('[data-testid="ticket-detail-placeholder"]').exists()).toBe(true)
  })

  it('切换未读文件夹并执行关键词与分类筛选', async () => {
    const wrapper = mountInbox('admin')
    await flushPromises()
    api.list.mockClear()

    await wrapper.get('[data-testid="ticket-folder-unread"]').trigger('click')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith(
      expect.objectContaining({ status: undefined, unread: true, page: 1 })
    )

    api.list.mockClear()
    await wrapper.get('[data-testid="ticket-search-input"]').setValue('  超时 ')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith(
      expect.objectContaining({ keyword: '超时', page: 1, unread: true })
    )

    api.list.mockClear()
    await wrapper.get('[data-testid="ticket-category-filter"]').setValue('payment')
    await flushPromises()
    expect(api.list).toHaveBeenLastCalledWith(
      expect.objectContaining({ category: 'payment', keyword: '超时', page: 1 })
    )
  })

  it('管理员可以打开存储设置与归档清理对话框', async () => {
    const wrapper = mountInbox('admin')
    await flushPromises()
    expect(wrapper.find('[data-testid="ticket-open-storage"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ticket-open-cleanup"]').exists()).toBe(true)

    await wrapper.get('[data-testid="ticket-open-storage"]').trigger('click')
    expect(
      wrapper.get('[data-testid="TicketStorageSettingsDialog-stub"]').attributes('data-show')
    ).toBe('true')

    await wrapper.get('[data-testid="ticket-open-cleanup"]').trigger('click')
    expect(
      wrapper.get('[data-testid="TicketCleanupDialog-stub"]').attributes('data-show')
    ).toBe('true')
  })

  it('非管理员角色不请求管理端接口并展示权限提示', async () => {
    const wrapper = mountInbox('user')
    await flushPromises()

    expect(wrapper.find('[data-testid="ticket-admin-required"]').exists()).toBe(true)
    expect(api.stats).not.toHaveBeenCalled()
    expect(api.list).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="ticket-open-storage"]').exists()).toBe(false)
  })
})
