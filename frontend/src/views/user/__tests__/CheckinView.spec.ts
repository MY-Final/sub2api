import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CheckinStatus } from '@/api/user'
import type { PublicSettings } from '@/types'
import CheckinView from '@/views/user/CheckinView.vue'

const mocks = vi.hoisted(() => ({
  getCheckinStatus: vi.fn(),
  checkin: vi.fn(),
  app: {
    cachedPublicSettings: null as PublicSettings | null,
    fetchPublicSettings: vi.fn(),
    showSuccess: vi.fn(),
    showInfo: vi.fn(),
    showError: vi.fn(),
    showWarning: vi.fn(),
  },
  auth: {
    user: { balance: 0 },
    refreshUser: vi.fn(),
  },
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

vi.mock('@/api/user', () => ({
  userAPI: {
    getCheckinStatus: mocks.getCheckinStatus,
    checkin: mocks.checkin,
  },
}))

vi.mock('@/stores', () => ({
  useAppStore: () => mocks.app,
  useAuthStore: () => mocks.auth,
}))

function statusFixture(checkedInToday = false): CheckinStatus {
  return {
    enabled: true,
    min_amount: 0.5,
    max_amount: 2,
    stats: {
      today: '2026-12-16',
      checked_in_today: checkedInToday,
      current_streak: 1,
      total_checkins: 1,
      total_amount: 1,
      checkin_count: 1,
      records: [{ checkin_date: '2026-12-16', amount: 1 }],
    },
  }
}

function publicSettings(overrides: Partial<PublicSettings> = {}): PublicSettings {
  return {
    checkin_enabled: true,
    checkin_turnstile_enabled: true,
    turnstile_enabled: false,
    tencent_captcha_enabled: false,
    aliyun_captcha_enabled: false,
    ...overrides,
  } as PublicSettings
}

async function mountView() {
  const wrapper = mount(CheckinView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        CheckinCalendar: true,
        EmptyState: true,
        Icon: true,
        CheckinDialog: { template: '<div data-testid="checkin-dialog" />' },
      },
    },
  })
  await flushPromises()
  return wrapper
}

describe('CheckinView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.app.cachedPublicSettings = publicSettings()
    mocks.auth.refreshUser.mockResolvedValue(undefined)
    mocks.getCheckinStatus.mockResolvedValue(statusFixture())
  })

  it('未开启验证码时点击一次直接签到并刷新状态', async () => {
    mocks.checkin.mockResolvedValue({ checkin_date: '2026-12-16', amount: 1.2 })
    const wrapper = await mountView()

    await wrapper.get('[data-testid="checkin-action"]').trigger('click')
    await flushPromises()

    expect(mocks.checkin).toHaveBeenCalledTimes(1)
    expect(mocks.checkin).toHaveBeenCalledWith({})
    expect(mocks.app.showSuccess).toHaveBeenCalledTimes(1)
    expect(mocks.getCheckinStatus).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[data-testid="checkin-dialog"]').exists()).toBe(false)
  })

  it('开启验证码时点击打开验证窗口，不直接发起签到请求', async () => {
    mocks.app.cachedPublicSettings = publicSettings({
      turnstile_enabled: true,
      turnstile_site_key: 'site-key',
    })
    const wrapper = await mountView()

    await wrapper.get('[data-testid="checkin-action"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="checkin-dialog"]').exists()).toBe(true)
    expect(mocks.checkin).not.toHaveBeenCalled()
  })

  it('接口返回 409 时提示今日已签到并刷新状态', async () => {
    mocks.checkin.mockRejectedValue({ status: 409, message: 'already checked in' })
    const wrapper = await mountView()

    await wrapper.get('[data-testid="checkin-action"]').trigger('click')
    await flushPromises()

    expect(mocks.app.showInfo).toHaveBeenCalledWith('checkin.checkedToday')
    expect(mocks.getCheckinStatus).toHaveBeenCalledTimes(2)
  })
})
