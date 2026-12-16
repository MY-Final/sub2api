<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import {
  getResendConfig,
  getResendQuota,
  updateResendConfig,
  updateResendQuota,
  type ResendConfigUpdateRequest,
  type ResendConfigView,
  type ResendQuota,
} from '@/api/admin/email'
import { extractEmailErrorMessage } from '../viewModel'

const loading = ref(true)
const loadError = ref('')
const savingConfig = ref(false)
const savingQuota = ref(false)
const configError = ref('')
const quotaError = ref('')
const configNotice = ref('')
const quotaNotice = ref('')
const configView = ref<ResendConfigView>({
  api_key_configured: false,
  from: '',
  reply_to: '',
})
const configForm = reactive({
  api_key: '',
  from: '',
  reply_to: '',
  clear_api_key: false,
})
const quota = reactive<ResendQuota>({ daily: 100, monthly: 3000 })

async function loadResendSettings() {
  loading.value = true
  loadError.value = ''
  try {
    const [config, quotaResult] = await Promise.all([getResendConfig(), getResendQuota()])
    applyConfig(config)
    quota.daily = quotaResult.daily
    quota.monthly = quotaResult.monthly
  } catch (error) {
    loadError.value = extractEmailErrorMessage(error, '加载 Resend 配置失败')
  } finally {
    loading.value = false
  }
}

function applyConfig(view: ResendConfigView) {
  configView.value = view
  configForm.from = view.from ?? ''
  configForm.reply_to = view.reply_to ?? ''
  configForm.api_key = ''
  configForm.clear_api_key = false
}

async function saveConfig() {
  savingConfig.value = true
  configError.value = ''
  configNotice.value = ''
  try {
    const payload: ResendConfigUpdateRequest = {
      from: configForm.from,
      reply_to: configForm.reply_to,
    }
    if (configForm.clear_api_key) {
      payload.clear_api_key = true
    } else if (configForm.api_key.trim()) {
      payload.api_key = configForm.api_key.trim()
    }
    const saved = await updateResendConfig(payload)
    applyConfig(saved)
    configNotice.value = 'Resend 配置已保存'
  } catch (error) {
    configError.value = extractEmailErrorMessage(error, '保存 Resend 配置失败')
  } finally {
    savingConfig.value = false
  }
}

async function saveQuota() {
  savingQuota.value = true
  quotaError.value = ''
  quotaNotice.value = ''
  try {
    const daily = Number(quota.daily)
    const monthly = Number(quota.monthly)
    if (!Number.isInteger(daily) || daily < 0 || !Number.isInteger(monthly) || monthly < 0) {
      quotaError.value = '每日与每月配额必须为不小于 0 的整数'
      return
    }
    const saved = await updateResendQuota({ daily, monthly })
    quota.daily = saved.daily
    quota.monthly = saved.monthly
    quotaNotice.value = 'Resend 配额已保存'
  } catch (error) {
    quotaError.value = extractEmailErrorMessage(error, '保存 Resend 配额失败')
  } finally {
    savingQuota.value = false
  }
}

onMounted(() => {
  void loadResendSettings()
})
</script>

<template>
  <section class="space-y-5">
    <div v-if="loading" class="card p-8 text-center text-sm text-gray-500 dark:text-dark-300">
      正在加载 Resend 配置...
    </div>
    <div
      v-else-if="loadError"
      role="alert"
      class="rounded-xl border border-red-200 bg-red-50 p-5 dark:border-red-900 dark:bg-red-950/30"
    >
      <p class="text-sm text-red-700 dark:text-red-300">{{ loadError }}</p>
      <button type="button" class="btn btn-secondary btn-sm mt-3" @click="loadResendSettings">
        重试
      </button>
    </div>
    <template v-else>
      <div class="card p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">Resend 传输配置</h2>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
              用于通过 Resend HTTP API 投递已路由到 Resend 的邮件。
            </p>
          </div>
          <span
            class="inline-flex rounded-full px-2.5 py-1 text-xs font-medium"
            :class="
              configView.api_key_configured
                ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300'
                : 'bg-amber-50 text-amber-700 dark:bg-amber-950/40 dark:text-amber-300'
            "
          >
            {{ configView.api_key_configured ? 'API Key 已配置' : 'API Key 未配置' }}
          </span>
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
          <div class="md:col-span-2">
            <label class="input-label" for="email-resend-api-key">API Key</label>
            <input
              id="email-resend-api-key"
              v-model="configForm.api_key"
              type="password"
              autocomplete="new-password"
              class="input"
              :disabled="configForm.clear_api_key"
              :placeholder="configView.api_key_configured ? '已配置，留空保持不变' : '输入 Resend API Key'"
            />
            <label class="mt-2 inline-flex items-center gap-2 text-xs text-gray-600 dark:text-dark-200">
              <input
                v-model="configForm.clear_api_key"
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600"
              />
              清除已保存的 API Key
            </label>
            <p class="input-hint">读取接口仅返回配置状态，不回显 API Key 原文。</p>
          </div>
          <div>
            <label class="input-label" for="email-resend-from">发件人</label>
            <input
              id="email-resend-from"
              v-model="configForm.from"
              type="text"
              class="input"
              placeholder="Sub2API <noreply@example.com>"
            />
          </div>
          <div>
            <label class="input-label" for="email-resend-reply-to">回复地址</label>
            <input
              id="email-resend-reply-to"
              v-model="configForm.reply_to"
              type="email"
              class="input"
              placeholder="support@example.com"
            />
          </div>
        </div>
        <div class="mt-5 flex justify-end">
          <button type="button" class="btn btn-primary" :disabled="savingConfig" @click="saveConfig">
            {{ savingConfig ? '保存中...' : '保存 Resend 配置' }}
          </button>
        </div>
      </div>

      <div class="card p-5">
        <h2 class="text-base font-semibold text-gray-900 dark:text-white">Resend 配额</h2>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
          选定 Resend 且当日或当月投递量达到配额时，已配置 SMTP 时改走 SMTP，否则拒绝发送。
          填 0 表示该周期不设上限。
        </p>

        <div
          v-if="quotaError"
          role="alert"
          class="mt-4 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300"
        >
          {{ quotaError }}
        </div>
        <div
          v-if="quotaNotice"
          role="status"
          class="mt-4 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950/30 dark:text-emerald-300"
        >
          {{ quotaNotice }}
        </div>

        <div class="mt-5 grid gap-4 sm:grid-cols-2">
          <div>
            <label class="input-label" for="email-resend-daily-quota">每日配额</label>
            <input
              id="email-resend-daily-quota"
              v-model.number="quota.daily"
              type="number"
              min="0"
              step="1"
              class="input"
            />
            <p class="input-hint">默认 100。</p>
          </div>
          <div>
            <label class="input-label" for="email-resend-monthly-quota">每月配额</label>
            <input
              id="email-resend-monthly-quota"
              v-model.number="quota.monthly"
              type="number"
              min="0"
              step="1"
              class="input"
            />
            <p class="input-hint">默认 3000。</p>
          </div>
        </div>
        <div class="mt-5 flex justify-end">
          <button type="button" class="btn btn-primary" :disabled="savingQuota" @click="saveQuota">
            {{ savingQuota ? '保存中...' : '保存 Resend 配额' }}
          </button>
        </div>
      </div>
    </template>
  </section>
</template>
