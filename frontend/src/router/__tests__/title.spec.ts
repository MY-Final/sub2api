import { describe, expect, it, vi } from 'vitest'
import {
  PURCHASE_ROUTE_NAME,
  resolveDocumentTitle,
  resolveRouteDocumentTitle,
  resolveRouteMetaKeys,
  resolveSiteSEOTitle,
} from '@/router/title'

// 语言包在测试环境是懒加载的，这里只提供本文件用到的几个 key，其余原样返回 key（触发 meta.title 回退）。
vi.mock('@/i18n', () => {
  const messages: Record<string, string> = {
    'nav.recharge': '充值',
    'nav.subscribe': '订阅',
    'nav.buySubscription': '充值/订阅',
  }
  return { i18n: { global: { t: (key: string) => messages[key] ?? key } } }
})

describe('resolveDocumentTitle', () => {
  it('路由存在标题时，使用“路由标题 - 站点名”格式', () => {
    expect(resolveDocumentTitle('Usage Records', 'My Site')).toBe('Usage Records - My Site')
  })

  it('路由无标题时，回退到站点名', () => {
    expect(resolveDocumentTitle(undefined, 'My Site')).toBe('My Site')
  })

  it('站点名为空时，回退默认站点名', () => {
    expect(resolveDocumentTitle('Dashboard', '')).toBe('Dashboard - Sub2API')
    expect(resolveDocumentTitle(undefined, '   ')).toBe('Sub2API')
  })

  it('站点名变更时仅影响后续路由标题计算', () => {
    const before = resolveDocumentTitle('Admin Dashboard', 'Alpha')
    const after = resolveDocumentTitle('Admin Dashboard', 'Beta')

    expect(before).toBe('Admin Dashboard - Alpha')
    expect(after).toBe('Admin Dashboard - Beta')
  })
})

describe('resolveRouteDocumentTitle', () => {
  it('自定义页面菜单加载后，使用菜单名称作为标题', () => {
    const route = {
      name: 'CustomPage',
      params: { id: 'scheduler' },
      meta: {
        title: 'Custom Page'
      }
    }

    expect(resolveRouteDocumentTitle(route, 'EzouAPI')).toBe('Custom Page - EzouAPI')
    expect(resolveRouteDocumentTitle(route, 'EzouAPI', [
      {
        id: 'scheduler',
        label: '账号调度器',
        icon_svg: '',
        url: 'https://example.com',
        visibility: 'admin',
        sort_order: 0
      }
    ])).toBe('账号调度器 - EzouAPI')
  })
})

describe('resolveRouteMetaKeys', () => {
  const purchaseRoute = {
    name: PURCHASE_ROUTE_NAME,
    meta: { titleKey: 'nav.buySubscription', descriptionKey: 'purchase.description' }
  }

  it('默认（充值 & 订阅或未知）沿用路由 meta 的标题/描述 key', () => {
    expect(resolveRouteMetaKeys(purchaseRoute)).toEqual({
      titleKey: 'nav.buySubscription',
      descriptionKey: 'purchase.description'
    })
    expect(resolveRouteMetaKeys(purchaseRoute, { billingMode: 'recharge_and_subscription' })).toEqual({
      titleKey: 'nav.buySubscription',
      descriptionKey: 'purchase.description'
    })
  })

  it('仅充值时 /purchase 切换为纯充值文案', () => {
    expect(resolveRouteMetaKeys(purchaseRoute, { billingMode: 'recharge_only' })).toEqual({
      titleKey: 'nav.recharge',
      descriptionKey: 'purchase.rechargeDescription'
    })
  })

  it('仅订阅时 /purchase 切换为纯订阅文案', () => {
    expect(resolveRouteMetaKeys(purchaseRoute, { billingMode: 'subscription_only' })).toEqual({
      titleKey: 'nav.subscribe',
      descriptionKey: 'purchase.subscriptionDescription'
    })
  })

  it('站点类型不影响其他路由', () => {
    const route = { name: 'Subscriptions', meta: { titleKey: 'userSubscriptions.title' } }
    expect(resolveRouteMetaKeys(route, { billingMode: 'recharge_only' })).toEqual({
      titleKey: 'userSubscriptions.title',
      descriptionKey: undefined
    })
  })
})

describe('resolveRouteDocumentTitle 站点类型', () => {
  const purchaseRoute = {
    name: PURCHASE_ROUTE_NAME,
    params: {},
    meta: { title: 'Purchase Subscription', titleKey: 'nav.buySubscription' }
  }

  it('仅充值时 document.title 不再带「订阅」', () => {
    const title = resolveRouteDocumentTitle(purchaseRoute, 'EzouAPI', [], { billingMode: 'recharge_only' })
    expect(title).toBe('充值 - EzouAPI')
  })

  it('仅订阅时 document.title 只剩「订阅」', () => {
    const title = resolveRouteDocumentTitle(purchaseRoute, 'EzouAPI', [], { billingMode: 'subscription_only' })
    expect(title).toBe('订阅 - EzouAPI')
  })

  it('充值 & 订阅时保留原标题', () => {
    const title = resolveRouteDocumentTitle(purchaseRoute, 'EzouAPI', [], { billingMode: 'recharge_and_subscription' })
    expect(title).toBe('充值/订阅 - EzouAPI')
  })
})

describe('resolveSiteSEOTitle 与路由 SEO 标题合入', () => {
  const seo = {
    title: '中文 SEO 标题',
    title_en: 'English SEO Title',
  }

  it('英文语言优先使用 title_en，缺失时回退 title', () => {
    expect(resolveSiteSEOTitle('Sub2API', { seo, locale: 'en' })).toBe('English SEO Title')
    expect(
      resolveSiteSEOTitle('Sub2API', {
        seo: { title: '中文 SEO 标题', title_en: '' },
        locale: 'en',
      }),
    ).toBe('中文 SEO 标题')
  })

  it('中文语言使用 title，缺失时回退站点名', () => {
    expect(resolveSiteSEOTitle('Sub2API', { seo, locale: 'zh-CN' })).toBe('中文 SEO 标题')
    expect(
      resolveSiteSEOTitle('Sub2API', {
        seo: { title: '', title_en: 'English SEO Title' },
        locale: 'zh-CN',
      }),
    ).toBe('Sub2API')
  })

  it('非中文界面语言优先使用英文 SEO 标题', () => {
    for (const locale of ['ja', 'fr', 'ru', 'vi']) {
      expect(resolveSiteSEOTitle('Sub2API', { seo, locale })).toBe('English SEO Title')
    }
  })

  it('繁体中文使用默认 SEO 标题', () => {
    expect(resolveSiteSEOTitle('Sub2API', { seo, locale: 'zh-TW' })).toBe('中文 SEO 标题')
  })

  it('未传入语言时兼容缺少 locale 的全局 i18n', () => {
    expect(resolveSiteSEOTitle('Sub2API', { seo })).toBe('中文 SEO 标题')
  })

  it('未配置 SEO 时完全保持既有行为', () => {
    const route = { name: 'Usage', params: {}, meta: { title: 'Usage Records' } }
    expect(resolveRouteDocumentTitle(route, 'My Site')).toBe('Usage Records - My Site')
    expect(resolveRouteDocumentTitle(route, 'My Site', [], { seo: null, locale: 'en' })).toBe(
      'Usage Records - My Site',
    )
  })

  it('路由标题合入 SEO 标题，并保留自定义页面标题与 titleKey 行为', () => {
    const route = { name: 'Usage', params: {}, meta: { title: 'Usage Records' } }
    expect(
      resolveRouteDocumentTitle(route, 'My Site', [], { seo, locale: 'zh-CN' }),
    ).toBe('Usage Records - 中文 SEO 标题')
    expect(
      resolveRouteDocumentTitle(route, 'My Site', [], { seo, locale: 'en' }),
    ).toBe('Usage Records - English SEO Title')

    const customRoute = {
      name: 'CustomPage',
      params: { id: 'scheduler' },
      meta: { title: 'Custom Page' },
    }
    expect(
      resolveRouteDocumentTitle(
        customRoute,
        'My Site',
        [
          {
            id: 'scheduler',
            label: '账号调度器',
            icon_svg: '',
            url: 'https://example.com',
            visibility: 'admin',
            sort_order: 0,
          },
        ],
        { seo, locale: 'zh-CN' },
      ),
    ).toBe('账号调度器 - 中文 SEO 标题')
  })
})
