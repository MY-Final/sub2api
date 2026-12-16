import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import BulkActionsBar from '../BulkActionsBar.vue'

function mountBar(props: Record<string, unknown>) {
  return mount(BulkActionsBar, {
    props: { label: 'selected', clearLabel: 'Clear selection', ...props },
    slots: { default: '<button data-test="slot-action">Act</button>' },
    attachTo: document.body,
  })
}

describe('BulkActionsBar', () => {
  it('renders nothing when count is zero and visible is not set', () => {
    const wrapper = mountBar({ count: 0 })
    expect(document.body.querySelector('[data-test="slot-action"]')).toBeNull()
    wrapper.unmount()
  })

  it('shows count, label and slot actions when items are selected', async () => {
    const wrapper = mountBar({ count: 3 })
    const action = document.body.querySelector<HTMLButtonElement>('[data-test="slot-action"]')
    expect(action).not.toBeNull()
    expect(document.body.textContent).toContain('3')
    expect(document.body.textContent).toContain('selected')
    await action!.click()
    wrapper.unmount()
  })

  it('emits clear from the clear button and Escape key', async () => {
    const wrapper = mountBar({ count: 2 })
    const clearButton = document.body.querySelector<HTMLButtonElement>('[aria-label="Clear selection"]')
    clearButton!.click()
    const toolbar = document.body.querySelector('[role="toolbar"]')!
    toolbar.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    expect(wrapper.emitted('clear')).toHaveLength(2)
    wrapper.unmount()
  })

  it('stays visible with zero count when visible is true', () => {
    const wrapper = mountBar({ count: 0, visible: true })
    expect(document.body.querySelector('[data-test="slot-action"]')).not.toBeNull()
    expect(document.body.querySelector('[aria-label="Clear selection"]')).toBeNull()
    wrapper.unmount()
  })
})
