import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../AppSidebar.vue')
const componentSource = readFileSync(componentPath, 'utf8')
const stylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../style.css')
const styleSource = readFileSync(stylePath, 'utf8')

describe('AppSidebar custom SVG styles', () => {
  it('does not override uploaded SVG fill or stroke colors', () => {
    expect(componentSource).toContain('.sidebar-svg-icon {')
    expect(componentSource).toContain('color: currentColor;')
    expect(componentSource).toContain('display: block;')
    expect(componentSource).not.toContain('stroke: currentColor;')
    expect(componentSource).not.toContain('fill: none;')
  })
})

describe('AppSidebar scroll position persistence', () => {
  it('binds a template ref to the sidebar nav element', () => {
    expect(componentSource).toContain('ref="sidebarNavRef"')
    expect(componentSource).toContain('sidebar-nav')
  })

  it('declares sidebarNavRef in script setup', () => {
    expect(componentSource).toContain("const sidebarNavRef = ref<HTMLElement | null>(null)")
  })

  it('saves scroll position on beforeUnmount', () => {
    expect(componentSource).toContain('onBeforeUnmount')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('sidebarNavRef.value.scrollTop')
  })

  it('restores scroll position on mount', () => {
    expect(componentSource).toContain('onMounted')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('nextTick')
  })
})

describe('AppSidebar collapsible groups', () => {
  it('lets the user collapse a group even while a child route is active', () => {
    // The expand state must come from the user's override first, falling back
    // to the active-route heuristic only when the user has not clicked yet.
    expect(componentSource).toContain('const groupExpandOverrides = ref<Map<string, boolean>>(new Map())')
    expect(componentSource).not.toContain('expandedGroups.value.has(item.path) || isGroupActive(item)')
  })
})

describe('AppSidebar header styles', () => {
  it('does not clip the version badge dropdown', () => {
    const sidebarHeaderBlockMatch = styleSource.match(/\.sidebar-header\s*\{[\s\S]*?\n {2}\}/)
    const sidebarBrandBlockMatch = componentSource.match(/\.sidebar-brand\s*\{[\s\S]*?\n\}/)

    expect(sidebarHeaderBlockMatch).not.toBeNull()
    expect(sidebarBrandBlockMatch).not.toBeNull()
    expect(sidebarHeaderBlockMatch?.[0]).not.toContain('@apply overflow-hidden;')
    expect(sidebarBrandBlockMatch?.[0]).not.toContain('overflow: hidden;')
  })
})

describe('AppSidebar subscription feature flag', () => {
  it('gates the My Subscriptions entry behind the subscription public-settings flag', () => {
    expect(componentSource).toContain('const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)')
    expect(componentSource).toMatch(/path: '\/subscriptions'[^\n]*featureFlag: flagSubscription/)
  })

  it('also hides the admin Subscription Management entry on recharge-only sites', () => {
    expect(componentSource).toMatch(/path: '\/admin\/subscriptions'[^\n]*featureFlag: flagSubscription/)
  })

  it('derives the purchase entry label from the site billing mode', () => {
    expect(componentSource).toContain("import { resolveSiteBillingMode } from '@/utils/siteBillingMode'")
    expect(componentSource).toMatch(/case 'recharge_only':\s*return t\('nav\.recharge'\)/)
    expect(componentSource).toMatch(/case 'subscription_only':\s*return t\('nav\.subscribe'\)/)
    expect(componentSource).toMatch(/path: '\/purchase'[^\n]*label: purchaseNavLabel\.value/)
  })
})

describe('AppSidebar MCP entry', () => {
  it('uses the MCP logo and shows the entry only when the deployment enables MCP', () => {
    expect(componentSource).toContain("render: () => h(Icon, { name: 'mcp' })")
    expect(componentSource).toContain('const flagMCP = makeSidebarFlag(FeatureFlags.mcp)')
    expect(componentSource).toMatch(/path: '\/settings\/mcp'[^\n]*icon: MCPIcon, featureFlag: flagMCP/)
    expect(componentSource).toMatch(/if \(flagMCP\(\)\) filtered\.push\(\{ path: '\/settings\/mcp'[^\n]*icon: MCPIcon/)
    expect(componentSource).not.toMatch(/path: '\/settings\/mcp'[^\n]*PluginIcon/)
  })
})

describe('AppSidebar daily check-in entry', () => {
  it('keeps daily check-in out of the sidebar', () => {
    expect(componentSource).not.toContain("path: '/checkin'")
    expect(componentSource).not.toContain('CheckinIcon')
    expect(componentSource).not.toContain('flagCheckin')
  })
})

describe('AppSidebar admin navigation groups', () => {
  it('groups user management and manual credits without a payment feature flag', () => {
    expect(componentSource).toMatch(/path: '\/admin\/user-finance'[\s\S]*?expandOnly: true/)
    expect(componentSource).toContain("{ path: '/admin/users', label: t('nav.users'), icon: UsersIcon }")
    expect(componentSource).toContain("{ path: '/admin/manual-credits', label: t('admin.finance.title'), icon: CreditCardIcon }")
    expect(componentSource).not.toMatch(/path: '\/admin\/manual-credits'[^\n]*featureFlag/)
  })

  it('groups announcements, email, and tickets under content and support', () => {
    expect(componentSource).toMatch(/path: '\/admin\/content'[\s\S]*?label: t\('nav\.contentSupport'\)/)
    expect(componentSource).toContain("{ path: '/admin/announcements', label: t('nav.announcements'), icon: BellIcon }")
    expect(componentSource).toContain("{ path: '/admin/email', label: t('nav.email'), icon: MailIcon }")
    expect(componentSource).toContain("{ path: '/admin/tickets', label: t('nav.tickets'), icon: TicketIcon }")
  })

  it('groups marketing pages and keeps affiliate visibility on each affiliate child', () => {
    expect(componentSource).toMatch(/path: '\/admin\/marketing'[\s\S]*?label: t\('nav\.marketingManagement'\)/)
    expect(componentSource).toContain("{ path: '/admin/redeem', label: t('nav.redeemCodes'), icon: TicketIcon }")
    expect(componentSource).toContain("{ path: '/admin/promo-codes', label: t('nav.promoCodes'), icon: GiftIcon }")
    expect(componentSource).toContain("{ path: '/admin/invite-codes', label: t('nav.inviteCodes'), icon: KeyIcon }")
    expect(componentSource).toMatch(/path: '\/admin\/affiliates\/invites'[^\n]*featureFlag: flagAffiliate/)
    expect(componentSource).toMatch(/path: '\/admin\/affiliates\/rebates'[^\n]*featureFlag: flagAffiliate/)
    expect(componentSource).toMatch(/path: '\/admin\/affiliates\/transfers'[^\n]*featureFlag: flagAffiliate/)
  })

  it('groups platform resources and leaves the channel group intact', () => {
    expect(componentSource).toMatch(/path: '\/admin\/resources'[\s\S]*?label: t\('nav\.resourceManagement'\)/)
    expect(componentSource).toContain("{ path: '/admin/groups', label: t('nav.groups'), icon: FolderIcon }")
    expect(componentSource).toContain("{ path: '/admin/accounts', label: t('nav.accounts'), icon: GlobeIcon }")
    expect(componentSource).toContain("{ path: '/admin/plugins', label: t('nav.plugins'), icon: PluginIcon, featureFlag: flagPluginManagement }")
    expect(componentSource).toContain("{ path: '/admin/proxies', label: t('nav.proxies'), icon: ServerIcon }")
    expect(componentSource).toMatch(/path: '\/admin\/channels'[\s\S]*?path: '\/admin\/channels\/pricing'/)
  })

  it('groups subscriptions and payment pages under transactions', () => {
    expect(componentSource).toMatch(/path: '\/admin\/transactions'[\s\S]*?label: t\('nav\.transactionManagement'\)/)
    expect(componentSource).toMatch(/path: '\/admin\/subscriptions'[^\n]*featureFlag: flagSubscription/)
    expect(componentSource).toMatch(/path: '\/admin\/orders\/dashboard'[^\n]*featureFlag: flagAdminPayment/)
    expect(componentSource).toMatch(/path: '\/admin\/orders', label: t\('nav\.orderManagement'\)[^\n]*featureFlag: flagAdminPayment/)
    expect(componentSource).toMatch(/path: '\/admin\/orders\/plans'[^\n]*featureFlag: flagAdminPayment/)
  })

  it('groups monitoring entries and keeps audit logs hidden in simple mode', () => {
    expect(componentSource).toMatch(/path: '\/admin\/monitoring'[\s\S]*?label: t\('nav\.monitoringLogs'\)/)
    expect(componentSource).toMatch(/path: '\/admin\/ops'[^\n]*featureFlag: flagOpsMonitoring/)
    expect(componentSource).toContain("{ path: '/admin/usage', label: t('nav.usage'), icon: ChartIcon }")
    expect(componentSource).toMatch(/path: '\/admin\/audit-logs'[^\n]*hideInSimpleMode: true/)
  })

  it('drops empty groups and filters child entries in simple mode', () => {
    expect(componentSource).toContain('if (children.length > 0) {')
    expect(componentSource).toContain('return authStore.isSimpleMode ? filterSimpleModeItems(visible) : visible')
    expect(componentSource).toContain('const filtered = filterSimpleModeItems(visible)')
  })
})
