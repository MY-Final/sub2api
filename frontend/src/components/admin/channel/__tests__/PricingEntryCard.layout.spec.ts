import { flushPromises, shallowMount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import PricingEntryCard from '../PricingEntryCard.vue'
import type { IntervalFormEntry, PricingFormEntry } from '../types'
import channelsAPI from '@/api/admin/channels'

vi.mock('@/api/admin/channels', () => ({
  default: { getModelDefaultPricing: vi.fn() },
}))

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const getModelDefaultPricing = vi.mocked(channelsAPI.getModelDefaultPricing)

function createInterval(overrides: Partial<IntervalFormEntry> = {}): IntervalFormEntry {
  return {
    min_tokens: 0,
    max_tokens: 128000,
    tier_label: '',
    input_price: 2,
    output_price: 8,
    cache_write_price: null,
    cache_write_1h_price: null,
    cache_write_12h_price: null,
    cache_read_price: null,
    input_multiplier: null,
    output_multiplier: null,
    cache_write_multiplier: null,
    cache_read_multiplier: null,
    per_request_price: null,
    sort_order: 0,
    ...overrides,
  }
}

function createEntry(overrides: Partial<PricingFormEntry> = {}): PricingFormEntry {
  return {
    models: [],
    billing_mode: 'token',
    input_price: null,
    output_price: null,
    cache_write_price: null,
    cache_write_1h_price: null,
    cache_write_12h_price: null,
    cache_read_price: null,
    fast_multiplier: null,
    flex_multiplier: null,
    ultrafast_multiplier: null,
    reasoning_effort_multipliers: null,
    image_input_price: null,
    image_output_price: null,
    per_request_price: null,
    intervals: [],
    time_pricing: {
      timezone: 'Asia/Shanghai',
      weekdays_only: false,
      periods: [],
    },
    ...overrides,
  }
}

async function expandCard(wrapper: ReturnType<typeof shallowMount>) {
  const toggle = wrapper.get('[data-testid="pricing-entry-toggle"]')
  if (toggle.attributes('aria-expanded') === 'false') {
    await toggle.trigger('click')
  }
}

async function openSection(
  wrapper: ReturnType<typeof shallowMount>,
  section: 'more-prices' | 'multipliers' | 'intervals' | 'time' | 'reasoning'
) {
  await expandCard(wrapper)
  const toggle = wrapper.get(`[data-testid="pricing-${section}-toggle"]`)
  if (toggle.attributes('aria-expanded') === 'false') {
    await toggle.trigger('click')
  }
}

describe('PricingEntryCard pricing overview', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getModelDefaultPricing.mockResolvedValue({ found: false })
  })

  it('shows prices and configured rule badges in the collapsed summary', () => {
    const entry = createEntry({
      models: ['deepseek-v4-flash', 'deepseek-v4-pro'],
      input_price: '1',
      output_price: '5',
      cache_read_price: '0.02',
      cache_write_price: '0.2',
      fast_multiplier: 2,
      intervals: [createInterval()],
      reasoning_effort_multipliers: { high: 1.5 },
      time_pricing: {
        timezone: 'Asia/Shanghai',
        weekdays_only: false,
        periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: '1.20' }],
      },
    })
    const wrapper = shallowMount(PricingEntryCard, {
      props: {
        entry,
        enableTimePricing: true,
        enableTierMultipliers: true,
      },
    })

    expect(wrapper.get('[data-testid="pricing-entry-toggle"]').attributes('aria-expanded')).toBe('false')
    expect(wrapper.get('.collapsible-content').attributes('aria-hidden')).toBe('true')
    expect(wrapper.text()).toContain('deepseek-v4-flash')
    expect(wrapper.text()).toContain('deepseek-v4-pro')
    expect(wrapper.text()).toContain('$1')
    expect(wrapper.text()).toContain('$5')
    expect(wrapper.text()).toContain('$0.02')
    expect(wrapper.text()).toContain('$/MTok')
    for (const key of [
      'admin.channels.form.summaryMorePrices',
      'admin.channels.form.summaryMultipliers',
      'admin.channels.form.summaryIntervals',
      'admin.channels.form.summaryTimePricing',
      'admin.channels.form.summaryReasoning',
    ]) {
      expect(wrapper.text()).toContain(key)
    }
    expect(wrapper.find('[data-testid="pricing-more-prices"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="pricing-intervals-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="reasoning-effort-multipliers"]').exists()).toBe(false)
  })

  it('keeps base prices visible and opens secondary and advanced sections on demand', async () => {
    const wrapper = shallowMount(PricingEntryCard, {
      props: {
        entry: createEntry(),
        enableTimePricing: true,
        enableTierMultipliers: true,
      },
    })

    expect(wrapper.get('[data-testid="pricing-entry-toggle"]').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-price-field="input_price"]').exists()).toBe(true)
    expect(wrapper.find('[data-price-field="output_price"]').exists()).toBe(true)
    expect(wrapper.find('[data-price-field="cache_read_price"]').exists()).toBe(true)
    expect(wrapper.find('[data-price-field="cache_write_price"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="pricing-multipliers-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="pricing-intervals-section"]').exists()).toBe(false)
    expect(wrapper.findComponent({ name: 'TimePricingSection' }).exists()).toBe(false)
    expect(wrapper.find('[data-testid="reasoning-effort-multipliers"]').exists()).toBe(false)

    await wrapper.get('[data-testid="pricing-more-prices-toggle"]').trigger('click')
    expect(wrapper.find('[data-price-field="cache_write_price"]').exists()).toBe(true)
    expect(wrapper.find('[data-price-field="image_input_price"]').exists()).toBe(true)
    expect(wrapper.find('[data-price-field="image_output_price"]').exists()).toBe(true)

    await wrapper.get('[data-testid="pricing-multipliers-toggle"]').trigger('click')
    expect(wrapper.findComponent({ name: 'IntervalRow' }).exists()).toBe(false)
    expect(wrapper.find('[data-price-field="fast_multiplier"]').exists()).toBe(true)
    expect(wrapper.find('[data-price-field="flex_multiplier"]').exists()).toBe(true)

    await wrapper.get('[data-testid="pricing-intervals-toggle"]').trigger('click')
    expect(wrapper.find('[data-testid="pricing-intervals-section"]').exists()).toBe(true)
    const addInterval = wrapper.findAll('[data-testid="pricing-intervals-section"] button')
      .find(button => button.text().startsWith('+'))!
    await addInterval.trigger('click')
    const updated = wrapper.emitted('update')!.at(-1)![0] as PricingFormEntry
    expect(updated.intervals).toHaveLength(1)

    await wrapper.get('[data-testid="pricing-time-toggle"]').trigger('click')
    expect(wrapper.findComponent({ name: 'TimePricingSection' }).exists()).toBe(true)

    await wrapper.get('[data-testid="pricing-reasoning-toggle"]').trigger('click')
    expect(wrapper.findAll('[data-reasoning-effort]')).toHaveLength(7)
  })

  it.each([
    ['anthropic', ['cache_write_1h_price'], 'cache_write_12h_price'],
    ['openai', ['cache_write_12h_price'], 'cache_write_1h_price'],
  ] as const)('shows the %s cache write fields in more prices', async (platform, visible, hidden) => {
    const wrapper = shallowMount(PricingEntryCard, {
      props: { entry: createEntry(), platform },
    })
    await openSection(wrapper, 'more-prices')

    for (const field of visible) {
      expect(wrapper.find(`[data-price-field="${field}"]`).exists()).toBe(true)
    }
    expect(wrapper.find(`[data-price-field="${hidden}"]`).exists()).toBe(false)
  })

  it('hides token intervals when requested while keeping request tiers available', async () => {
    const tokenWrapper = shallowMount(PricingEntryCard, {
      props: { entry: createEntry(), hideTokenIntervals: true },
    })
    expect(tokenWrapper.find('[data-testid="pricing-intervals-toggle"]').exists()).toBe(false)

    const requestWrapper = shallowMount(PricingEntryCard, {
      props: {
        entry: createEntry({ billing_mode: 'per_request', per_request_price: '0.25' }),
        hideTokenIntervals: true,
      },
    })
    expect(requestWrapper.text()).toContain('$0.25')
    expect(requestWrapper.text()).toContain('admin.channels.form.perRequestUnit')
    expect(requestWrapper.find('[data-price-field="per_request_price"]').exists()).toBe(true)
    await openSection(requestWrapper, 'intervals')
    expect(requestWrapper.text()).toContain('admin.channels.form.requestTiers')
    expect(requestWrapper.find('[data-testid="pricing-intervals-section"]').exists()).toBe(true)
  })

  it.each([
    ['per_request', '0.25', 'perRequestUnit'],
    ['image', '0.04', 'imageUnit'],
    ['video', '0.08', 'videoUnit'],
  ] as const)('shows the %s price unit in the summary', (billingMode, price, unitKey) => {
    const wrapper = shallowMount(PricingEntryCard, {
      props: {
        entry: createEntry({
          billing_mode: billingMode,
          per_request_price: price,
        }),
      },
    })
    expect(wrapper.text()).toContain(`$${price}`)
    expect(wrapper.text()).toContain(`admin.channels.form.${unitKey}`)
  })

  it('fills model default prices on explicit request and preserves custom reasoning multipliers', async () => {
    getModelDefaultPricing.mockResolvedValue({
      found: true,
      input_price: 1e-6,
      output_price: 5e-6,
      cache_write_price: 0.2e-6,
      cache_read_price: 0.1e-6,
      reasoning_effort_multipliers: { max: 2 },
    })
    const entry = createEntry({
      models: ['deepseek-v4-flash'],
      reasoning_effort_multipliers: { high: 0.5 },
    })
    const wrapper = shallowMount(PricingEntryCard, { props: { entry } })
    await expandCard(wrapper)
    await wrapper.get('[data-testid="apply-model-default-pricing"]').trigger('click')
    await flushPromises()

    expect(getModelDefaultPricing).toHaveBeenCalledWith('deepseek-v4-flash')
    expect(wrapper.emitted('update')!.at(-1)![0]).toMatchObject({
      input_price: 1,
      output_price: 5,
      cache_write_price: 0.2,
      cache_read_price: 0.1,
      reasoning_effort_multipliers: { high: 0.5 },
    })
    expect(wrapper.text()).toContain('admin.channels.form.defaultPricingApplied')
  })

  it('reports a missing model default without overwriting the draft', async () => {
    const wrapper = shallowMount(PricingEntryCard, {
      props: { entry: createEntry({ models: ['unknown-model'] }) },
    })
    await expandCard(wrapper)
    await wrapper.get('[data-testid="apply-model-default-pricing"]').trigger('click')
    await flushPromises()

    expect(wrapper.emitted('update')).toBeUndefined()
    expect(wrapper.text()).toContain('admin.channels.form.defaultPricingNotFound')
  })

  it('offers default price filling only for a single token-priced model', async () => {
    const multipleModels = shallowMount(PricingEntryCard, {
      props: { entry: createEntry({ models: ['model-a', 'model-b'] }) },
    })
    expect(multipleModels.find('[data-testid="apply-model-default-pricing"]').exists()).toBe(false)

    const requestPricing = shallowMount(PricingEntryCard, {
      props: {
        entry: createEntry({
          models: ['model-a'],
          billing_mode: 'per_request',
        }),
      },
    })
    expect(requestPricing.find('[data-testid="apply-model-default-pricing"]').exists()).toBe(false)
  })
})
