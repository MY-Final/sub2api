import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import InviteCodesView from '../InviteCodesView.vue'
import type { InviteCode } from '@/types/inviteCode'

const {
  listMock,
  createMock,
  updateMock,
  deleteMock,
  listClaimsMock,
  showErrorMock,
  showSuccessMock
} = vi.hoisted(() => ({
  listMock: vi.fn(),
  createMock: vi.fn(),
  updateMock: vi.fn(),
  deleteMock: vi.fn(),
  listClaimsMock: vi.fn(),
  showErrorMock: vi.fn(),
  showSuccessMock: vi.fn()
}))

vi.mock('@/api/admin/inviteCodes', () => ({
  inviteCodesAPI: {
    list: listMock,
    getById: vi.fn(),
    create: createMock,
    update: updateMock,
    delete: deleteMock,
    listClaims: listClaimsMock
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError: showErrorMock,
    showSuccess: showSuccessMock
  })
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard: vi.fn().mockResolvedValue(true)
  })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

const sampleCode: InviteCode = {
  id: 1,
  code: 'winter-2026',
  name: '冬季活动',
  campaign_tag: 'winter',
  remark: '',
  enabled: true,
  max_claims: 100,
  claimed_count: 2,
  remaining_claims: 98,
  unlimited: false,
  starts_at: null,
  ends_at: null,
  invitee_bonus_reward: '5.00000000',
  inviter_bonus_reward: '2.00000000',
  inviter_user_id: null,
  inviter_username: '',
  created_by: 1,
  created_by_username: 'admin',
  created_at: '2026-12-16T00:00:00Z',
  updated_at: '2026-12-16T00:00:00Z'
}

const baseSummary = {
  total_codes: 5,
  enabled_count: 4,
  total_claimed: 12,
  unlimited_count: 1
}

const DataTableStub = defineComponent({
  props: {
    data: { type: Array, default: () => [] }
  },
  template: `
    <div data-test="table">
      <div v-for="row in data" :key="row.id" data-test="row">
        <slot name="cell-actions" :row="row" :value="undefined" />
      </div>
    </div>
  `
})

const PaginationStub = defineComponent({
  props: ['page', 'total', 'pageSize'],
  emits: ['update:page', 'update:pageSize'],
  template: `
    <div>
      <button data-test="next-page" @click="$emit('update:page', 2)">next</button>
      <span data-test="page-value">{{ page }}</span>
    </div>
  `
})

const SelectStub = defineComponent({
  props: ['modelValue', 'options'],
  emits: ['update:modelValue', 'change'],
  template: `
    <select
      data-test="enabled-filter"
      :value="modelValue"
      @change="$emit('update:modelValue', $event.target.value); $emit('change', $event.target.value)"
    >
      <option v-for="option in options" :key="String(option.value)" :value="option.value">
        {{ option.label }}
      </option>
    </select>
  `
})

const ConfirmDialogStub = defineComponent({
  props: { show: { type: Boolean, default: false } },
  emits: ['confirm', 'cancel'],
  template: `
    <button v-if="show" data-test="confirm-delete" @click="$emit('confirm')">confirm</button>
  `
})

function mountView() {
  return mount(InviteCodesView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template:
            '<div><slot name="actions" /><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>'
        },
        InviteCodeSummaryCards: true,
        InviteCodeFormDialog: true,
        InviteCodeClaimsDialog: true,
        DataTable: DataTableStub,
        Pagination: PaginationStub,
        Select: SelectStub,
        ConfirmDialog: ConfirmDialogStub,
        EmptyState: true,
        Icon: true
      }
    }
  })
}

let wrapper: ReturnType<typeof mountView> | null = null

beforeEach(() => {
  vi.clearAllMocks()
  listMock.mockImplementation(async (page: number, pageSize: number) => ({
    items: [sampleCode],
    total: 50,
    page,
    page_size: pageSize,
    pages: 3,
    summary: baseSummary
  }))
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('InviteCodesView', () => {
  it('filters from page one and sends trimmed keyword, enabled, campaign tag and dates', async () => {
    vi.useFakeTimers()
    try {
      wrapper = mountView()
      await flushPromises()

      expect(listMock).toHaveBeenCalledTimes(1)
      await wrapper.get('[data-test="next-page"]').trigger('click')
      await flushPromises()
      expect(listMock.mock.lastCall?.[0]).toBe(2)

      await wrapper.get('#invite-code-filter-keyword').setValue('  winter  ')
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()

      expect(listMock.mock.lastCall?.[0]).toBe(1)
      expect(listMock.mock.lastCall?.[2]).toMatchObject({ keyword: 'winter' })
      expect(wrapper.get('[data-test="page-value"]').text()).toBe('1')

      await wrapper.get('[data-test="enabled-filter"]').setValue('false')
      await flushPromises()
      expect(listMock.mock.lastCall?.[2]).toMatchObject({ enabled: false })

      await wrapper.get('#invite-code-filter-campaign-tag').setValue('  winter-tag ')
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()
      expect(listMock.mock.lastCall?.[2]).toMatchObject({ campaign_tag: 'winter-tag' })

      await wrapper.get('#invite-code-filter-start').setValue('2026-12-01')
      await wrapper.get('#invite-code-filter-start').trigger('change')
      await flushPromises()
      await wrapper.get('#invite-code-filter-end').setValue('2026-12-31')
      await wrapper.get('#invite-code-filter-end').trigger('change')
      await flushPromises()

      expect(listMock.mock.lastCall?.[2]).toMatchObject({
        start_at: '2026-12-01',
        end_at: '2026-12-31',
        timezone: expect.any(String)
      })
    } finally {
      vi.useRealTimers()
    }
  })

  it('shows the explicit has-claims message when deleting a claimed invite code is rejected', async () => {
    deleteMock.mockRejectedValueOnce({
      reason: 'INVITE_CODE_HAS_CLAIMS',
      message: 'server message'
    })
    wrapper = mountView()
    await flushPromises()

    await wrapper.get('button[title="common.delete"]').trigger('click')
    await wrapper.get('[data-test="confirm-delete"]').trigger('click')
    await flushPromises()

    expect(deleteMock).toHaveBeenCalledWith(1)
    expect(showErrorMock).toHaveBeenCalledWith(
      'admin.inviteCodes.errors.INVITE_CODE_HAS_CLAIMS'
    )
  })
})
