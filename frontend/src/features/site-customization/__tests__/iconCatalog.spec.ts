import { describe, expect, it } from 'vitest'
import {
  filterSiteIcons,
  resolveSiteIconLabel,
  SITE_ICON_OPTIONS,
} from '@/features/site-customization/iconCatalog'

function translate(labels: Record<string, string> = {}) {
  return (key: string) => labels[key] ?? key
}

describe('iconCatalog', () => {
  it('未收录中文名时回退英文图标名', () => {
    const t = translate({
      'siteCustomization.icons.labels.book': '书本',
    })
    expect(resolveSiteIconLabel('book', t)).toBe('书本')
    expect(resolveSiteIconLabel('activity', t)).toBe('activity')
    expect(resolveSiteIconLabel('', t)).toBe('')
  })

  it('支持按英文名和中文标签搜索', () => {
    const t = translate({
      'siteCustomization.icons.labels.book': '文档',
      'siteCustomization.icons.labels.sparkles': '闪烁',
    })
    expect(filterSiteIcons('not-exist-icon', t)).toEqual([])
    expect(filterSiteIcons('book', t).map((option) => option.name)).toEqual(['book'])
    expect(filterSiteIcons('文档', t).map((option) => option.name)).toEqual(['book'])
    expect(filterSiteIcons('闪烁', t).map((option) => option.name)).toEqual(['sparkles'])
    expect(filterSiteIcons('  ', t)).toHaveLength(SITE_ICON_OPTIONS.length)
  })
})
