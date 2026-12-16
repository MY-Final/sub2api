import type {
  EmailTemplateDetail,
  EmailTemplatePreviewRequest,
} from '@/api/admin/email'

export interface TemplateDraft {
  subject: string
  body: string
}

export interface TextSelection {
  start: number
  end: number
}

export const PREVIEW_DEBOUNCE_MS = 300

export function insertTemplateVariable(
  value: string,
  variableName: string,
  selection?: TextSelection
): { value: string; cursor: number } {
  const token = `{{.${variableName}}}`
  const start = clampSelection(selection?.start ?? value.length, value.length)
  const end = clampSelection(selection?.end ?? start, value.length)
  const effectiveStart = Math.min(start, end)
  const effectiveEnd = Math.max(start, end)
  const nextValue = value.slice(0, effectiveStart) + token + value.slice(effectiveEnd)
  return { value: nextValue, cursor: effectiveStart + token.length }
}

function clampSelection(value: number, max: number): number {
  if (!Number.isFinite(value) || value < 0) return 0
  return Math.min(Math.trunc(value), max)
}

export function templateDefaultDraft(
  template: EmailTemplateDetail,
  locale: string
): TemplateDraft {
  const content = template.defaults[locale] ?? template.defaults.en ?? template.defaults.zh
  return {
    subject: content?.subject ?? '',
    body: content?.body ?? '',
  }
}

export function initialTemplateDraft(
  template: EmailTemplateDetail,
  locale: string
): TemplateDraft {
  if (template.is_custom) {
    return {
      subject: template.custom_subject,
      body: template.custom_body,
    }
  }
  return templateDefaultDraft(template, locale)
}

export function buildPreviewRequest(
  draft: TemplateDraft,
  locale: string,
  brand?: string,
  footer?: string
): EmailTemplatePreviewRequest {
  const payload: EmailTemplatePreviewRequest = {
    locale,
    subject: draft.subject,
    body: draft.body,
  }
  if (brand !== undefined) payload.brand = brand
  if (footer !== undefined) payload.footer = footer
  return payload
}

export function quotaUsagePercent(used: number, quota: number): number {
  if (!Number.isFinite(used) || !Number.isFinite(quota) || quota <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((used / quota) * 100)))
}

export function formatQuotaLimit(quota: number): string {
  if (!Number.isFinite(quota) || quota <= 0) return '未设置上限'
  return String(quota)
}

export function extractEmailErrorMessage(error: unknown, fallback = '操作失败'): string {
  if (error && typeof error === 'object' && 'message' in error) {
    const message = (error as { message?: unknown }).message
    if (typeof message === 'string' && message.trim()) return message
  }
  if (error instanceof Error && error.message.trim()) return error.message
  if (typeof error === 'string' && error.trim()) return error
  return fallback
}
