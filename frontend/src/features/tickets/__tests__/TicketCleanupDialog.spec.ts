import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import TicketCleanupDialog from '../components/TicketCleanupDialog.vue'

const api = vi.hoisted(() => ({
  cleanup: vi.fn()
}))

vi.mock('@/api/tickets', () => ({
  adminTicketsAPI: {
    cleanup: api.cleanup
  }
}))

function mountDialog() {
  return mount(TicketCleanupDialog, {
    props: { show: true },
    global: { stubs: { teleport: true } }
  })
}

describe('TicketCleanupDialog', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.cleanup.mockResolvedValue({ deleted: 12 })
  })

  it('二次确认后调用清理接口并回传删除数量', async () => {
    const wrapper = mountDialog()
    await wrapper.get('[data-testid="cleanup-days"]').setValue('45')
    await wrapper.get('[data-testid="cleanup-start"]').trigger('click')
    expect(wrapper.text()).toContain('确认永久清理')

    await wrapper.get('[data-testid="cleanup-confirm"]').trigger('click')
    await flushPromises()

    expect(api.cleanup).toHaveBeenCalledWith(45)
    expect(wrapper.emitted('cleaned')?.[0]).toEqual([12])
    expect(wrapper.get('[data-testid="cleanup-result"]').text()).toContain('12')
  })

  it('清理天数超出 30 到 3650 天时禁止提交', async () => {
    const wrapper = mountDialog()
    await wrapper.get('[data-testid="cleanup-days"]').setValue('29')
    expect(wrapper.get('[data-testid="cleanup-start"]').attributes('disabled')).toBeDefined()

    await wrapper.get('[data-testid="cleanup-days"]').setValue('3651')
    expect(wrapper.get('[data-testid="cleanup-start"]').attributes('disabled')).toBeDefined()

    await wrapper.get('[data-testid="cleanup-days"]').setValue('3650')
    expect(wrapper.get('[data-testid="cleanup-start"]').attributes('disabled')).toBeUndefined()
  })
})
