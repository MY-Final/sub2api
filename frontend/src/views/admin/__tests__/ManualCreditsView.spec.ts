import { mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { describe, expect, it } from 'vitest'
import ManualCreditsView from '../ManualCreditsView.vue'

const AppLayoutStub = defineComponent({
  template: '<div data-test="app-layout"><slot /></div>',
})

const ManualCreditWorkspaceStub = defineComponent({
  template: '<div data-test="manual-credit-workspace" />',
})

describe('ManualCreditsView', () => {
  it('renders manual credits in the admin layout', () => {
    const wrapper = mount(ManualCreditsView, {
      global: {
        stubs: {
          AppLayout: AppLayoutStub,
          ManualCreditWorkspace: ManualCreditWorkspaceStub,
        },
      },
    })

    expect(wrapper.find('[data-test="app-layout"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="manual-credit-workspace"]').exists()).toBe(true)
  })
})
