import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

import AccountBulkActionsBar from '../AccountBulkActionsBar.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key
  })
}))

describe('AccountBulkActionsBar', () => {
  it('allows selecting all results before any row is selected', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      attachTo: document.body,
      props: {
        selectedIds: [],
        totalResults: 45,
        selectingAll: false,
        allResultsSelected: false
      }
    })

    const button = Array.from(document.body.querySelectorAll('button')).find(item =>
      item.textContent!.includes('admin.accounts.bulkActions.selectAllResults')
    )

    expect(button).toBeDefined()
    button!.click()
    expect(wrapper.emitted('select-all-results')).toHaveLength(1)
    wrapper.unmount()
  })

  it('preserves the upstream billing probe action from v0.1.166', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      attachTo: document.body,
      props: {
        selectedIds: [1],
        totalResults: 45,
        selectingAll: false,
        allResultsSelected: false
      }
    })

    const button = Array.from(document.body.querySelectorAll('button')).find(item =>
      item.textContent!.includes('admin.accounts.bulkActions.probeUpstreamBilling')
    )

    expect(button).toBeDefined()
    button!.click()
    expect(wrapper.emitted('probe-upstream-billing')).toHaveLength(1)
    wrapper.unmount()
  })
})


