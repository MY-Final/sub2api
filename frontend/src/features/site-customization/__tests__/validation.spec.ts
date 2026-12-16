import { describe, expect, it } from 'vitest'
import {
  validateContactEntries,
  validateFooterConfig,
  validateHeaderNavLinks,
  validateSEOConfig,
} from '@/features/site-customization/validation'
import type {
  SiteContactEntry,
  SiteFooterConfigInput,
  SiteHeaderNavLink,
  SiteSEOConfigInput,
} from '@/types/site'

function contactEntry(overrides: Partial<SiteContactEntry> = {}): SiteContactEntry {
  return {
    id: 'support',
    type: 'text',
    label: '客服',
    value: 'support@example.com',
    qr_image_id: null,
    sort_order: 0,
    enabled: true,
    ...overrides,
  }
}

function navLink(overrides: Partial<SiteHeaderNavLink> = {}): SiteHeaderNavLink {
  return {
    id: 'docs',
    title: '文档',
    url: 'https://example.com/docs',
    icon: 'book',
    open_in_new_tab: true,
    public_visible: true,
    sort_order: 0,
    enabled: true,
    ...overrides,
  }
}

function footerConfig(overrides: Partial<SiteFooterConfigInput> = {}): SiteFooterConfigInput {
  return {
    brand_line: 'Sub2API',
    copyright_line: '© 2026 Sub2API',
    notice_line: 'ICP 备案号',
    ...overrides,
  }
}

function seoConfig(overrides: Partial<SiteSEOConfigInput> = {}): SiteSEOConfigInput {
  return {
    title: 'Sub2API',
    description: 'AI API Gateway',
    keywords: 'API,Gateway',
    title_en: 'Sub2API',
    description_en: 'AI API Gateway',
    og_image_id: 0,
    ...overrides,
  }
}

describe('validateContactEntries', () => {
  it('接受合法文本与链接联系方式', () => {
    expect(
      validateContactEntries([
        contactEntry(),
        contactEntry({
          id: 'support-link',
          type: 'link',
          label: '支持链接',
          value: 'https://example.com/support?from=site#faq',
          qr_image_id: 12,
        }),
      ]),
    ).toEqual({ valid: true })
  })

  it('拒绝超过 20 条、重复 ID 与空白标签', () => {
    const overLimit = Array.from({ length: 21 }, (_, index) =>
      contactEntry({ id: `contact-${index}` }),
    )
    expect(validateContactEntries(overLimit)).toEqual({
      valid: false,
      error: {
        field: 'items',
        index: undefined,
        messageKey: 'siteCustomization.errors.contactLimitExceeded',
        params: { max: 20 },
      },
    })

    const duplicate = validateContactEntries([
      contactEntry({ id: 'same' }),
      contactEntry({ id: 'same' }),
    ])
    expect(duplicate.valid).toBe(false)
    if (!duplicate.valid) {
      expect(duplicate.error.field).toBe('id')
    }

    const emptyLabel = validateContactEntries([contactEntry({ label: '   ' })])
    expect(emptyLabel.valid).toBe(false)
    if (!emptyLabel.valid) {
      expect(emptyLabel.error.field).toBe('label')
    }
  })

  it('拒绝控制字符、换行与凭据链接', () => {
    const newline = validateContactEntries([contactEntry({ label: 'line\nbreak' })])
    expect(newline.valid).toBe(false)

    const credential = validateContactEntries([
      contactEntry({ type: 'link', value: 'https://user:pass@example.com' }),
    ])
    expect(credential.valid).toBe(false)
    if (!credential.valid) {
      expect(credential.error.messageKey).toBe('siteCustomization.errors.contactLinkInvalid')
    }

    const javascript = validateContactEntries([
      contactEntry({ type: 'link', value: 'javascript:alert(1)' }),
    ])
    expect(javascript.valid).toBe(false)
  })
})

describe('validateHeaderNavLinks', () => {
  it('接受合法外链与允许的图标名', () => {
    expect(
      validateHeaderNavLinks([
        navLink(),
        navLink({ id: 'status', title: '状态', url: 'https://status.example.com', icon: 'activity' }),
      ]),
    ).toEqual({ valid: true })
  })

  it('拒绝归一化后重复的 URL', () => {
    const result = validateHeaderNavLinks([
      navLink({ id: 'one', url: 'https://EXAMPLE.com/docs' }),
      navLink({ id: 'two', url: 'https://example.com/docs' }),
    ])
    expect(result.valid).toBe(false)
    if (!result.valid) {
      expect(result.error.messageKey).toBe(
        'siteCustomization.errors.headerLinkUrlDuplicate',
      )
    }
  })

  it('拒绝非法图标、空标题与超过 20 条', () => {
    expect(validateHeaderNavLinks([navLink({ icon: 'unknown-icon' })]).valid).toBe(false)
    expect(validateHeaderNavLinks([navLink({ title: '   ' })]).valid).toBe(false)

    const overLimit = Array.from({ length: 21 }, (_, index) =>
      navLink({ id: `link-${index}`, url: `https://example.com/${index}` }),
    )
    expect(validateHeaderNavLinks(overLimit)).toEqual({
      valid: false,
      error: {
        field: 'items',
        index: undefined,
        messageKey: 'siteCustomization.errors.headerLinkLimitExceeded',
        params: { max: 20 },
      },
    })
  })
})

describe('validateFooterConfig', () => {
  it('接受合法三行文案与空配置', () => {
    expect(validateFooterConfig(footerConfig())).toEqual({ valid: true })
    expect(
      validateFooterConfig({ brand_line: '', copyright_line: '', notice_line: '' }),
    ).toEqual({ valid: true })
  })

  it('拒绝控制字符与超长字段', () => {
    const control = validateFooterConfig(footerConfig({ notice_line: 'bad\ttext' }))
    expect(control.valid).toBe(false)
    if (!control.valid) {
      expect(control.error.messageKey).toBe('siteCustomization.errors.singleLineRequired')
    }

    const tooLong = validateFooterConfig(footerConfig({ brand_line: 'a'.repeat(101) }))
    expect(tooLong.valid).toBe(false)
    if (!tooLong.valid) {
      expect(tooLong.error.messageKey).toBe('siteCustomization.errors.footerBrandTooLong')
      expect(tooLong.error.params).toEqual({ max: 100 })
    }
  })
})

describe('validateSEOConfig', () => {
  it('接受合法 SEO 配置', () => {
    expect(validateSEOConfig(seoConfig())).toEqual({ valid: true })
    expect(validateSEOConfig(seoConfig({ og_image_id: 9 }))).toEqual({ valid: true })
  })

  it('拒绝超长字段与控制字符', () => {
    const longTitle = validateSEOConfig(seoConfig({ title: 'a'.repeat(121) }))
    expect(longTitle.valid).toBe(false)
    if (!longTitle.valid) {
      expect(longTitle.error.messageKey).toBe('siteCustomization.errors.seoTitleTooLong')
    }

    const control = validateSEOConfig(seoConfig({ description: 'bad\nline' }))
    expect(control.valid).toBe(false)
    if (!control.valid) {
      expect(control.error.messageKey).toBe('siteCustomization.errors.singleLineRequired')
    }
  })

  it('拒绝非法 og_image_id', () => {
    const invalid = validateSEOConfig(seoConfig({ og_image_id: -1 }))
    expect(invalid.valid).toBe(false)
    if (!invalid.valid) {
      expect(invalid.error.messageKey).toBe('siteCustomization.errors.seoImageInvalid')
    }
    expect(validateSEOConfig(seoConfig({ og_image_id: 1.5 })).valid).toBe(false)
  })
})
