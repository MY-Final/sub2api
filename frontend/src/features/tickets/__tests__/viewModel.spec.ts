import { describe, expect, it } from 'vitest'
import type { Ticket, TicketEvent, TicketStats } from '@/api/tickets'
import { TICKET_ERROR_MESSAGES } from '../constants'
import {
  buildTicketFolders,
  buildTicketListParams,
  canManageTickets,
  canUserCloseTicket,
  canUserReopenTicket,
  describeTicketEvent,
  isTicketConflictError,
  normalizeTicketRole,
  ticketErrorMessage,
  validateReplyDraft,
  validateTicketDraft,
  validateTicketStorageValues
} from '../viewModel'

const stats: TicketStats = {
  pending: 2,
  processing: 3,
  waiting: 4,
  resolved: 5,
  closed: 6,
  all: 20,
  unread: 7
}

describe('ticket view model', () => {
  it('区分管理员与普通用户两档角色', () => {
    expect(normalizeTicketRole('admin')).toBe('admin')
    expect(normalizeTicketRole('user')).toBe('user')
    expect(normalizeTicketRole('super_admin')).toBe('user')
    expect(normalizeTicketRole(undefined)).toBe('user')
    expect(canManageTickets('admin')).toBe(true)
    expect(canManageTickets('user')).toBe(false)
  })

  it('根据状态文件夹生成统计项', () => {
    const folders = buildTicketFolders(stats)
    expect(folders.map((item) => [item.value, item.count])).toEqual([
      ['all', 20],
      ['unread', 7],
      ['pending', 2],
      ['processing', 3],
      ['waiting', 4],
      ['resolved', 5],
      ['closed', 6]
    ])
    expect(folders.find((item) => item.value === 'pending')?.status).toBe('pending')
  })

  it('构造列表查询参数并限定分页范围', () => {
    expect(
      buildTicketListParams({
        folder: 'unread',
        category: 'api',
        keyword: '  timeout  ',
        page: 2,
        pageSize: 500
      })
    ).toEqual({
      status: undefined,
      unread: true,
      category: 'api',
      keyword: 'timeout',
      page: 2,
      page_size: 100
    })

    expect(
      buildTicketListParams({
        folder: 'pending',
        category: 'all',
        keyword: '',
        page: 0,
        pageSize: 20
      })
    ).toEqual({
      status: 'pending',
      unread: undefined,
      category: undefined,
      keyword: '',
      page: 1,
      page_size: 20
    })
  })

  it('校验创建工单与回复内容', () => {
    expect(validateTicketDraft({ title: '  ', content: 'x', category: 'api' })).toContain('标题')
    expect(validateTicketDraft({ title: 'x'.repeat(161), content: 'x', category: 'api' })).toContain('160')
    expect(validateTicketDraft({ title: 'x', content: 'x', category: 'unknown' })).toContain('分类')
    expect(validateTicketDraft({ title: '标题', content: '现象', category: 'api' })).toBe('')
    expect(validateReplyDraft('   ')).toContain('回复')
    expect(validateReplyDraft('内容')).toBe('')
  })

  it('校验存储设置并在保存时保留未填写的凭据', () => {
    const valid = validateTicketStorageValues(
      {
        ticketEnabled: true,
        notifyEmails: ' ops@example.com ; support@example.com ',
        enabled: true,
        endpoint: ' https://abc123.r2.cloudflarestorage.com ',
        bucket: ' tickets ',
        region: '',
        retentionDays: 30,
        accessKeyId: '',
        secretAccessKey: ''
      },
      true
    )
    expect(valid.error).toBe('')
    expect(valid.payload).toEqual({
      ticket_enabled: true,
      notify_emails: 'ops@example.com;support@example.com',
      enabled: true,
      endpoint: 'https://abc123.r2.cloudflarestorage.com',
      bucket: 'tickets',
      region: 'auto',
      retention_days: 30
    })

    const missingCredentials = validateTicketStorageValues(
      {
        ticketEnabled: true,
        notifyEmails: '',
        enabled: true,
        endpoint: 'https://abc123.r2.cloudflarestorage.com',
        bucket: 'tickets',
        region: 'auto',
        retentionDays: 30,
        accessKeyId: '',
        secretAccessKey: ''
      },
      false
    )
    expect(missingCredentials.payload).toBeNull()
    expect(missingCredentials.error).toContain('凭据')

    const partialCredentials = validateTicketStorageValues(
      {
        ticketEnabled: true,
        notifyEmails: '',
        enabled: false,
        endpoint: '',
        bucket: '',
        region: 'auto',
        retentionDays: 30,
        accessKeyId: 'key',
        secretAccessKey: ''
      },
      false
    )
    expect(partialCredentials.payload).toBeNull()
    expect(partialCredentials.error).toContain('同时填写')

    expect(
      validateTicketStorageValues(
        {
          ticketEnabled: false,
          notifyEmails: 'bad-email',
          enabled: false,
          endpoint: '',
          bucket: '',
          region: 'auto',
          retentionDays: 30,
          accessKeyId: '',
          secretAccessKey: ''
        },
        false
      ).error
    ).toContain('邮箱')

    expect(
      validateTicketStorageValues(
        {
          ticketEnabled: false,
          notifyEmails: '',
          enabled: false,
          endpoint: '',
          bucket: '',
          region: 'auto',
          retentionDays: 366,
          accessKeyId: '',
          secretAccessKey: ''
        },
        false
      ).error
    ).toContain('保留天数')
  })

  it('识别版本冲突并映射后端错误原因', () => {
    expect(isTicketConflictError({ status: 409 })).toBe(true)
    expect(isTicketConflictError({ status: 400, reason: 'TICKET_CONFLICT' })).toBe(true)
    expect(isTicketConflictError({ status: 500 })).toBe(false)
    expect(ticketErrorMessage({ status: 409 })).toBe(TICKET_ERROR_MESSAGES.TICKET_CONFLICT)
    expect(ticketErrorMessage({ status: 400, reason: 'TICKET_LIMIT_REACHED' })).toBe(
      TICKET_ERROR_MESSAGES.TICKET_LIMIT_REACHED
    )
    expect(ticketErrorMessage({ status: 503, reason: 'TICKET_STORAGE_UNAVAILABLE' })).toBe(
      TICKET_ERROR_MESSAGES.TICKET_STORAGE_UNAVAILABLE
    )
  })

  it('描述状态事件与用户关闭状态规则', () => {
    const event: TicketEvent = {
      id: 1,
      actor_id: 2,
      action: 'status_changed',
      from_status: 'pending',
      to_status: 'processing',
      assignee_id: 0,
      created_at: 1
    }
    expect(describeTicketEvent(event)).toBe('状态从「待处理」变更为「处理中」')
    expect(describeTicketEvent({ ...event, action: 'assigned', assignee_id: 9 }, [
      { id: 9, username: 'alice' }
    ])).toBe('处理人变更为 alice (#9)')

    const base = { status: 'pending' } as Ticket
    expect(canUserCloseTicket(base)).toBe(true)
    expect(canUserReopenTicket(base)).toBe(false)
    expect(canUserCloseTicket({ status: 'closed' } as Ticket)).toBe(false)
    expect(canUserReopenTicket({ status: 'resolved' } as Ticket)).toBe(true)
    expect(canUserReopenTicket({ status: 'closed' } as Ticket)).toBe(true)
  })
})
