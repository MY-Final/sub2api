import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import TokenActivityCard from '../TokenActivityCard.vue'

const { getDashboardTrend } = vi.hoisted(() => ({
  getDashboardTrend: vi.fn(),
}))

vi.mock('@/api/usage', () => ({
  usageAPI: { getDashboardTrend },
}))

vi.mock('@/utils/format', () => ({
  formatCompactNumber: (num: number) => String(num),
  formatNumberLocaleString: (num: number) => String(num),
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, string>) =>
        params?.value != null ? `${params.date}: ${params.value} tokens` : key,
      locale: { value: 'en' },
    }),
  }
})

function trendPoint(date: string, total_tokens: number) {
  return {
    date,
    requests: 1,
    input_tokens: 0,
    output_tokens: 0,
    cache_creation_tokens: 0,
    cache_read_tokens: 0,
    total_tokens,
    cost: 0,
    actual_cost: 0,
  }
}

describe('TokenActivityCard', () => {
  beforeEach(() => {
    getDashboardTrend.mockReset()
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 11, 16, 15, 0, 0))
  })

  it('renders the calendar with totals for today after loading trend ranges', async () => {
    getDashboardTrend.mockImplementation(async ({ end_date }: { end_date: string }) =>
      end_date === '2026-12-16'
        ? { trend: [trendPoint('2026-12-16', 500), trendPoint('2026-12-15', 300)], start_date: '', end_date: '', granularity: 'day' }
        : { trend: [], start_date: '', end_date: '', granularity: 'day' }
    )
    const wrapper = mount(TokenActivityCard, { attachTo: document.body })
    vi.useRealTimers()
    await flushPromises()
    await flushPromises()

    expect(wrapper.find('[data-testid="token-activity-card"]').exists()).toBe(true)
    const todayCell = wrapper.find('[data-level="4"]')
    expect(todayCell.exists()).toBe(true)
    expect(todayCell.attributes('title')).toContain('500 tokens')
    expect(wrapper.text()).toContain('500')
    wrapper.unmount()
  })

  it('shows retry when loading fails', async () => {
    getDashboardTrend.mockRejectedValue(new Error('boom'))
    const wrapper = mount(TokenActivityCard, { attachTo: document.body })
    vi.useRealTimers()
    await flushPromises()
    await flushPromises()

    expect(wrapper.text()).toContain('profile.tokenActivity.loadFailed')
    expect(wrapper.find('button').exists()).toBe(true)
    wrapper.unmount()
  })
})
