import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SiteHeaderNavLinkItem from '@/features/site-customization/components/SiteHeaderNavLinkItem.vue'
import type { SiteHeaderNavLink } from '@/types/site'

function navLink(overrides: Partial<SiteHeaderNavLink> = {}): SiteHeaderNavLink {
  return {
    id: 'docs',
    title: '文档',
    url: 'https://example.com/docs?lang=zh#top',
    icon: 'book',
    open_in_new_tab: true,
    public_visible: true,
    sort_order: 0,
    enabled: true,
    ...overrides,
  }
}

function mountLink(link: SiteHeaderNavLink) {
  return mount(SiteHeaderNavLinkItem, {
    props: { link },
    global: {
      stubs: {
        Icon: { template: '<span data-testid="icon" />' },
      },
    },
  })
}

describe('SiteHeaderNavLinkItem', () => {
  it('新窗口打开时设置 target 与 noopener noreferrer', () => {
    const wrapper = mountLink(navLink())
    const anchor = wrapper.get('a')
    expect(anchor.attributes('href')).toBe('https://example.com/docs?lang=zh#top')
    expect(anchor.attributes('target')).toBe('_blank')
    expect(anchor.attributes('rel')).toBe('noopener noreferrer')
    expect(anchor.attributes('data-testid')).toBe('site-header-link-docs')
  })

  it('同窗口打开时不设置 target 与 rel', () => {
    const wrapper = mountLink(navLink({ open_in_new_tab: false }))
    const anchor = wrapper.get('a')
    expect(anchor.attributes('target')).toBeUndefined()
    expect(anchor.attributes('rel')).toBeUndefined()
  })

  it('未收录图标回退为 link，非法 URL 静默不渲染', () => {
    expect(mountLink(navLink({ icon: 'unknown-icon' })).find('a').exists()).toBe(true)

    const invalid = mountLink(navLink({ url: 'javascript:alert(1)' }))
    expect(invalid.find('a').exists()).toBe(false)
  })
})
