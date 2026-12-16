<template>
  <BaseDialog
    :show="show"
    title="工单与截图存储设置"
    width="wide"
    :close-on-click-outside="false"
    @close="requestClose"
  >
    <div
      v-if="loading"
      class="flex min-h-48 items-center justify-center text-sm text-gray-500 dark:text-dark-400"
      role="status"
    >
      正在加载设置…
    </div>

    <div
      v-else-if="loadError"
      class="rounded-xl border border-red-200 bg-red-50 p-4 dark:border-red-900/70 dark:bg-red-950/30"
      role="alert"
    >
      <p class="text-sm text-red-700 dark:text-red-300">{{ loadError }}</p>
      <button type="button" class="btn btn-secondary btn-sm mt-3" @click="loadSettings">
        重新加载
      </button>
    </div>

    <form
      v-else
      :id="formId"
      class="space-y-6"
      data-testid="ticket-storage-form"
      @submit.prevent="saveSettings"
      @input="clearFeedback"
      @change="clearFeedback"
    >
      <section class="space-y-4">
        <div>
          <h3 class="text-sm font-semibold text-gray-950 dark:text-white">工单入口与通知</h3>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
            控制新工单提交与邮件通知，关闭提交入口后既有工单仍可查看与回复。
          </p>
        </div>

        <label class="flex cursor-pointer items-start gap-3 rounded-xl border border-gray-200 p-4 dark:border-dark-700">
          <input
            v-model="form.ticketEnabled"
            class="mt-0.5 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-500 dark:bg-dark-800"
            type="checkbox"
            :disabled="saving"
            data-testid="storage-ticket-enabled"
          />
          <span>
            <span class="block text-sm font-medium text-gray-800 dark:text-dark-100">允许用户提交新工单</span>
            <span class="mt-0.5 block text-xs text-gray-500 dark:text-dark-400">
              关闭后，新建工单接口将返回工单提交已关闭。
            </span>
          </span>
        </label>

        <div>
          <label class="input-label mb-1.5 block" for="ticket-storage-notify-emails">
            通知邮箱
          </label>
          <input
            id="ticket-storage-notify-emails"
            v-model="form.notifyEmails"
            class="input"
            type="text"
            :maxlength="TICKET_LIMITS.notifyEmailsBytes"
            :disabled="saving"
            placeholder="support@example.com;ops@example.com"
            autocomplete="off"
            data-testid="storage-notify-emails"
          />
          <div v-if="notifyEmailList.length > 0" class="mt-2 flex flex-wrap gap-1.5">
            <span v-for="email in notifyEmailList" :key="email" class="badge badge-gray">
              {{ email }}
            </span>
          </div>
          <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400">
            多个邮箱使用分号分隔，留空则关闭邮件通知。
          </p>
        </div>
      </section>

      <section class="space-y-4 border-t border-gray-200 pt-5 dark:border-dark-700">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h3 class="text-sm font-semibold text-gray-950 dark:text-white">截图对象存储</h3>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              使用私有 R2 存储桶保存截图；消息文本与截图保留周期独立。
            </p>
          </div>
          <span
            class="badge"
            :class="settings?.credentials_configured ? 'badge-success' : 'badge-gray'"
          >
            {{ credentialStatus }}
          </span>
        </div>

        <label class="flex cursor-pointer items-start gap-3 rounded-xl border border-gray-200 p-4 dark:border-dark-700">
          <input
            v-model="form.enabled"
            class="mt-0.5 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-500 dark:bg-dark-800"
            type="checkbox"
            :disabled="saving"
            data-testid="storage-enabled"
          />
          <span>
            <span class="block text-sm font-medium text-gray-800 dark:text-dark-100">启用截图上传与读取</span>
            <span class="mt-0.5 block text-xs text-gray-500 dark:text-dark-400">
              启用前必须填写完整的 R2 端点、存储桶与访问凭据。
            </span>
          </span>
        </label>

        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="input-label mb-1.5 block" for="ticket-storage-retention">
              截图保留天数
            </label>
            <input
              id="ticket-storage-retention"
              v-model.number="form.retentionDays"
              class="input"
              type="number"
              :min="TICKET_LIMITS.retentionMinDays"
              :max="TICKET_LIMITS.retentionMaxDays"
              step="1"
              :disabled="saving"
              data-testid="storage-retention"
            />
            <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400">
              范围 {{ TICKET_LIMITS.retentionMinDays }}–{{ TICKET_LIMITS.retentionMaxDays }} 天，仅对新截图生效。
            </p>
          </div>
          <div>
            <label class="input-label mb-1.5 block" for="ticket-storage-region">区域</label>
            <input
              id="ticket-storage-region"
              v-model="form.region"
              class="input"
              type="text"
              :disabled="saving"
              placeholder="auto"
              autocomplete="off"
              data-testid="storage-region"
            />
            <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400">默认使用 auto。</p>
          </div>
        </div>

        <div>
          <label class="input-label mb-1.5 block" for="ticket-storage-endpoint">
            R2 S3 API 端点
          </label>
          <input
            id="ticket-storage-endpoint"
            v-model="form.endpoint"
            class="input"
            type="text"
            :disabled="saving"
            placeholder="https://<account-id>.r2.cloudflarestorage.com"
            autocomplete="off"
            data-testid="storage-endpoint"
          />
          <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400">
            必须为 HTTPS 地址。存在待删除对象时，端点和存储桶不可变更。
          </p>
        </div>

        <div>
          <label class="input-label mb-1.5 block" for="ticket-storage-bucket">
            R2 存储桶
          </label>
          <input
            id="ticket-storage-bucket"
            v-model="form.bucket"
            class="input"
            type="text"
            :disabled="saving"
            autocomplete="off"
            data-testid="storage-bucket"
          />
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="input-label mb-1.5 block" for="ticket-storage-access-key">
              Access Key ID
            </label>
            <input
              id="ticket-storage-access-key"
              v-model="form.accessKeyId"
              class="input"
              type="password"
              :disabled="saving"
              autocomplete="off"
              :placeholder="settings?.credentials_configured ? '留空保持现有凭据' : '输入 Access Key ID'"
              data-testid="storage-access-key"
            />
          </div>
          <div>
            <label class="input-label mb-1.5 block" for="ticket-storage-secret-key">
              Secret Access Key
            </label>
            <input
              id="ticket-storage-secret-key"
              v-model="form.secretAccessKey"
              class="input"
              type="password"
              :disabled="saving"
              autocomplete="new-password"
              :placeholder="settings?.credentials_configured ? '留空保持现有凭据' : '输入 Secret Access Key'"
              data-testid="storage-secret-key"
            />
          </div>
        </div>
        <p class="text-xs text-gray-500 dark:text-dark-400">
          {{ credentialStatus }}。服务端不会回显已有凭据，留空表示保持不变；修改凭据时需同时填写两项。
        </p>
      </section>

      <p
        v-if="saveError"
        class="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700 dark:bg-red-950/30 dark:text-red-300"
        role="alert"
      >
        {{ saveError }}
      </p>
      <p
        v-if="saveSuccess"
        class="rounded-xl bg-emerald-50 px-4 py-3 text-sm text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-300"
        role="status"
      >
        {{ saveSuccess }}
      </p>
    </form>

    <template #footer>
      <button
        type="button"
        class="btn btn-secondary"
        :disabled="saving"
        @click="requestClose"
      >
        关闭
      </button>
      <button
        type="button"
        class="btn btn-secondary"
        :disabled="loading || saving"
        @click="loadSettings"
      >
        重新加载
      </button>
      <button
        v-if="!loading && !loadError"
        type="submit"
        :form="formId"
        class="btn btn-primary"
        :disabled="saving"
        data-testid="storage-save"
        @click.prevent="saveSettings"
      >
        {{ saving ? '保存中…' : '保存设置' }}
      </button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import {
  adminTicketsAPI,
  type TicketStorageSettings
} from '@/api/tickets'
import { TICKET_LIMITS } from '../constants'
import {
  ticketErrorMessage,
  validateTicketStorageValues,
  type TicketStorageFormValues
} from '../viewModel'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (event: 'close'): void
  (event: 'saved', settings: TicketStorageSettings): void
}>()

const formId = 'ticket-storage-settings-form'
const loading = ref(false)
const saving = ref(false)
const loadError = ref('')
const saveError = ref('')
const saveSuccess = ref('')
const settings = ref<TicketStorageSettings | null>(null)
const form = reactive<TicketStorageFormValues>({
  ticketEnabled: false,
  notifyEmails: '',
  enabled: false,
  endpoint: '',
  bucket: '',
  region: 'auto',
  retentionDays: 30,
  accessKeyId: '',
  secretAccessKey: ''
})

const notifyEmailList = computed(() =>
  form.notifyEmails
    .split(';')
    .map((item) => item.trim())
    .filter(Boolean)
)

const credentialStatus = computed(() =>
  settings.value?.credentials_configured ? '已配置 R2 凭据' : '尚未配置 R2 凭据'
)

function hydrateForm(data: TicketStorageSettings) {
  form.ticketEnabled = data.ticket_enabled
  form.notifyEmails = data.notify_emails
  form.enabled = data.enabled
  form.endpoint = data.endpoint
  form.bucket = data.bucket
  form.region = data.region || 'auto'
  form.retentionDays = data.retention_days
  form.accessKeyId = ''
  form.secretAccessKey = ''
}

function clearFeedback() {
  saveError.value = ''
  saveSuccess.value = ''
}

async function loadSettings() {
  loading.value = true
  loadError.value = ''
  clearFeedback()
  try {
    const data = await adminTicketsAPI.getStorage()
    settings.value = data
    hydrateForm(data)
  } catch (error) {
    loadError.value = ticketErrorMessage(error, '加载存储设置失败，请稍后重试。')
  } finally {
    loading.value = false
  }
}

async function saveSettings() {
  if (saving.value) return
  clearFeedback()
  const validation = validateTicketStorageValues(
    form,
    settings.value?.credentials_configured ?? false
  )
  if (!validation.payload) {
    saveError.value = validation.error
    return
  }
  saving.value = true
  try {
    const updated = await adminTicketsAPI.updateStorage(validation.payload)
    settings.value = updated
    hydrateForm(updated)
    saveSuccess.value = '设置已保存。'
    emit('saved', updated)
  } catch (error) {
    saveError.value = ticketErrorMessage(error, '保存存储设置失败，请稍后重试。')
  } finally {
    saving.value = false
  }
}

function requestClose() {
  if (saving.value) return
  emit('close')
}

watch(
  () => props.show,
  (visible) => {
    if (visible) void loadSettings()
  },
  { immediate: true }
)
</script>
