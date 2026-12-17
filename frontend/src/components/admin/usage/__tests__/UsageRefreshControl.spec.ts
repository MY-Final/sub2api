import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent } from 'vue'

import UsageRefreshControl from '../UsageRefreshControl.vue'

const messages: Record<string, string> = {
  'usage.refreshMode.label': 'Refresh mode',
  'usage.refreshMode.live': 'Live refresh',
  'usage.refreshMode.off': 'Off',
  'usage.refreshMode.interval': 'Every {seconds}s',
  'usage.refreshMode.connected': 'Live refresh connected',
  'usage.refreshMode.connecting': 'Live refresh connecting',
  'usage.refreshMode.reconnecting': 'Live refresh reconnecting',
  'usage.refreshMode.paused': 'Live refresh paused',
  'usage.refreshMode.auto': 'Auto refresh every {seconds}s',
}

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) => {
        const template = messages[key] ?? key
        return Object.entries(params ?? {}).reduce(
          (result, [name, value]) => result.replace(`{${name}}`, String(value)),
          template
        )
      },
    }),
  }
})

const SelectStub = defineComponent({
  name: 'SelectStub',
  props: ['modelValue', 'options', 'ariaLabel'],
  emits: ['update:modelValue'],
  template: `
    <button class="select-stub" @click="$emit('update:modelValue', '10')">
      <slot name="selected" />
    </button>
  `,
})

const mountControl = (mode: 'live' | 'off' | '5' | '10' | '30', status: 'off' | 'paused' | 'auto' | 'connecting' | 'connected' | 'reconnecting') => (
  mount(UsageRefreshControl, {
    props: { mode, status },
    global: {
      stubs: { Select: SelectStub },
    },
  })
)

describe('UsageRefreshControl', () => {
  it('renders all refresh modes and emits mode changes', async () => {
    const wrapper = mountControl('live', 'connected')
    const select = wrapper.findComponent(SelectStub)
    expect(select.props('options').map((option: { value: string }) => option.value)).toEqual([
      'live',
      'off',
      '5',
      '10',
      '30',
    ])
    expect(select.props('ariaLabel')).toBe('Refresh mode')
    expect(wrapper.text()).toContain('Live refresh')
    expect(wrapper.find('.bg-emerald-500').exists()).toBe(true)
    expect(wrapper.get('[role="status"]').text()).toBe('Live refresh connected')

    await select.trigger('click')
    expect(wrapper.emitted('update:mode')?.[0]).toEqual(['10'])
  })

  it('shows reconnecting, paused, off, and fixed-interval states', () => {
    const reconnecting = mountControl('live', 'reconnecting')
    expect(reconnecting.find('.bg-amber-500.animate-pulse').exists()).toBe(true)
    expect(reconnecting.get('[role="status"]').text()).toBe('Live refresh reconnecting')

    const paused = mountControl('live', 'paused')
    expect(paused.find('.bg-gray-300').exists()).toBe(true)
    expect(paused.get('[role="status"]').text()).toBe('Live refresh paused')

    const off = mountControl('off', 'off')
    expect(off.get('[role="status"]').text()).toBe('Off')

    const interval = mountControl('5', 'auto')
    expect(interval.text()).toContain('Every 5s')
    expect(interval.find('.bg-primary-500').exists()).toBe(true)
    expect(interval.get('[role="status"]').text()).toBe('Auto refresh every 5s')
  })
})
