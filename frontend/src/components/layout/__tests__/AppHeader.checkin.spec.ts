import { beforeEach, describe, expect, it, vi } from 'vitest'
import { RouterLinkStub, shallowMount } from '@vue/test-utils'

import AppHeader from '../AppHeader.vue'

const {
  appStore,
  authStore,
  adminSettingsStore,
  onboardingStore,
  routeState,
  routerPush,
} = vi.hoisted(() => ({
  appStore: {
    cachedPublicSettings: {} as Record<string, unknown>,
    contactInfo: '',
    docUrl: '',
    toggleMobileSidebar: vi.fn(),
  },
  authStore: {
    user: null as {
      email?: string
      username?: string
      role?: string
      balance?: number
      frozen_balance?: number
      paid_balance?: number
      bonus_balance?: number
      frozen_paid_balance?: number
      frozen_bonus_balance?: number
      avatar_url?: string
    } | null,
    isAdmin: false,
    isSimpleMode: false,
    logout: vi.fn(),
  },
  adminSettingsStore: {
    customMenuItems: [] as Array<{ id: string; label: string }>,
  },
  onboardingStore: {
    replay: vi.fn(),
  },
  routeState: {
    name: 'Checkin',
    params: {},
    meta: {
      titleKey: 'checkin.title',
      descriptionKey: 'checkin.description',
    },
  },
  routerPush: vi.fn(),
}))

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAuthStore: () => authStore,
  useOnboardingStore: () => onboardingStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('@/stores/adminSettings', () => ({
  useAdminSettingsStore: () => adminSettingsStore,
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: routerPush }),
  useRoute: () => routeState,
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

function mountHeader(settings: Record<string, unknown> = {}) {
  appStore.cachedPublicSettings = {
    subscription_enabled: false,
    model_plaza_enabled: false,
    ...settings,
  }

  return shallowMount(AppHeader, {
    global: {
      stubs: {
        RouterLink: RouterLinkStub,
      },
    },
  })
}

function findCheckinLink(wrapper: ReturnType<typeof mountHeader>) {
  return wrapper
    .findAllComponents(RouterLinkStub)
    .find((link) => link.props('to') === '/checkin')
}

describe('AppHeader daily check-in entry', () => {
  beforeEach(() => {
    authStore.user = {
      email: 'user@example.com',
      username: 'user',
      role: 'user',
      balance: 10,
      frozen_balance: 0,
      paid_balance: 10,
      bonus_balance: 0,
      frozen_paid_balance: 0,
      frozen_bonus_balance: 0,
      avatar_url: '',
    }
    authStore.isAdmin = false
    authStore.isSimpleMode = false
    adminSettingsStore.customMenuItems = []
    routerPush.mockClear()
  })

  it('shows the daily check-in entry in the header for authenticated users', () => {
    const wrapper = mountHeader({ checkin_enabled: true })
    const link = findCheckinLink(wrapper)

    expect(link).toBeDefined()
    expect(link?.attributes('data-testid')).toBe('header-checkin-link')
    expect(link?.attributes('title')).toBe('checkin.title')
    expect(link?.attributes('aria-label')).toBe('checkin.title')
    expect(link?.text()).toBe('checkin.title')

    wrapper.unmount()
  })

  it('hides the daily check-in entry when the feature flag is disabled', () => {
    const wrapper = mountHeader({ checkin_enabled: false })

    expect(findCheckinLink(wrapper)).toBeUndefined()

    wrapper.unmount()
  })

  it('hides the daily check-in entry for anonymous users', () => {
    authStore.user = null
    const wrapper = mountHeader({ checkin_enabled: true })

    expect(findCheckinLink(wrapper)).toBeUndefined()

    wrapper.unmount()
  })
})
