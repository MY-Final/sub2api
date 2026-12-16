import { describe, expect, it } from 'vitest'
import {
  normalizeCustomPageMaxItems,
  parseCustomPageUrl,
  parseSiteHttpUrl,
  validateCustomPageItems,
} from '@/utils/customPages'
import type { SiteCustomMenuItem } from '@/types/site'

function menuItem(overrides: Partial<SiteCustomMenuItem> = {}): SiteCustomMenuItem {
  return {
    id: 'guide',
    label: 'Guide',
    icon_svg: '',
    url: 'https://example.com/guide',
    visibility: 'user',
    sort_order: 0,
    ...overrides,
  }
}

describe('parseSiteHttpUrl', () => {
  it('接受带 query 与 fragment 的 http(s) URL 并保留原值', () => {
    expect(parseSiteHttpUrl('https://example.com/docs?lang=zh#intro')).toEqual({
      ok: true,
      url: 'https://example.com/docs?lang=zh#intro',
      duplicateKey: 'https://example.com/docs?lang=zh#intro',
    })
    expect(parseSiteHttpUrl('  http://example.com/a?b=1#c  ')).toEqual({
      ok: true,
      url: 'http://example.com/a?b=1#c',
      duplicateKey: 'http://example.com/a?b=1#c',
    })
  })

  it('拒绝内嵌凭据与非法协议', () => {
    expect(parseSiteHttpUrl('https://user:pass@example.com/path')).toEqual({ ok: false })
    expect(parseSiteHttpUrl('https://user@example.com/path')).toEqual({ ok: false })
    expect(parseSiteHttpUrl('javascript:alert(1)')).toEqual({ ok: false })
    expect(parseSiteHttpUrl('data:text/html,hello')).toEqual({ ok: false })
    expect(parseSiteHttpUrl('ftp://example.com/file')).toEqual({ ok: false })
    expect(parseSiteHttpUrl('/relative/path')).toEqual({ ok: false })
  })

  it('拒绝控制字符与空白输入', () => {
    expect(parseSiteHttpUrl('https://example.com/\npath')).toEqual({ ok: false })
    expect(parseSiteHttpUrl('https://example.com/\u0000')).toEqual({ ok: false })
    expect(parseSiteHttpUrl('   ')).toEqual({ ok: false })
  })
})

describe('parseCustomPageUrl', () => {
  it('保留 http(s) 路径、query 与 fragment', () => {
    const result = parseCustomPageUrl(' https://Example.com:8443/page?tab=1#section ')
    expect(result).toEqual({
      ok: true,
      url: 'https://Example.com:8443/page?tab=1#section',
      duplicateKey: 'https://example.com:8443/page?tab=1#section',
    })
  })

  it('保留 md: 页面语义并使用小写 slug 去重', () => {
    const upper = parseCustomPageUrl('md:Guide/Intro ')
    const lower = parseCustomPageUrl('md:guide/intro')
    expect(upper).toEqual({
      ok: true,
      url: 'md:Guide/Intro',
      duplicateKey: 'md:guide/intro',
    })
    expect(lower.ok && upper.ok && lower.duplicateKey === upper.duplicateKey).toBe(true)
  })

  it('拒绝空 md: slug、凭据 URL 与非法协议', () => {
    expect(parseCustomPageUrl('md:')).toEqual({ ok: false })
    expect(parseCustomPageUrl('md:   ')).toEqual({ ok: false })
    expect(parseCustomPageUrl('https://user:pass@example.com/page')).toEqual({ ok: false })
    expect(parseCustomPageUrl('javascript:alert(1)')).toEqual({ ok: false })
  })
})

describe('normalizeCustomPageMaxItems', () => {
  it('合法整数原样返回，非法值回退默认 20', () => {
    expect(normalizeCustomPageMaxItems(1)).toBe(1)
    expect(normalizeCustomPageMaxItems(100)).toBe(100)
    expect(normalizeCustomPageMaxItems('35')).toBe(35)
    expect(normalizeCustomPageMaxItems(0)).toBe(20)
    expect(normalizeCustomPageMaxItems(101)).toBe(20)
    expect(normalizeCustomPageMaxItems('bad')).toBe(20)
  })
})

describe('validateCustomPageItems', () => {
  it('按数组顺序归一化 sort_order，并保留新增可选字段', () => {
    const result = validateCustomPageItems(
      [
        menuItem({
          id: 'docs',
          label: ' 文档 ',
          url: ' https://example.com/docs?x=1#top ',
          icon_name: 'book',
          external_embed: true,
          page_slug: 'Docs-Slug',
        }),
        menuItem({
          id: 'markdown',
          label: 'Markdown',
          url: 'md:Guide',
          sort_order: 7,
        }),
      ],
      20,
    )

    expect(result.valid).toBe(true)
    if (!result.valid) return
    expect(result.items).toEqual([
      {
        id: 'docs',
        label: '文档',
        icon_svg: '',
        url: 'https://example.com/docs?x=1#top',
        visibility: 'user',
        sort_order: 0,
        icon_name: 'book',
        external_embed: true,
        page_slug: 'Docs-Slug',
      },
      {
        id: 'markdown',
        label: 'Markdown',
        icon_svg: '',
        url: 'md:Guide',
        visibility: 'user',
        sort_order: 1,
      },
    ])
  })

  it('数量超过配置上限时返回明确上限参数', () => {
    const result = validateCustomPageItems(
      [menuItem({ id: 'a', url: 'https://example.com/a' }), menuItem({ id: 'b', url: 'https://example.com/b' })],
      1,
    )
    expect(result).toEqual({
      valid: false,
      error: {
        code: 'limit',
        index: undefined,
        messageKey: 'siteCustomization.errors.customPageLimitExceeded',
        params: { max: 1 },
      },
    })
  })

  it('上限值非法时返回 maxItems', () => {
    for (const value of [0, 101, 3.5, '20']) {
      const result = validateCustomPageItems([], value)
      expect(result.valid).toBe(false)
      if (!result.valid) {
        expect(result.error.code).toBe('maxItems')
      }
    }
  })

  it('拒绝未收录图标名并接受允许的图标名', () => {
    const invalid = validateCustomPageItems([menuItem({ icon_name: 'not-exist' })], 20)
    expect(invalid.valid).toBe(false)
    if (!invalid.valid) {
      expect(invalid.error.code).toBe('icon')
    }

    const valid = validateCustomPageItems([menuItem({ icon_name: 'sparkles' })], 20)
    expect(valid.valid).toBe(true)
  })

  it('按归一化 URL 判重并保留 query/fragment 语义', () => {
    const duplicate = validateCustomPageItems(
      [
        menuItem({ id: 'one', url: 'https://EXAMPLE.com/path?a=1#x' }),
        menuItem({ id: 'two', url: 'https://example.com/path?a=1#x' }),
      ],
      20,
    )
    expect(duplicate.valid).toBe(false)
    if (!duplicate.valid) {
      expect(duplicate.error.code).toBe('urlDuplicate')
      expect(duplicate.error.index).toBe(1)
    }
  })

  it('md: 页面按 slug 小写判重，page_slug 也按小写判重', () => {
    const duplicateMarkdown = validateCustomPageItems(
      [
        menuItem({ id: 'one', url: 'md:Guide' }),
        menuItem({ id: 'two', url: 'md:guide' }),
      ],
      20,
    )
    expect(duplicateMarkdown.valid).toBe(false)
    if (!duplicateMarkdown.valid) {
      expect(duplicateMarkdown.error.code).toBe('urlDuplicate')
    }

    const duplicateSlug = validateCustomPageItems(
      [
        menuItem({ id: 'one', url: 'md:Guide', page_slug: 'Guide' }),
        menuItem({ id: 'two', url: 'md:Other', page_slug: 'guide' }),
      ],
      20,
    )
    expect(duplicateSlug.valid).toBe(false)
    if (!duplicateSlug.valid) {
      expect(duplicateSlug.error.code).toBe('slugDuplicate')
    }
  })

  it('拒绝内嵌凭据 URL、非法协议与控制字符', () => {
    const credential = validateCustomPageItems(
      [menuItem({ url: 'https://user:pass@example.com/page' })],
      20,
    )
    expect(credential.valid).toBe(false)
    if (!credential.valid) {
      expect(credential.error.code).toBe('url')
    }

    const protocol = validateCustomPageItems([menuItem({ url: 'javascript:alert(1)' })], 20)
    expect(protocol.valid).toBe(false)

    const control = validateCustomPageItems([menuItem({ label: 'bad\nlabel' })], 20)
    expect(control.valid).toBe(false)
    if (!control.valid) {
      expect(control.error.code).toBe('label')
    }
  })
})
