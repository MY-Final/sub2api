import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import RedeemView from '../RedeemView.vue'

const {
  listRedeemCodes,
  getRedeemStats,
  generateRedeemCodes,
  deleteRedeemCode,
  batchDeleteRedeemCodes,
  batchUpdateRedeemCodes,
  exportRedeemCodes,
  getAllGroups,
  copyToClipboard,
  showSuccess,
  showError,
  showInfo
} = vi.hoisted(() => ({
  listRedeemCodes: vi.fn(),
  getRedeemStats: vi.fn(),
  generateRedeemCodes: vi.fn(),
  deleteRedeemCode: vi.fn(),
  batchDeleteRedeemCodes: vi.fn(),
  batchUpdateRedeemCodes: vi.fn(),
  exportRedeemCodes: vi.fn(),
  getAllGroups: vi.fn(),
  copyToClipboard: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
  showInfo: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    redeem: {
      list: listRedeemCodes,
      generate: generateRedeemCodes,
      delete: deleteRedeemCode,
      batchDelete: batchDeleteRedeemCodes,
      batchUpdate: batchUpdateRedeemCodes,
      getStats: getRedeemStats,
      exportCodes: exportRedeemCodes
    },
    groups: {
      getAll: getAllGroups
    }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess,
    showError,
    showInfo
  })
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copied: { value: false },
    copyToClipboard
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

const DataTableStub = {
  props: {
    columns: { type: Array, default: () => [] },
    data: { type: Array, default: () => [] },
    selectedKeys: { type: Array, default: () => [] },
    selectable: Boolean
  },
  emits: ['sort', 'update:selectedKeys', 'selectionChange'],
  setup(
    props: {
      selectedKeys: number[]
      data: Array<{ id: number }>
    },
    { emit }: { emit: (event: string, ...args: unknown[]) => void }
  ) {
    const isSelected = (row: { id: number }) => props.selectedKeys.includes(row.id)
    const toggleRow = (row: { id: number }, event: Event) => {
      const checked = (event.target as HTMLInputElement).checked
      const next = new Set(props.selectedKeys)
      if (checked) next.add(row.id)
      else next.delete(row.id)
      emit('update:selectedKeys', Array.from(next))
    }
    const toggleAll = (event: Event) => {
      const checked = (event.target as HTMLInputElement).checked
      emit('update:selectedKeys', checked ? props.data.map((row) => row.id) : [])
    }
    return { isSelected, toggleRow, toggleAll }
  },
  template: `
    <div>
      <div data-test="selected-keys">{{ (selectedKeys || []).join(',') }}</div>
      <table>
        <thead>
          <tr>
            <th v-if="selectable">
              <input data-test="select-all" type="checkbox" @change="toggleAll" />
            </th>
            <th v-for="column in columns" :key="column.key">
              <slot :name="'header-' + column.key" :column="column">{{ column.label }}</slot>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in data" :key="row.id">
            <td v-if="selectable">
              <input
                data-test="select-row"
                type="checkbox"
                :checked="isSelected(row)"
                @change="toggleRow(row, $event)"
              />
            </td>
            <td v-for="column in columns" :key="column.key">
              <slot :name="'cell-' + column.key" :row="row" :value="row[column.key]">
                {{ row[column.key] }}
              </slot>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  `
}

const SelectStub = {
  props: ['modelValue', 'options'],
  emits: ['update:modelValue', 'change'],
  setup(
    props: { options: Array<{ value: unknown; label: string }> },
    { emit }: { emit: (event: string, ...args: unknown[]) => void }
  ) {
    const onChange = (event: Event) => {
      const raw = (event.target as HTMLSelectElement).value
      const option = props.options.find((item) => String(item.value ?? '') === raw)
      const value = option ? option.value : raw
      emit('update:modelValue', value)
      emit('change', value, option ?? null)
    }
    return { onChange }
  },
  template: `
    <select v-bind="$attrs" :value="modelValue ?? ''" @change="onChange">
      <option v-for="option in options" :key="String(option.value ?? '')" :value="option.value ?? ''">
        {{ option.label }}
      </option>
    </select>
  `
}

const ConfirmDialogStub = {
  props: ['show', 'title', 'message'],
  emits: ['confirm', 'cancel'],
  template: `
    <div v-if="show" data-test="confirm-dialog">
      <button type="button" data-test="confirm-action" @click="$emit('confirm')">confirm</button>
      <button type="button" data-test="cancel-action" @click="$emit('cancel')">cancel</button>
    </div>
  `
}

const mountView = () =>
  mount(RedeemView, {
    attachTo: document.body,
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template:
            '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>'
        },
        DataTable: DataTableStub,
        Pagination: true,
        ConfirmDialog: ConfirmDialogStub,
        Select: SelectStub,
        GroupBadge: true,
        GroupOptionItem: true,
        Icon: true,
        Teleport: true
      }
    }
  })

const createStats = (overrides: Record<string, unknown> = {}) => ({
  total: 2,
  unused: 2,
  used: 0,
  expired: 0,
  disabled: 0,
  issued_amount: 30,
  available_amount: 30,
  available_paid_amount: 30,
  available_bonus_amount: 0,
  redeemed_amount: 0,
  redeemed_paid_amount: 0,
  redeemed_bonus_amount: 0,
  expired_amount: 0,
  disabled_amount: 0,
  ...overrides
})

const createListResponse = (items = [
  {
    id: 1,
    code: 'CODE-1',
    type: 'balance',
    value: 10,
    status: 'unused',
    notes: 'keep me',
    used_by: null,
    used_at: null,
    created_at: '2026-01-01T00:00:00Z',
    expires_at: null
  },
  {
    id: 2,
    code: 'CODE-2',
    type: 'balance',
    value: 20,
    status: 'unused',
    notes: '',
    used_by: null,
    used_at: null,
    created_at: '2026-01-01T00:00:00Z',
    expires_at: null
  }
]) => ({
  items,
  total: items.length,
  page: 1,
  page_size: 20,
  pages: 1
})

describe('admin RedeemView redeem code management', () => {
  beforeEach(() => {
    localStorage.clear()
    document.body.innerHTML = ''

    listRedeemCodes.mockReset()
    getRedeemStats.mockReset()
    generateRedeemCodes.mockReset()
    deleteRedeemCode.mockReset()
    batchDeleteRedeemCodes.mockReset()
    batchUpdateRedeemCodes.mockReset()
    exportRedeemCodes.mockReset()
    getAllGroups.mockReset()
    copyToClipboard.mockReset()
    showSuccess.mockReset()
    showError.mockReset()
    showInfo.mockReset()

    listRedeemCodes.mockResolvedValue(createListResponse())
    getRedeemStats.mockResolvedValue(createStats())
    generateRedeemCodes.mockResolvedValue([])
    batchDeleteRedeemCodes.mockResolvedValue({ deleted: 1, message: 'ok' })
    batchUpdateRedeemCodes.mockResolvedValue({ updated: 1, message: 'ok' })
    getAllGroups.mockResolvedValue([])
    copyToClipboard.mockResolvedValue(true)
  })

  it('submits only checked fields for selected redeem codes', async () => {
    const wrapper = mountView()

    await flushPromises()
    await wrapper.get('[data-test="select-row"]').setValue(true)
    await wrapper.get('[data-test="batch-update-open"]').trigger('click')
    await flushPromises()

    await wrapper.get('[data-test="batch-field-status"]').setValue(true)
    await wrapper.get('[data-test="batch-status-select"]').setValue('disabled')
    await wrapper.get('[data-test="batch-field-notes"]').setValue(true)
    await wrapper.get('[data-test="batch-notes-input"]').setValue('maintenance')
    await wrapper.get('[data-test="batch-update-form"]').trigger('submit')
    await flushPromises()

    expect(batchUpdateRedeemCodes).toHaveBeenCalledWith([1], {
      status: 'disabled',
      notes: 'maintenance'
    })
    expect(showSuccess).toHaveBeenCalledWith('admin.redeem.batchUpdateSuccess')
  })

  it('loads summary cards and follows the active filters', async () => {
    getRedeemStats.mockResolvedValue(
      createStats({
        total: 5,
        unused: 3,
        used: 1,
        disabled: 1,
        issued_amount: 50,
        available_amount: 37.5,
        available_paid_amount: 30,
        available_bonus_amount: 7.5,
        redeemed_amount: 12.5,
        redeemed_paid_amount: 10,
        redeemed_bonus_amount: 2.5
      })
    )
    const wrapper = mountView()

    await flushPromises()

    expect(getRedeemStats).toHaveBeenCalledWith(
      { type: undefined, status: undefined, search: undefined },
      { signal: expect.any(AbortSignal) }
    )
    expect(wrapper.get('[data-test="stat-total"]').text()).toBe('5')
    expect(wrapper.get('[data-test="stat-rate"]').text()).toBe('20%')
    expect(wrapper.get('[data-test="stat-redeemed"]').text()).toContain('$12.50')

    getRedeemStats.mockClear()
    await wrapper.findAll('select')[0].setValue('balance')
    await flushPromises()

    expect(getRedeemStats).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'balance' }),
      { signal: expect.any(AbortSignal) }
    )
  })

  it('uses the shared bulk actions bar to copy selected codes', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="select-all"]').setValue(true)
    await flushPromises()

    expect(wrapper.get('[data-test="redeem-bulk-actions"]').exists()).toBe(true)
    await wrapper.get('[data-test="bulk-copy-codes"]').trigger('click')
    await flushPromises()

    expect(copyToClipboard).toHaveBeenCalledWith(
      'CODE-1\nCODE-2',
      'admin.redeem.selectedCodesCopied'
    )
  })

  it('deletes selected codes after confirmation', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="select-row"]').setValue(true)
    await wrapper.get('[data-test="bulk-delete-codes"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-test="confirm-dialog"]').exists()).toBe(true)
    await wrapper.get('[data-test="confirm-action"]').trigger('click')
    await flushPromises()

    expect(batchDeleteRedeemCodes).toHaveBeenCalledWith([1])
    expect(showSuccess).toHaveBeenCalledWith('admin.redeem.deleteSelectedSuccess')
    expect(wrapper.get('[data-test="selected-keys"]').text()).toBe('')
  })

  it('blocks batch edit and delete when a used code is selected', async () => {
    listRedeemCodes.mockResolvedValue(
      createListResponse([
        {
          id: 9,
          code: 'USED-CODE',
          type: 'balance',
          value: 10,
          status: 'used',
          notes: '',
          used_by: 3,
          used_at: '2026-01-02T00:00:00Z',
          created_at: '2026-01-01T00:00:00Z',
          expires_at: null
        }
      ])
    )
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="select-row"]').setValue(true)
    await flushPromises()

    expect(wrapper.get('[data-test="batch-update-open"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-test="bulk-delete-codes"]').attributes('disabled')).toBeDefined()
  })

  it('toggles a single unused code status', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="toggle-code-status"]').trigger('click')
    await flushPromises()

    expect(batchUpdateRedeemCodes).toHaveBeenCalledWith([1], { status: 'disabled' })
    expect(showSuccess).toHaveBeenCalledWith('admin.redeem.codeDisabledSuccess')
  })

  it('prefills the shared dialog when editing one code', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="edit-code"]').trigger('click')
    await flushPromises()

    expect(
      (wrapper.get('[data-test="batch-field-status"]').element as HTMLInputElement).checked
    ).toBe(true)
    expect(
      (wrapper.get('[data-test="batch-field-notes"]').element as HTMLInputElement).checked
    ).toBe(true)
    expect(
      (wrapper.get('[data-test="batch-notes-input"]').element as HTMLTextAreaElement).value
    ).toBe('keep me')

    await wrapper.get('[data-test="batch-notes-input"]').setValue('updated note')
    await wrapper.get('[data-test="batch-update-form"]').trigger('submit')
    await flushPromises()

    expect(batchUpdateRedeemCodes).toHaveBeenCalledWith([1], {
      status: 'unused',
      notes: 'updated note'
    })
  })

  it('shows download options for generated codes', async () => {
    generateRedeemCodes.mockResolvedValue([
      {
        id: 11,
        code: 'NEW-CODE-1',
        type: 'balance',
        value: 10,
        paid_amount: 10,
        bonus_amount: 0,
        status: 'unused'
      }
    ])
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="generate-codes-open"]').trigger('click')
    await flushPromises()
    await wrapper.get('#redeem-generate-form').trigger('submit')
    await flushPromises()

    expect(generateRedeemCodes).toHaveBeenCalled()
    expect(wrapper.find('[data-test="result-include-value"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="result-format-select"]').exists()).toBe(true)
  })
})
