import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { TicketStorageSettings } from '@/api/tickets'
import TicketStorageSettingsDialog from '../components/TicketStorageSettingsDialog.vue'

const api = vi.hoisted(() => ({
  getStorage: vi.fn(),
  updateStorage: vi.fn()
}))

vi.mock('@/api/tickets', () => ({
  adminTicketsAPI: {
    getStorage: api.getStorage,
    updateStorage: api.updateStorage
  }
}))

const settingsFixture: TicketStorageSettings = {
  ticket_enabled: true,
  notify_emails: 'ops@example.com',
  enabled: true,
  endpoint: 'https://abc123.r2.cloudflarestorage.com',
  bucket: 'tickets',
  region: 'auto',
  retention_days: 30,
  credentials_configured: true
}

async function mountDialog(settings: TicketStorageSettings = settingsFixture) {
  api.getStorage.mockResolvedValue(settings)
  const wrapper = mount(TicketStorageSettingsDialog, {
    props: { show: true },
    global: { stubs: { teleport: true } }
  })
  await flushPromises()
  return wrapper
}

describe('TicketStorageSettingsDialog', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('回填设置并保存非敏感字段，留空凭据保持不变', async () => {
    api.updateStorage.mockResolvedValue({
      ...settingsFixture,
      ticket_enabled: false,
      notify_emails: 'ops@example.com;support@example.com',
      retention_days: 45
    })
    const wrapper = await mountDialog()
    expect(
      (wrapper.get('[data-testid="storage-notify-emails"]').element as HTMLInputElement).value
    ).toBe('ops@example.com')
    expect(wrapper.text()).toContain('已配置 R2 凭据')

    await wrapper.get('[data-testid="storage-notify-emails"]').setValue('ops@example.com; support@example.com')
    await wrapper.get('[data-testid="storage-ticket-enabled"]').setValue(false)
    await wrapper.get('[data-testid="storage-retention"]').setValue('45')
    await wrapper.get('[data-testid="storage-save"]').trigger('click')
    await flushPromises()

    expect(api.updateStorage).toHaveBeenCalledTimes(1)
    const payload = api.updateStorage.mock.calls[0][0]
    expect(payload).toEqual({
      ticket_enabled: false,
      notify_emails: 'ops@example.com;support@example.com',
      enabled: true,
      endpoint: 'https://abc123.r2.cloudflarestorage.com',
      bucket: 'tickets',
      region: 'auto',
      retention_days: 45
    })
    expect(payload).not.toHaveProperty('access_key_id')
    expect(payload).not.toHaveProperty('secret_access_key')
    expect(wrapper.get('[role="status"]').text()).toContain('设置已保存')
    expect(
      (wrapper.get('[data-testid="storage-secret-key"]').element as HTMLInputElement).value
    ).toBe('')
  })

  it('展示存储配置锁定等后端错误', async () => {
    api.updateStorage.mockRejectedValueOnce({
      status: 400,
      reason: 'TICKET_STORAGE_LOCKED'
    })
    const wrapper = await mountDialog()
    await wrapper.get('[data-testid="storage-bucket"]').setValue('another-bucket')
    await wrapper.get('[data-testid="storage-save"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toContain('待删除的截图对象')
  })

  it('启用截图存储时校验端点、存储桶与凭据', async () => {
    const wrapper = await mountDialog({
      ...settingsFixture,
      enabled: false,
      endpoint: '',
      bucket: '',
      credentials_configured: false
    })
    await wrapper.get('[data-testid="storage-enabled"]').setValue(true)
    await wrapper.get('[data-testid="storage-endpoint"]').setValue(
      'https://abc123.r2.cloudflarestorage.com'
    )
    await wrapper.get('[data-testid="storage-bucket"]').setValue('tickets')
    await wrapper.get('[data-testid="storage-save"]').trigger('click')
    await flushPromises()

    expect(api.updateStorage).not.toHaveBeenCalled()
    expect(wrapper.get('[role="alert"]').text()).toContain('访问凭据')
  })
})
