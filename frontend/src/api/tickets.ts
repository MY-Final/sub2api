import { apiClient } from './client'

export type TicketStatus =
  | 'pending'
  | 'processing'
  | 'waiting'
  | 'resolved'
  | 'closed'

export type TicketCategory = 'api' | 'payment' | 'account' | 'suggestion' | 'other'
export type TicketSenderType = 'user' | 'admin' | 'note'
export type TicketActorRole = 'admin' | 'user'

export interface Ticket {
  id: number
  user_id: number
  title: string
  category: TicketCategory
  request_id: string
  order_number: string
  model_name: string
  occurred_at: number
  status: TicketStatus
  assignee_id: number
  version: number
  closed_at: number
  created_at: number
  updated_at: number
  unread: boolean
  user_name?: string
  assignee_name?: string
  preview?: string
  preview_sender_type?: TicketSenderType
}

export interface TicketStats {
  pending: number
  processing: number
  waiting: number
  resolved: number
  closed: number
  all: number
  unread: number
}

export interface TicketAttachment {
  id: number
  name: string
  content_type: string
  size: number
  expires_at: number
}

export interface TicketMessage {
  id: number
  sender_id: number
  sender_type: TicketSenderType
  sender_name?: string
  content: string
  attachments: TicketAttachment[]
  created_at: number
}

export interface TicketEvent {
  id: number
  actor_id: number
  action: string
  from_status: TicketStatus | ''
  to_status: TicketStatus | ''
  assignee_id: number
  created_at: number
}

export interface TicketRequester {
  id: number
  username: string
  email: string
}

export interface TicketAssignee {
  id: number
  username: string
}

export interface TicketDetail {
  ticket: Ticket
  requester?: TicketRequester
  messages: TicketMessage[]
  events: TicketEvent[]
  has_more: boolean
}

export interface TicketPage {
  items: Ticket[]
  total: number
  page: number
  page_size: number
  pages: number
}

export interface TicketListParams {
  status?: TicketStatus | ''
  category?: TicketCategory | ''
  keyword?: string
  unread?: boolean
  user_id?: number
  page?: number
  page_size?: number
}

export interface TicketScreenshot {
  name: string
  data: string
}

export interface TicketCreateInput {
  title: string
  category: TicketCategory
  content: string
  request_id: string
  order_number: string
  model_name: string
  occurred_at: number
  request_key: string
  screenshots: TicketScreenshot[]
}

export interface TicketReplyInput {
  content: string
  request_key: string
  screenshots?: TicketScreenshot[]
  resolve?: boolean
}

export interface TicketChangeInput {
  status?: TicketStatus
  assignee_id?: number
  version: number
}

export interface TicketReplyResult {
  id: number
  ticket_version: number
  ticket_status: TicketStatus
}

export interface TicketUnreadCount {
  count: number
}

export interface TicketStorageSettings {
  ticket_enabled: boolean
  notify_emails: string
  enabled: boolean
  endpoint: string
  bucket: string
  region: string
  retention_days: number
  credentials_configured: boolean
}

export interface TicketStorageUpdateInput {
  ticket_enabled?: boolean
  notify_emails?: string
  enabled?: boolean
  endpoint?: string
  bucket?: string
  region?: string
  access_key_id?: string
  secret_access_key?: string
  retention_days?: number
}

export interface TicketCleanupResult {
  deleted: number
}

type QueryValue = string | number | boolean

interface RequestOptions {
  signal?: AbortSignal
}

function compactParams(values: Record<string, QueryValue | undefined>): Record<string, QueryValue> {
  const params: Record<string, QueryValue> = {}
  for (const [key, value] of Object.entries(values)) {
    if (value === undefined || value === '') continue
    params[key] = value
  }
  return params
}

async function listTickets(
  basePath: string,
  input: TicketListParams,
  options?: RequestOptions
): Promise<TicketPage> {
  const { data } = await apiClient.get<TicketPage>(`${basePath}/tickets`, {
    params: compactParams({
      status: input.status,
      category: input.category,
      keyword: input.keyword?.trim(),
      unread: input.unread || undefined,
      user_id: input.user_id,
      page: input.page,
      page_size: input.page_size
    }),
    signal: options?.signal
  })
  return data
}

async function getTicketStats(basePath: string, options?: RequestOptions): Promise<TicketStats> {
  const { data } = await apiClient.get<TicketStats>(`${basePath}/tickets/stats`, {
    signal: options?.signal
  })
  return data
}

async function getTicketUnread(
  basePath: string,
  options?: RequestOptions
): Promise<TicketUnreadCount> {
  const { data } = await apiClient.get<TicketUnreadCount>(`${basePath}/tickets/unread`, {
    signal: options?.signal
  })
  return data
}

async function getTicket(
  basePath: string,
  ticketId: number,
  before = 0,
  options?: RequestOptions
): Promise<TicketDetail> {
  const { data } = await apiClient.get<TicketDetail>(`${basePath}/tickets/${ticketId}`, {
    params: compactParams({ before: before > 0 ? before : undefined }),
    signal: options?.signal
  })
  return data
}

async function getTicketAttachment(
  basePath: string,
  ticketId: number,
  attachmentId: number
): Promise<Blob> {
  const { data } = await apiClient.get<Blob>(
    `${basePath}/tickets/${ticketId}/attachments/${attachmentId}`,
    { responseType: 'blob' }
  )
  return data
}

async function replyTicket(
  basePath: string,
  ticketId: number,
  input: TicketReplyInput
): Promise<TicketReplyResult> {
  const { data } = await apiClient.post<TicketReplyResult>(
    `${basePath}/tickets/${ticketId}/messages`,
    input
  )
  return data
}

async function markTicketRead(
  basePath: string,
  ticketId: number,
  version: number
): Promise<{ message: string }> {
  const { data } = await apiClient.post<{ message: string }>(
    `${basePath}/tickets/${ticketId}/read`,
    { version }
  )
  return data
}

async function changeTicket(
  basePath: string,
  ticketId: number,
  input: TicketChangeInput
): Promise<Ticket> {
  const body: Record<string, QueryValue> = { version: input.version }
  if (input.status !== undefined) body.status = input.status
  if (input.assignee_id !== undefined) body.assignee_id = input.assignee_id
  const { data } = await apiClient.patch<Ticket>(`${basePath}/tickets/${ticketId}`, body)
  return data
}

export async function listUserTickets(
  input: TicketListParams = {},
  options?: RequestOptions
): Promise<TicketPage> {
  return listTickets('', input, options)
}

export async function getUserTicketStats(options?: RequestOptions): Promise<TicketStats> {
  return getTicketStats('', options)
}

export async function getUserTicketUnread(options?: RequestOptions): Promise<TicketUnreadCount> {
  return getTicketUnread('', options)
}

export async function createTicket(input: TicketCreateInput): Promise<{ id: number }> {
  const { data } = await apiClient.post<{ id: number }>('/tickets', input)
  return data
}

export async function getUserTicket(
  ticketId: number,
  before = 0,
  options?: RequestOptions
): Promise<TicketDetail> {
  return getTicket('', ticketId, before, options)
}

export async function getUserTicketAttachment(
  ticketId: number,
  attachmentId: number
): Promise<Blob> {
  return getTicketAttachment('', ticketId, attachmentId)
}

export async function replyUserTicket(
  ticketId: number,
  input: TicketReplyInput
): Promise<TicketReplyResult> {
  return replyTicket('', ticketId, input)
}

export async function markUserTicketRead(
  ticketId: number,
  version: number
): Promise<{ message: string }> {
  return markTicketRead('', ticketId, version)
}

export async function changeUserTicket(
  ticketId: number,
  input: TicketChangeInput
): Promise<Ticket> {
  return changeTicket('', ticketId, input)
}

export async function listAdminTickets(
  input: TicketListParams = {},
  options?: RequestOptions
): Promise<TicketPage> {
  return listTickets('/admin', input, options)
}

export async function getAdminTicketStats(options?: RequestOptions): Promise<TicketStats> {
  return getTicketStats('/admin', options)
}

export async function getAdminTicketUnread(options?: RequestOptions): Promise<TicketUnreadCount> {
  return getTicketUnread('/admin', options)
}

export async function getAdminTicket(
  ticketId: number,
  before = 0,
  options?: RequestOptions
): Promise<TicketDetail> {
  return getTicket('/admin', ticketId, before, options)
}

export async function getAdminTicketAttachment(
  ticketId: number,
  attachmentId: number
): Promise<Blob> {
  return getTicketAttachment('/admin', ticketId, attachmentId)
}

export async function replyAdminTicket(
  ticketId: number,
  input: TicketReplyInput
): Promise<TicketReplyResult> {
  return replyTicket('/admin', ticketId, input)
}

export async function addAdminTicketNote(
  ticketId: number,
  input: TicketReplyInput
): Promise<TicketReplyResult> {
  const { data } = await apiClient.post<TicketReplyResult>(
    `/admin/tickets/${ticketId}/notes`,
    input
  )
  return data
}

export async function markAdminTicketRead(
  ticketId: number,
  version: number
): Promise<{ message: string }> {
  return markTicketRead('/admin', ticketId, version)
}

export async function changeAdminTicket(
  ticketId: number,
  input: TicketChangeInput
): Promise<Ticket> {
  return changeTicket('/admin', ticketId, input)
}

export async function listAdminTicketAssignees(
  options?: RequestOptions
): Promise<TicketAssignee[]> {
  const { data } = await apiClient.get<TicketAssignee[]>('/admin/tickets/assignees', {
    signal: options?.signal
  })
  return data
}

export async function getAdminTicketStorage(options?: RequestOptions): Promise<TicketStorageSettings> {
  const { data } = await apiClient.get<TicketStorageSettings>('/admin/tickets/storage', {
    signal: options?.signal
  })
  return data
}

export async function updateAdminTicketStorage(
  input: TicketStorageUpdateInput
): Promise<TicketStorageSettings> {
  const { data } = await apiClient.put<TicketStorageSettings>(
    '/admin/tickets/storage',
    input
  )
  return data
}

export async function cleanupAdminTickets(days: number): Promise<TicketCleanupResult> {
  const { data } = await apiClient.post<TicketCleanupResult>('/admin/tickets/cleanup', {
    days
  })
  return data
}

export const userTicketsAPI = {
  list: listUserTickets,
  stats: getUserTicketStats,
  unread: getUserTicketUnread,
  create: createTicket,
  get: getUserTicket,
  getAttachment: getUserTicketAttachment,
  reply: replyUserTicket,
  markRead: markUserTicketRead,
  change: changeUserTicket
}

export const adminTicketsAPI = {
  list: listAdminTickets,
  stats: getAdminTicketStats,
  unread: getAdminTicketUnread,
  get: getAdminTicket,
  getAttachment: getAdminTicketAttachment,
  reply: replyAdminTicket,
  addNote: addAdminTicketNote,
  markRead: markAdminTicketRead,
  change: changeAdminTicket,
  listAssignees: listAdminTicketAssignees,
  getStorage: getAdminTicketStorage,
  updateStorage: updateAdminTicketStorage,
  cleanup: cleanupAdminTickets
}

export const ticketsAPI = userTicketsAPI

export default ticketsAPI
