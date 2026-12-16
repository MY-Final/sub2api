import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { SystemSettings } from '@/api/admin/settings'
import EmailSmtpPanel from '../components/EmailSmtpPanel.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

const api = vi.hoisted(() => ({
  getSettings: vi.fn(),
  updateSettings: vi.fn(),
  testSmtpConnection: vi.fn(),
  sendTestEmail: vi.fn(),
}))

vi.mock('@/api/admin/settings', () => ({
  getSettings: api.getSettings,
  updateSettings: api.updateSettings,
  testSmtpConnection: api.testSmtpConnection,
  sendTestEmail: api.sendTestEmail,
}))

const settingsFixture = {
  smtp_host: 'smtp.example.com',
  smtp_port: 587,
  smtp_username: 'mailer@example.com',
  smtp_password_configured: true,
  smtp_from_email: 'noreply@example.com',
  smtp_from_name: 'Sub2API',
  smtp_use_tls: true,
} as SystemSettings

async function mountPanel() {
  api.getSettings.mockResolvedValue(settingsFixture)
  const wrapper = mount(EmailSmtpPanel)
  await flushPromises()
  return wrapper
}

describe('EmailSmtpPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('回填 SMTP 配置，未修改密码时保存不发送密码字段', async () => {
    api.updateSettings.mockResolvedValue(settingsFixture)
    const wrapper = await mountPanel()

    expect((wrapper.get('[data-testid="smtp-host"]').element as HTMLInputElement).value).toBe(
      'smtp.example.com'
    )
    expect((wrapper.get('[data-testid="smtp-password"]').element as HTMLInputElement).value).toBe('')
    expect(wrapper.text()).toContain('admin.settings.smtp.passwordConfiguredHint')

    await wrapper.get('[data-testid="smtp-from-name"]').setValue('New Name')
    await wrapper.get('[data-testid="smtp-save-config"]').trigger('click')
    await flushPromises()

    expect(api.updateSettings).toHaveBeenCalledWith({
      smtp_host: 'smtp.example.com',
      smtp_port: 587,
      smtp_username: 'mailer@example.com',
      smtp_from_email: 'noreply@example.com',
      smtp_from_name: 'New Name',
      smtp_use_tls: true,
    })
    expect(wrapper.text()).toContain('SMTP 配置已保存')
  })

  it('修改密码后保存与测试连接均携带新密码', async () => {
    api.updateSettings.mockResolvedValue(settingsFixture)
    api.testSmtpConnection.mockResolvedValue({ message: 'connection ok' })
    const wrapper = await mountPanel()

    await wrapper.get('[data-testid="smtp-password"]').setValue('new-secret')
    await wrapper.get('[data-testid="smtp-test-connection"]').trigger('click')
    await flushPromises()

    expect(api.testSmtpConnection).toHaveBeenCalledWith({
      smtp_host: 'smtp.example.com',
      smtp_port: 587,
      smtp_username: 'mailer@example.com',
      smtp_password: 'new-secret',
      smtp_use_tls: true,
    })
    expect(wrapper.text()).toContain('connection ok')

    await wrapper.get('[data-testid="smtp-save-config"]').trigger('click')
    await flushPromises()
    expect(api.updateSettings).toHaveBeenCalledWith(
      expect.objectContaining({ smtp_password: 'new-secret' })
    )
    expect((wrapper.get('[data-testid="smtp-password"]').element as HTMLInputElement).value).toBe('')
  })

  it('测试连接未修改密码时使用已保存密码', async () => {
    api.testSmtpConnection.mockResolvedValue({ message: 'ok' })
    const wrapper = await mountPanel()

    await wrapper.get('[data-testid="smtp-test-connection"]').trigger('click')
    await flushPromises()

    expect(api.testSmtpConnection).toHaveBeenCalledWith(
      expect.objectContaining({ smtp_password: '' })
    )
  })

  it('发送测试邮件校验收件人并提交 SMTP 配置', async () => {
    api.sendTestEmail.mockResolvedValue({ message: 'sent' })
    const wrapper = await mountPanel()

    await wrapper.get('[data-testid="smtp-send-test-email"]').trigger('click')
    await flushPromises()
    expect(api.sendTestEmail).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('admin.settings.testEmail.enterRecipientHint')

    await wrapper.get('[data-testid="smtp-test-recipient"]').setValue('ops@example.com')
    await wrapper.get('[data-testid="smtp-send-test-email"]').trigger('click')
    await flushPromises()

    expect(api.sendTestEmail).toHaveBeenCalledWith({
      email: 'ops@example.com',
      smtp_host: 'smtp.example.com',
      smtp_port: 587,
      smtp_username: 'mailer@example.com',
      smtp_password: '',
      smtp_from_email: 'noreply@example.com',
      smtp_from_name: 'Sub2API',
      smtp_use_tls: true,
    })
    expect(wrapper.text()).toContain('sent')
  })

  it('端口非法时阻止保存与连接测试', async () => {
    const wrapper = await mountPanel()

    await wrapper.get('[data-testid="smtp-port"]').setValue('70000')
    await wrapper.get('[data-testid="smtp-save-config"]').trigger('click')
    await wrapper.get('[data-testid="smtp-test-connection"]').trigger('click')
    await flushPromises()

    expect(api.updateSettings).not.toHaveBeenCalled()
    expect(api.testSmtpConnection).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('SMTP 端口必须为 1 至 65535 的整数')
  })
})
