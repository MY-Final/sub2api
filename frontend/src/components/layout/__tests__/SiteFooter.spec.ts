import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import SiteFooter from '@/components/layout/SiteFooter.vue'
import { useSiteCustomizationStore } from '@/stores/siteCustomization'

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

function mountFooter(plugins: unknown[] = []) {
  return mount(SiteFooter, {
    slots: { default: '<span data-testid="legacy-footer">legacy footer</span>' },
    global: {
      plugins: plugins as never,
      stubs: {
        Icon: { template: '<span data-testid="icon" />' },
        ContactEntriesDialog: {
          props: ['show', 'entries'],
          template: '<div data-testid="contact-dialog" />',
        },
      },
    },
  })
}

describe('SiteFooter', () => {
  it('未安装 Pinia 时保留默认插槽且不产生 Pinia 注入警告', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    const wrapper = mountFooter()
    expect(wrapper.get('[data-testid="legacy-footer"]').text()).toBe('legacy footer')
    expect(wrapper.find('[data-testid="site-footer-contact-trigger"]').exists()).toBe(false)
    expect(warn.mock.calls.some((call) => String(call[0]).includes('Symbol(pinia)'))).toBe(false)
    warn.mockRestore()
  })

  it('配置页脚后展示配置文案，并在存在联系方式时展示入口', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const store = useSiteCustomizationStore()
    store.footer = {
      configured: true,
      brand_line: 'Brand',
      copyright_line: 'Copyright',
      notice_line: 'Notice',
    }
    store.contactEntries = [
      {
        id: 'support',
        type: 'text',
        label: 'Support',
        value: 'support@example.com',
        qr_image_id: null,
        sort_order: 0,
        enabled: true,
      },
    ]
    store.loaded = true

    const wrapper = mountFooter([pinia])
    expect(wrapper.find('[data-testid="legacy-footer"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="site-footer-configured"]').text()).toContain('Brand')
    const trigger = wrapper.get('[data-testid="site-footer-contact-trigger"]')
    await trigger.trigger('click')
    expect(wrapper.get('[data-testid="contact-dialog"]').exists()).toBe(true)
  })
})
