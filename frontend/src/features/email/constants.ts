import type { EmailTemplateDetail } from '@/api/admin/email'

export const EMAIL_TEMPLATE_KEYS = [
  'verify',
  'reset',
  'binding',
  'quota',
  'security',
  'ticket',
  'usage',
] as const

export type EmailTemplateKey = (typeof EMAIL_TEMPLATE_KEYS)[number]
export type EmailCenterTab =
  | 'templates'
  | 'notificationTemplates'
  | 'smtp'
  | 'routing'
  | 'resend'
  | 'statistics'
export type EmailPreviewLocale = 'zh' | 'en'

export const EMAIL_LOCALES: Array<{ value: EmailPreviewLocale; label: string }> = [
  { value: 'zh', label: '中文' },
  { value: 'en', label: 'English' },
]

export const EMAIL_TEMPLATE_LABELS: Record<EmailTemplateKey, string> = {
  verify: '邮箱验证',
  reset: '密码重置',
  binding: '邮箱绑定',
  quota: '额度提醒',
  security: '安全提醒',
  ticket: '工单通知',
  usage: '用量报告',
}

export const EMAIL_PURPOSES: Array<{ key: string; label: string; description: string }> = [
  { key: 'verify', label: '邮箱验证', description: '注册、绑定与验证码邮件' },
  { key: 'reset', label: '密码重置', description: '密码重置链接邮件' },
  { key: 'binding', label: '邮箱绑定', description: '邮箱绑定确认邮件' },
  { key: 'security', label: '安全提醒', description: '账号安全设置变更通知' },
  { key: 'quota', label: '额度提醒', description: '余额或额度阈值提醒' },
  { key: 'usage', label: '用量报告', description: '每日用量与分组统计报告' },
  { key: 'ticket', label: '工单通知', description: '工单创建与状态变更通知' },
  { key: 'notification', label: '系统通知', description: '沿用既有通知模板的事件邮件' },
]

export const EMAIL_CENTER_TABS: Array<{ id: EmailCenterTab; label: string }> = [
  { id: 'templates', label: '模板与布局' },
  { id: 'notificationTemplates', label: '通知模板' },
  { id: 'smtp', label: 'SMTP 配置' },
  { id: 'routing', label: '用途分流' },
  { id: 'resend', label: 'Resend 配置' },
  { id: 'statistics', label: '发送统计' },
]

export function emailProviderLabel(provider: string): string {
  if (provider === 'smtp') return 'SMTP'
  if (provider === 'resend') return 'Resend'
  if (provider === '') return '跟随全局'
  return provider
}

export function emailPurposeLabel(purpose: string): string {
  return EMAIL_PURPOSES.find((item) => item.key === purpose)?.label ?? purpose
}

export function emailTemplateLabel(template: EmailTemplateDetail): string {
  const key = template.key as EmailTemplateKey
  return EMAIL_TEMPLATE_LABELS[key] ?? template.label
}
