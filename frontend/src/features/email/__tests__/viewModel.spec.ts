import { describe, expect, it } from 'vitest'
import type { EmailTemplateDetail } from '@/api/admin/email'
import {
  buildPreviewRequest,
  extractEmailErrorMessage,
  formatQuotaLimit,
  initialTemplateDraft,
  insertTemplateVariable,
  quotaUsagePercent,
  templateDefaultDraft,
} from '../viewModel'

function templateFixture(overrides: Partial<EmailTemplateDetail> = {}): EmailTemplateDetail {
  return {
    key: 'verify',
    label: 'Verification code',
    description: 'Verification email',
    defaults: {
      zh: { subject: '中文主题 {{.site_name}}', body: '<p>{{.verification_code}}</p>' },
      en: { subject: 'English subject {{.site_name}}', body: '<p>{{.verification_code}}</p>' },
    },
    variables: [{ name: 'verification_code', sample: '123456' }],
    custom_subject: '',
    custom_body: '',
    is_custom: false,
    ...overrides,
  }
}

describe('email view model', () => {
  it('inserts a variable at the selection and returns the next cursor', () => {
    const result = insertTemplateVariable('Hello  world', 'recipient_name', { start: 6, end: 6 })
    expect(result.value).toBe('Hello {{.recipient_name}} world')
    expect(result.cursor).toBe('Hello {{.recipient_name}}'.length)
  })

  it('replaces a selected range and clamps invalid offsets', () => {
    expect(insertTemplateVariable('Hello world', 'site_name', { start: 6, end: 11 })).toEqual({
      value: 'Hello {{.site_name}}',
      cursor: 20,
    })
    expect(insertTemplateVariable('abc', 'x', { start: -5, end: 100 })).toEqual({
      value: '{{.x}}',
      cursor: 6,
    })
    expect(insertTemplateVariable('abc', 'x')).toEqual({
      value: 'abc{{.x}}',
      cursor: 9,
    })
  })

  it('falls back to English defaults when a locale is missing', () => {
    const template = templateFixture()
    expect(templateDefaultDraft(template, 'fr')).toEqual(templateDefaultDraft(template, 'en'))
    expect(templateDefaultDraft(template, 'zh').subject).toContain('中文主题')
  })

  it('prefers saved custom content while keeping locale defaults for untouched templates', () => {
    const custom = templateFixture({
      is_custom: true,
      custom_subject: 'Custom {{.site_name}}',
      custom_body: '<p>Custom</p>',
    })
    expect(initialTemplateDraft(custom, 'zh')).toEqual({
      subject: 'Custom {{.site_name}}',
      body: '<p>Custom</p>',
    })
    expect(initialTemplateDraft(templateFixture(), 'zh').subject).toContain('中文主题')
  })

  it('builds preview payloads without overriding brand or footer when unset', () => {
    const draft = { subject: 'Subject', body: '<p>Body</p>' }
    expect(buildPreviewRequest(draft, 'en')).toEqual({
      locale: 'en',
      subject: 'Subject',
      body: '<p>Body</p>',
    })
    expect(buildPreviewRequest(draft, 'zh', 'Brand', 'Footer')).toEqual({
      locale: 'zh',
      subject: 'Subject',
      body: '<p>Body</p>',
      brand: 'Brand',
      footer: 'Footer',
    })
  })

  it('computes quota usage and limits', () => {
    expect(quotaUsagePercent(50, 100)).toBe(50)
    expect(quotaUsagePercent(150, 100)).toBe(100)
    expect(quotaUsagePercent(5, 0)).toBe(0)
    expect(formatQuotaLimit(100)).toBe('100')
    expect(formatQuotaLimit(0)).toBe('未设置上限')
  })

  it('extracts readable error messages', () => {
    expect(extractEmailErrorMessage({ message: 'backend failure' })).toBe('backend failure')
    expect(extractEmailErrorMessage(new Error('network failure'))).toBe('network failure')
    expect(extractEmailErrorMessage(null, '默认错误')).toBe('默认错误')
  })
})
