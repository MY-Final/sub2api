import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  patch: vi.fn()
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    get: mocks.get,
    post: mocks.post,
    put: mocks.put,
    patch: mocks.patch
  }
}))

import {
  addAdminTicketNote,
  adminTicketsAPI,
  changeAdminTicket,
  cleanupAdminTickets,
  createTicket,
  getAdminTicket,
  getAdminTicketAttachment,
  getAdminTicketStorage,
  listAdminTicketAssignees,
  markUserTicketRead,
  replyUserTicket,
  updateAdminTicketStorage,
  userTicketsAPI
} from '@/api/tickets'

describe('ticket API contract', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.get.mockResolvedValue({ data: {} })
    mocks.post.mockResolvedValue({ data: {} })
    mocks.put.mockResolvedValue({ data: {} })
    mocks.patch.mockResolvedValue({ data: {} })
  })

  it('使用 /tickets 路径并过滤空查询参数', async () => {
    await userTicketsAPI.list({
      status: 'pending',
      category: '',
      keyword: '  timeout ',
      page: 2,
      page_size: 20
    })
    expect(mocks.get).toHaveBeenCalledWith('/tickets', {
      params: {
        status: 'pending',
        keyword: 'timeout',
        page: 2,
        page_size: 20
      },
      signal: undefined
    })

    await adminTicketsAPI.list({ unread: true, page: 1, page_size: 30 })
    expect(mocks.get).toHaveBeenLastCalledWith('/admin/tickets', {
      params: { unread: true, page: 1, page_size: 30 },
      signal: undefined
    })
  })

  it('覆盖用户创建、回复、已读与关闭请求', async () => {
    const createInput = {
      title: '标题',
      category: 'api' as const,
      content: '描述',
      request_id: 'req',
      order_number: '',
      model_name: 'gpt',
      occurred_at: 0,
      request_key: 'key-create',
      screenshots: []
    }
    await createTicket(createInput)
    expect(mocks.post).toHaveBeenCalledWith('/tickets', createInput)

    await replyUserTicket(7, {
      content: '补充',
      request_key: 'key-reply',
      screenshots: []
    })
    expect(mocks.post).toHaveBeenCalledWith('/tickets/7/messages', {
      content: '补充',
      request_key: 'key-reply',
      screenshots: []
    })

    await markUserTicketRead(7, 3)
    expect(mocks.post).toHaveBeenCalledWith('/tickets/7/read', { version: 3 })

    await userTicketsAPI.change(7, { status: 'closed', version: 3 })
    expect(mocks.patch).toHaveBeenCalledWith('/tickets/7', {
      version: 3,
      status: 'closed'
    })
  })

  it('覆盖管理端备注、处理人、存储与清理接口', async () => {
    await addAdminTicketNote(9, {
      content: '内部记录',
      request_key: 'note-key',
      screenshots: []
    })
    expect(mocks.post).toHaveBeenCalledWith('/admin/tickets/9/notes', {
      content: '内部记录',
      request_key: 'note-key',
      screenshots: []
    })

    await changeAdminTicket(9, { assignee_id: 4, version: 5 })
    expect(mocks.patch).toHaveBeenCalledWith('/admin/tickets/9', {
      version: 5,
      assignee_id: 4
    })

    await listAdminTicketAssignees()
    expect(mocks.get).toHaveBeenLastCalledWith('/admin/tickets/assignees', {
      signal: undefined
    })

    await getAdminTicketStorage()
    expect(mocks.get).toHaveBeenLastCalledWith('/admin/tickets/storage', {
      signal: undefined
    })

    const update = { ticket_enabled: true, notify_emails: 'ops@example.com' }
    await updateAdminTicketStorage(update)
    expect(mocks.put).toHaveBeenCalledWith('/admin/tickets/storage', update)

    await cleanupAdminTickets(180)
    expect(mocks.post).toHaveBeenCalledWith('/admin/tickets/cleanup', { days: 180 })
  })

  it('读取分页详情与二进制附件', async () => {
    await getAdminTicket(11, 120)
    expect(mocks.get).toHaveBeenCalledWith('/admin/tickets/11', {
      params: { before: 120 },
      signal: undefined
    })

    await userTicketsAPI.get(11)
    expect(mocks.get).toHaveBeenLastCalledWith('/tickets/11', {
      params: {},
      signal: undefined
    })

    await getAdminTicketAttachment(11, 3)
    expect(mocks.get).toHaveBeenLastCalledWith('/admin/tickets/11/attachments/3', {
      responseType: 'blob'
    })
  })
})
