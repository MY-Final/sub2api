<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getSettings,
  sendTestEmail,
  testSmtpConnection,
  updateSettings,
  type SystemSettings,
  type UpdateSettingsRequest,
} from '@/api/admin/settings'
import { extractEmailErrorMessage } from '../viewModel'

const { t } = useI18n()

const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const testing = ref(false)
const sending = ref(false)
const configError = ref('')
const configNotice = ref('')
const testError = ref('')
const testNotice = ref('')
const passwordEdited = ref(false)
const testRecipient = ref('')

const form = reactive({
  smtp_host: '',
  smtp_port: 587,
  smtp_username: '',
  smtp_password: '',
  smtp_password_configured: false,
  smtp_from_email: '',
  smtp_from_name: '',
  smtp_use_tls: true,
})

async function loadSmtpSettings() {
  loading.value = true
  loadError.value = ''
  try {
    const settings = await getSettings()
    applySettings(settings)
  } catch (error) {
    loadError.value = extractEmailErrorMessage(error, '加载 SMTP 配置失败')
  } finally {
    loading.value = false
  }
}

function applySettings(settings: SystemSettings) {
  form.smtp_host = settings.smtp_host ?? ''
  form.smtp_port = settings.smtp_port || 587
  form.smtp_username = settings.smtp_username ?? ''
  form.smtp_password = ''
  form.smtp_password_configured = settings.smtp_password_configured ?? false
  form.smtp_from_email = settings.smtp_from_email ?? ''
  form.smtp_from_name = settings.smtp_from_name ?? ''
  form.smtp_use_tls = settings.smtp_use_tls ?? true
  passwordEdited.value = false
}

function resolvePassword(): string {
  return passwordEdited.value ? form.smtp_password : ''
}

function validatePort(): boolean {
  const port = Number(form.smtp_port)
  if (!Number.isInteger(port) || port < 1 || port > 65535) {
    configError.value = 'SMTP 端口必须为 1 至 65535 的整数'
    return false
  }
  return true
}

async function saveSmtpConfig() {
  configError.value = ''
  configNotice.value = ''
  if (!validatePort()) return

  saving.value = true
  try {
    const payload: UpdateSettingsRequest = {
      smtp_host: form.smtp_host.trim(),
      smtp_port: Number(form.smtp_port),
      smtp_username: form.smtp_username.trim(),
      smtp_from_email: form.smtp_from_email.trim(),
      smtp_from_name: form.smtp_from_name.trim(),
      smtp_use_tls: form.smtp_use_tls,
    }
    if (passwordEdited.value && form.smtp_password !== '') {
      payload.smtp_password = form.smtp_password
    }
    const updated = await updateSettings(payload)
    applySettings(updated)
    configNotice.value = 'SMTP 配置已保存'
  } catch (error) {
    configError.value = extractEmailErrorMessage(error, '保存 SMTP 配置失败')
  } finally {
    saving.value = false
  }
}

async function testConnection() {
  configError.value = ''
  configNotice.value = ''
  if (!validatePort()) return

  testing.value = true
  try {
    const result = await testSmtpConnection({
      smtp_host: form.smtp_host.trim(),
      smtp_port: Number(form.smtp_port),
      smtp_username: form.smtp_username.trim(),
      smtp_password: resolvePassword(),
      smtp_use_tls: form.smtp_use_tls,
    })
    configNotice.value = result.message || t('admin.settings.smtpConnectionSuccess')
  } catch (error) {
    configError.value = extractEmailErrorMessage(error, t('admin.settings.failedToTestSmtp'))
  } finally {
    testing.value = false
  }
}

async function submitTestEmail() {
  testError.value = ''
  testNotice.value = ''
  if (!testRecipient.value.trim()) {
    testError.value = t('admin.settings.testEmail.enterRecipientHint')
    return
  }
  if (!validatePort()) return

  sending.value = true
  try {
    const result = await sendTestEmail({
      email: testRecipient.value.trim(),
      smtp_host: form.smtp_host.trim(),
      smtp_port: Number(form.smtp_port),
      smtp_username: form.smtp_username.trim(),
      smtp_password: resolvePassword(),
      smtp_from_email: form.smtp_from_email.trim(),
      smtp_from_name: form.smtp_from_name.trim(),
      smtp_use_tls: form.smtp_use_tls,
    })
    testNotice.value = result.message || t('admin.settings.testEmailSent')
  } catch (error) {
    testError.value = extractEmailErrorMessage(error, t('admin.settings.failedToSendTestEmail'))
  } finally {
    sending.value = false
  }
}

onMounted(() => {
  void loadSmtpSettings()
})
</script>

<template>
  <section class="space-y-5" data-testid="email-smtp-panel">
    <div v-if="loading" class="card p-8 text-center text-sm text-gray-500 dark:text-dark-300">
      正在加载 SMTP 配置...
    </div>
    <div
      v-else-if="loadError"
      role="alert"
      class="rounded-xl border border-red-200 bg-red-50 p-5 dark:border-red-900 dark:bg-red-950/30"
    >
      <p class="text-sm text-red-700 dark:text-red-300">{{ loadError }}</p>
      <button type="button" class="btn btn-secondary btn-sm mt-3" @click="loadSmtpSettings">
        重试
      </button>
    </div>
    <template v-else>
      <div class="card p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('admin.settings.smtp.title') }}
            </h2>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
              SMTP 传输用于验证码、通知及用途分流中选择 SMTP 的全部邮件。
            </p>
          </div>
          <button
            type="button"
            class="btn btn-secondary btn-sm"
            :disabled="testing || saving"
            data-testid="smtp-test-connection"
            @click="testConnection"
          >
            {{ testing ? t('admin.settings.smtp.testing') : t('admin.settings.smtp.testConnection') }}
          </button>
        </div>

        <div
          v-if="configError"
          role="alert"
          class="mt-4 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300"
        >
          {{ configError }}
        </div>
        <div
          v-if="configNotice"
          role="status"
          class="mt-4 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950/30 dark:text-emerald-300"
        >
          {{ configNotice }}
        </div>

        <div class="mt-5 grid gap-4 md:grid-cols-2">
          <div>
            <label class="input-label" for="email-smtp-host">{{ t('admin.settings.smtp.host') }}</label>
            <input
              id="email-smtp-host"
              v-model="form.smtp_host"
              type="text"
              class="input"
              :placeholder="t('admin.settings.smtp.hostPlaceholder')"
              data-testid="smtp-host"
            />
          </div>
          <div>
            <label class="input-label" for="email-smtp-port">{{ t('admin.settings.smtp.port') }}</label>
            <input
              id="email-smtp-port"
              v-model.number="form.smtp_port"
              type="number"
              min="1"
              max="65535"
              class="input"
              :placeholder="t('admin.settings.smtp.portPlaceholder')"
              data-testid="smtp-port"
            />
          </div>
          <div>
            <label class="input-label" for="email-smtp-username">{{ t('admin.settings.smtp.username') }}</label>
            <input
              id="email-smtp-username"
              v-model="form.smtp_username"
              type="text"
              class="input"
              :placeholder="t('admin.settings.smtp.usernamePlaceholder')"
              autocomplete="off"
              data-testid="smtp-username"
            />
          </div>
          <div>
            <label class="input-label" for="email-smtp-password">{{ t('admin.settings.smtp.password') }}</label>
            <input
              id="email-smtp-password"
              v-model="form.smtp_password"
              type="password"
              class="input"
              autocomplete="new-password"
              autocapitalize="off"
              spellcheck="false"
              :placeholder="
                form.smtp_password_configured
                  ? t('admin.settings.smtp.passwordConfiguredPlaceholder')
                  : t('admin.settings.smtp.passwordPlaceholder')
              "
              data-testid="smtp-password"
              @input="passwordEdited = true"
              @paste="passwordEdited = true"
            />
            <p class="input-hint">
              {{
                form.smtp_password_configured
                  ? t('admin.settings.smtp.passwordConfiguredHint')
                  : t('admin.settings.smtp.passwordHint')
              }}
            </p>
          </div>
          <div>
            <label class="input-label" for="email-smtp-from-email">{{ t('admin.settings.smtp.fromEmail') }}</label>
            <input
              id="email-smtp-from-email"
              v-model="form.smtp_from_email"
              type="email"
              class="input"
              :placeholder="t('admin.settings.smtp.fromEmailPlaceholder')"
              data-testid="smtp-from-email"
            />
          </div>
          <div>
            <label class="input-label" for="email-smtp-from-name">{{ t('admin.settings.smtp.fromName') }}</label>
            <input
              id="email-smtp-from-name"
              v-model="form.smtp_from_name"
              type="text"
              class="input"
              :placeholder="t('admin.settings.smtp.fromNamePlaceholder')"
              data-testid="smtp-from-name"
            />
          </div>
        </div>

        <div class="mt-5 flex items-center justify-between gap-4 border-t border-gray-100 pt-4 dark:border-dark-700">
          <div>
            <label class="text-sm font-medium text-gray-900 dark:text-white">
              {{ t('admin.settings.smtp.useTls') }}
            </label>
            <p class="text-xs text-gray-500 dark:text-dark-400">
              {{ t('admin.settings.smtp.useTlsHint') }}
            </p>
          </div>
          <input
            v-model="form.smtp_use_tls"
            type="checkbox"
            class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            data-testid="smtp-use-tls"
          />
        </div>

        <div class="mt-5 flex justify-end">
          <button
            type="button"
            class="btn btn-primary"
            :disabled="saving"
            data-testid="smtp-save-config"
            @click="saveSmtpConfig"
          >
            {{ saving ? '保存中...' : '保存 SMTP 配置' }}
          </button>
        </div>
      </div>

      <div class="card p-5">
        <h2 class="text-base font-semibold text-gray-900 dark:text-white">
          {{ t('admin.settings.testEmail.title') }}
        </h2>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
          {{ t('admin.settings.testEmail.description') }}
        </p>

        <div
          v-if="testError"
          role="alert"
          class="mt-4 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300"
        >
          {{ testError }}
        </div>
        <div
          v-if="testNotice"
          role="status"
          class="mt-4 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950/30 dark:text-emerald-300"
        >
          {{ testNotice }}
        </div>

        <div class="mt-5 flex flex-wrap items-end gap-3">
          <div class="min-w-[240px] flex-1">
            <label class="input-label" for="email-smtp-test-recipient">
              {{ t('admin.settings.testEmail.recipientEmail') }}
            </label>
            <input
              id="email-smtp-test-recipient"
              v-model="testRecipient"
              type="email"
              class="input"
              :placeholder="t('admin.settings.testEmail.recipientEmailPlaceholder')"
              data-testid="smtp-test-recipient"
            />
          </div>
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="sending"
            data-testid="smtp-send-test-email"
            @click="submitTestEmail"
          >
            {{
              sending
                ? t('admin.settings.testEmail.sending')
                : t('admin.settings.testEmail.sendTestEmail')
            }}
          </button>
        </div>
      </div>
    </template>
  </section>
</template>
