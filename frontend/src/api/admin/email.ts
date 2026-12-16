import { apiClient } from '../client'

export interface EmailTemplateContent {
  subject: string
  body: string
}

export interface EmailTemplateVariable {
  name: string
  sample?: string
  trusted_html?: boolean
}

export interface EmailTemplateDetail {
  key: string
  label: string
  description: string
  defaults: Record<string, EmailTemplateContent>
  variables: EmailTemplateVariable[]
  custom_subject: string
  custom_body: string
  is_custom: boolean
}

export interface EmailTemplateListResponse {
  items: EmailTemplateDetail[]
  locales: string[]
}

export interface EmailTemplatePreviewRequest {
  locale: string
  subject: string
  body: string
  brand?: string
  footer?: string
  variables?: Record<string, string>
  trusted_html?: Record<string, string>
}

export interface EmailTemplatePreview {
  subject: string
  html: string
}

export interface EmailLayout {
  brand: string
  footer: string
}

export interface EmailPurposeRouting {
  global: 'smtp' | 'resend'
  purposes: Record<string, 'smtp' | 'resend' | ''>
}

export interface ResendConfigView {
  api_key_configured: boolean
  from: string
  reply_to: string
}

export interface ResendConfigUpdateRequest {
  api_key?: string
  from: string
  reply_to: string
  clear_api_key?: boolean
}

export interface ResendQuota {
  daily: number
  monthly: number
}

export interface EmailStatTotals {
  delivered: number
  failed: number
}

export interface EmailStatRow {
  date?: string
  purpose: string
  provider: string
  delivered: number
  failed: number
}

export interface EmailStatistics {
  provider: string
  resend_in_use: boolean
  start_date: string
  end_date: string
  month: EmailStatTotals
  today: EmailStatTotals
  resend_month: EmailStatTotals
  resend_today: EmailStatTotals
  purposes: EmailStatRow[]
  daily: EmailStatRow[]
}

const basePath = '/admin/email'

export async function listEmailTemplates(): Promise<EmailTemplateListResponse> {
  const { data } = await apiClient.get<EmailTemplateListResponse>(`${basePath}/templates`)
  return data
}

export async function getEmailTemplate(key: string): Promise<EmailTemplateDetail> {
  const { data } = await apiClient.get<EmailTemplateDetail>(`${basePath}/templates/${encodeURIComponent(key)}`)
  return data
}

export async function updateEmailTemplate(
  key: string,
  payload: EmailTemplateContent
): Promise<EmailTemplateDetail> {
  const { data } = await apiClient.put<EmailTemplateDetail>(
    `${basePath}/templates/${encodeURIComponent(key)}`,
    payload
  )
  return data
}

export async function restoreEmailTemplate(key: string): Promise<EmailTemplateDetail> {
  const { data } = await apiClient.post<EmailTemplateDetail>(
    `${basePath}/templates/${encodeURIComponent(key)}/restore`
  )
  return data
}

export async function previewEmailTemplate(
  key: string,
  payload: EmailTemplatePreviewRequest
): Promise<EmailTemplatePreview> {
  const { data } = await apiClient.post<EmailTemplatePreview>(
    `${basePath}/templates/${encodeURIComponent(key)}/preview`,
    payload
  )
  return data
}

export async function getEmailLayout(): Promise<EmailLayout> {
  const { data } = await apiClient.get<EmailLayout>(`${basePath}/layout`)
  return data
}

export async function updateEmailLayout(payload: EmailLayout): Promise<EmailLayout> {
  const { data } = await apiClient.put<EmailLayout>(`${basePath}/layout`, payload)
  return data
}

export async function getEmailPurposeRouting(): Promise<EmailPurposeRouting> {
  const { data } = await apiClient.get<EmailPurposeRouting>(`${basePath}/routing`)
  return data
}

export async function updateEmailPurposeRouting(
  payload: EmailPurposeRouting
): Promise<EmailPurposeRouting> {
  const { data } = await apiClient.put<EmailPurposeRouting>(`${basePath}/routing`, payload)
  return data
}

export async function getResendConfig(): Promise<ResendConfigView> {
  const { data } = await apiClient.get<ResendConfigView>(`${basePath}/resend/config`)
  return data
}

export async function updateResendConfig(
  payload: ResendConfigUpdateRequest
): Promise<ResendConfigView> {
  const { data } = await apiClient.put<ResendConfigView>(`${basePath}/resend/config`, payload)
  return data
}

export async function getResendQuota(): Promise<ResendQuota> {
  const { data } = await apiClient.get<ResendQuota>(`${basePath}/resend/quota`)
  return data
}

export async function updateResendQuota(payload: ResendQuota): Promise<ResendQuota> {
  const { data } = await apiClient.put<ResendQuota>(`${basePath}/resend/quota`, payload)
  return data
}

export async function getEmailStatistics(days: number = 14): Promise<EmailStatistics> {
  const { data } = await apiClient.get<EmailStatistics>(`${basePath}/statistics`, {
    params: { days },
  })
  return data
}

const emailAdminAPI = {
  listEmailTemplates,
  getEmailTemplate,
  updateEmailTemplate,
  restoreEmailTemplate,
  previewEmailTemplate,
  getEmailLayout,
  updateEmailLayout,
  getEmailPurposeRouting,
  updateEmailPurposeRouting,
  getResendConfig,
  updateResendConfig,
  getResendQuota,
  updateResendQuota,
  getEmailStatistics,
}

export default emailAdminAPI
