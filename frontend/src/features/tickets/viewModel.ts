import type {
  Ticket,
  TicketActorRole,
  TicketAssignee,
  TicketCategory,
  TicketEvent,
  TicketListParams,
  TicketSenderType,
  TicketStatus,
  TicketStorageUpdateInput,
  TicketStats
} from '@/api/tickets'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'
import {
  TICKET_CATEGORY_LABELS,
  TICKET_CATEGORY_VALUES,
  TICKET_ERROR_MESSAGES,
  TICKET_FOLDER_LABELS,
  TICKET_LIMITS,
  TICKET_SENDER_LABELS,
  TICKET_STATUS_LABELS,
  TICKET_STATUS_VALUES,
  type TicketFilterFolder
} from './constants'

export interface TicketFolderItem {
  value: TicketFilterFolder
  label: string
  count: number
  status?: TicketStatus
}

export interface TicketListQueryInput {
  folder: TicketFilterFolder
  category: TicketCategory | 'all'
  keyword: string
  page: number
  pageSize: number
}

export interface TicketDraftValidationInput {
  title: string
  content: string
  category: string
}

export interface TicketStorageFormValues {
  ticketEnabled: boolean
  notifyEmails: string
  enabled: boolean
  endpoint: string
  bucket: string
  region: string
  retentionDays: number | string
  accessKeyId: string
  secretAccessKey: string
}

export interface TicketStorageValidationResult {
  error: string
  payload: TicketStorageUpdateInput | null
}

export function normalizeTicketRole(role: string | null | undefined): TicketActorRole {
  return role === 'admin' ? 'admin' : 'user'
}

export function canManageTickets(role: string | null | undefined): boolean {
  return normalizeTicketRole(role) === 'admin'
}

export function isTicketStatus(value: string): value is TicketStatus {
  return (TICKET_STATUS_VALUES as string[]).includes(value)
}

export function isTicketCategory(value: string): value is TicketCategory {
  return (TICKET_CATEGORY_VALUES as string[]).includes(value)
}

export function buildTicketFolders(stats: TicketStats | null | undefined): TicketFolderItem[] {
  return [
    { value: 'all', label: TICKET_FOLDER_LABELS.all, count: stats?.all ?? 0 },
    { value: 'unread', label: TICKET_FOLDER_LABELS.unread, count: stats?.unread ?? 0 },
    ...TICKET_STATUS_VALUES.map((status) => ({
      value: status,
      label: TICKET_FOLDER_LABELS[status],
      count: stats?.[status] ?? 0,
      status
    }))
  ]
}

export function buildTicketListParams(input: TicketListQueryInput): TicketListParams {
  const page = Number.isFinite(input.page) && input.page > 0 ? Math.floor(input.page) : 1
  const pageSize = Number.isFinite(input.pageSize)
    ? Math.min(100, Math.max(1, Math.floor(input.pageSize)))
    : 20
  return {
    status: isTicketStatus(input.folder) ? input.folder : undefined,
    unread: input.folder === 'unread' ? true : undefined,
    category: isTicketCategory(input.category) ? input.category : undefined,
    keyword: input.keyword.trim(),
    page,
    page_size: pageSize
  }
}

export function ticketTextLength(value: string): number {
  return Array.from(value).length
}

export function validateTicketDraft(input: TicketDraftValidationInput): string {
  const title = input.title.trim()
  const content = input.content.trim()
  if (!title) return '请填写工单标题。'
  if (ticketTextLength(title) > TICKET_LIMITS.title) {
    return `工单标题不能超过 ${TICKET_LIMITS.title} 个字符。`
  }
  if (!isTicketCategory(input.category)) return '请选择有效的工单分类。'
  if (!content) return '请填写问题描述。'
  if (ticketTextLength(content) > TICKET_LIMITS.content) {
    return `问题描述不能超过 ${TICKET_LIMITS.content} 个字符。`
  }
  return ''
}

export function validateReplyDraft(content: string): string {
  const trimmed = content.trim()
  if (!trimmed) return '请填写回复内容。'
  if (ticketTextLength(trimmed) > TICKET_LIMITS.content) {
    return `回复内容不能超过 ${TICKET_LIMITS.content} 个字符。`
  }
  return ''
}

export function validateTicketStorageValues(
  values: TicketStorageFormValues,
  credentialsConfigured: boolean
): TicketStorageValidationResult {
  const retentionDays = Number(values.retentionDays)
  if (
    !Number.isInteger(retentionDays) ||
    retentionDays < TICKET_LIMITS.retentionMinDays ||
    retentionDays > TICKET_LIMITS.retentionMaxDays
  ) {
    return {
      error: `截图保留天数必须在 ${TICKET_LIMITS.retentionMinDays} 到 ${TICKET_LIMITS.retentionMaxDays} 天之间。`,
      payload: null
    }
  }

  const rawEmails = values.notifyEmails.trim()
  const emailList = rawEmails
    ? rawEmails
        .split(';')
        .map((item) => item.trim())
        .filter(Boolean)
    : []
  if (ticketTextLength(rawEmails) > TICKET_LIMITS.notifyEmailsBytes) {
    return { error: '通知邮箱总长度不能超过 1024 个字符。', payload: null }
  }
  if (emailList.some((email) => !/^[^\s@]+@[^\s@]+$/.test(email))) {
    return { error: '通知邮箱格式无效，请使用分号分隔有效的邮箱地址。', payload: null }
  }

  const endpoint = values.endpoint.trim()
  const bucket = values.bucket.trim()
  const region = values.region.trim() || 'auto'
  const accessKeyId = values.accessKeyId.trim()
  const secretAccessKey = values.secretAccessKey.trim()

  if (endpoint && !/^https:\/\//i.test(endpoint)) {
    return { error: 'R2 端点必须使用 https:// 地址。', payload: null }
  }
  if (Boolean(accessKeyId) !== Boolean(secretAccessKey)) {
    return {
      error: '请同时填写 Access Key ID 和 Secret Access Key，或全部留空保持现有凭据。',
      payload: null
    }
  }
  if (values.enabled) {
    if (!endpoint || !bucket) {
      return { error: '启用截图存储时必须填写 R2 端点和存储桶。', payload: null }
    }
    if (!credentialsConfigured && (!accessKeyId || !secretAccessKey)) {
      return { error: '启用截图存储时必须配置 R2 访问凭据。', payload: null }
    }
  }

  const payload: TicketStorageUpdateInput = {
    ticket_enabled: values.ticketEnabled,
    notify_emails: emailList.join(';'),
    enabled: values.enabled,
    endpoint,
    bucket,
    region,
    retention_days: retentionDays
  }
  if (accessKeyId && secretAccessKey) {
    payload.access_key_id = accessKeyId
    payload.secret_access_key = secretAccessKey
  }
  return { error: '', payload }
}

export function formatTicketTimestamp(timestampSeconds: number, withTime = true): string {
  if (!Number.isFinite(timestampSeconds) || timestampSeconds <= 0) return '—'
  const date = new Date(timestampSeconds * 1000)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  if (!withTime) return `${year}-${month}-${day}`
  const hour = String(date.getHours()).padStart(2, '0')
  const minute = String(date.getMinutes()).padStart(2, '0')
  return `${year}-${month}-${day} ${hour}:${minute}`
}

export function formatTicketByteSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return '0 B'
  if (bytes < 1024) return `${Math.round(bytes)} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

export function ticketStatusLabel(status: TicketStatus | '' | null | undefined): string {
  return status && isTicketStatus(status) ? TICKET_STATUS_LABELS[status] : '未知状态'
}

export function ticketCategoryLabel(category: TicketCategory | string): string {
  return isTicketCategory(category) ? TICKET_CATEGORY_LABELS[category] : category || '其他'
}

export function ticketSenderLabel(senderType: TicketSenderType | null | undefined): string {
  return senderType ? TICKET_SENDER_LABELS[senderType] : TICKET_SENDER_LABELS.user
}

export function describeTicketEvent(event: TicketEvent, assignees: TicketAssignee[] = []): string {
  if (event.action === 'assigned') {
    if (event.assignee_id <= 0) return '处理人已清空'
    const assignee = assignees.find((item) => item.id === event.assignee_id)
    return assignee
      ? `处理人变更为 ${assignee.username} (#${assignee.id})`
      : `处理人变更为 #${event.assignee_id}`
  }
  if (event.action === 'status_changed') {
    return `状态从「${ticketStatusLabel(event.from_status)}」变更为「${ticketStatusLabel(event.to_status)}」`
  }
  return event.action
}

export function previewSenderLabel(ticket: Ticket): string {
  return ticketSenderLabel(ticket.preview_sender_type)
}

export function canUserCloseTicket(ticket: Pick<Ticket, 'status'>): boolean {
  return ticket.status !== 'closed'
}

export function canUserReopenTicket(ticket: Pick<Ticket, 'status'>): boolean {
  return ticket.status === 'resolved' || ticket.status === 'closed'
}

export function userReplyStatusHint(current: TicketStatus): string {
  if (current === 'waiting' || current === 'resolved' || current === 'closed') {
    return '发送回复后，工单将恢复为待处理状态。'
  }
  return ''
}

export function adminReplyStatusHint(current: TicketStatus, resolve: boolean): string {
  if (resolve) return '发送后工单将标记为已解决。'
  if (current === 'pending') return '发送回复后，工单将转为处理中状态。'
  return ''
}

export function isTicketConflictError(error: unknown): boolean {
  if (!error || typeof error !== 'object') return false
  const candidate = error as { status?: number; code?: unknown; reason?: unknown }
  return (
    candidate.status === 409 ||
    candidate.reason === 'TICKET_CONFLICT' ||
    candidate.code === 'TICKET_CONFLICT'
  )
}

export function ticketErrorMessage(error: unknown, fallback = '操作失败，请稍后重试。'): string {
  if (isTicketConflictError(error)) return TICKET_ERROR_MESSAGES.TICKET_CONFLICT
  const code = extractApiErrorCode(error)
  if (code && TICKET_ERROR_MESSAGES[code]) return TICKET_ERROR_MESSAGES[code]
  return extractApiErrorMessage(error, fallback)
}
