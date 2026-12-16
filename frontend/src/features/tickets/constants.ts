import type { TicketCategory, TicketSenderType, TicketStatus } from '@/api/tickets'

export const TICKET_STATUS_VALUES: TicketStatus[] = [
  'pending',
  'processing',
  'waiting',
  'resolved',
  'closed'
]

export const TICKET_STATUS_LABELS: Record<TicketStatus, string> = {
  pending: '待处理',
  processing: '处理中',
  waiting: '等待用户回复',
  resolved: '已解决',
  closed: '已关闭'
}

export const TICKET_STATUS_CLASSES: Record<TicketStatus, string> = {
  pending: 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/70 dark:bg-amber-950/30 dark:text-amber-300',
  processing: 'border-primary-200 bg-primary-50 text-primary-700 dark:border-primary-900/70 dark:bg-primary-950/30 dark:text-primary-300',
  waiting: 'border-violet-200 bg-violet-50 text-violet-700 dark:border-violet-900/70 dark:bg-violet-950/30 dark:text-violet-300',
  resolved: 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/70 dark:bg-emerald-950/30 dark:text-emerald-300',
  closed: 'border-gray-200 bg-gray-100 text-gray-600 dark:border-dark-600 dark:bg-dark-700 dark:text-dark-300'
}

export const TICKET_CATEGORY_VALUES: TicketCategory[] = [
  'api',
  'payment',
  'account',
  'suggestion',
  'other'
]

export const TICKET_CATEGORY_LABELS: Record<TicketCategory, string> = {
  api: 'API 请求',
  payment: '支付与订单',
  account: '账号',
  suggestion: '功能建议',
  other: '其他'
}

export const TICKET_SENDER_LABELS: Record<TicketSenderType, string> = {
  user: '用户',
  admin: '客服',
  note: '内部备注'
}

export const TICKET_ERROR_MESSAGES: Record<string, string> = {
  TICKET_INVALID: '工单内容无效，请检查填写内容和截图。',
  TICKET_LIMIT_REACHED: '已打开的工单达到上限（10 个），请先处理已有工单。',
  TICKET_ASSIGNEE_INVALID: '处理人必须是启用中的管理员。',
  TICKET_STORAGE_INVALID: '对象存储配置无效，请检查端点、存储桶、区域与凭据。',
  TICKET_STORAGE_LOCKED: '仍有待删除的截图对象，暂时无法修改存储端点或存储桶。',
  TICKET_NOTIFY_EMAILS_INVALID: '通知邮箱格式无效，请使用分号分隔有效的邮箱地址。',
  TICKET_CLEANUP_DAYS_INVALID: '归档清理天数必须在 30 到 3650 天之间。',
  ADMIN_ACCESS_REQUIRED: '需要管理员权限。',
  TICKET_DISABLED: '工单提交功能已关闭。',
  TICKET_IMAGES_DISABLED: '截图上传功能已关闭，请移除截图后重试。',
  TICKET_FORBIDDEN: '没有执行该工单操作的权限。',
  TICKET_NOT_FOUND: '工单不存在或无权访问。',
  TICKET_CONFLICT: '工单内容已发生变化，请刷新后重试。',
  TICKET_IMAGE_EXPIRED: '该截图已过期。',
  TICKET_STORAGE_UNAVAILABLE: '对象存储服务暂时不可用。'
}

export const TICKET_LIMITS = {
  title: 160,
  content: 20000,
  relatedField: 128,
  keyword: 160,
  maxScreenshots: 3,
  maxScreenshotBytes: 5 * 1024 * 1024,
  retentionMinDays: 1,
  retentionMaxDays: 365,
  cleanupMinDays: 30,
  cleanupMaxDays: 3650,
  notifyEmailsBytes: 1024
} as const

export type TicketFilterFolder = 'all' | 'unread' | TicketStatus

export const TICKET_FOLDER_LABELS: Record<TicketFilterFolder, string> = {
  all: '全部工单',
  unread: '未读',
  pending: TICKET_STATUS_LABELS.pending,
  processing: TICKET_STATUS_LABELS.processing,
  waiting: TICKET_STATUS_LABELS.waiting,
  resolved: TICKET_STATUS_LABELS.resolved,
  closed: TICKET_STATUS_LABELS.closed
}
