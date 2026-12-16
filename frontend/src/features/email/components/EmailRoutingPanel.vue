<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import {
  getEmailPurposeRouting,
  updateEmailPurposeRouting,
  type EmailPurposeRouting,
} from '@/api/admin/email'
import { EMAIL_PURPOSES, emailProviderLabel } from '../constants'
import { extractEmailErrorMessage } from '../viewModel'

const loading = ref(true)
const loadError = ref('')
const saving = ref(false)
const actionError = ref('')
const notice = ref('')
const routing = reactive<EmailPurposeRouting>({
  global: 'smtp',
  purposes: {},
})

function applyRouting(input: EmailPurposeRouting) {
  routing.global = input.global === 'resend' ? 'resend' : 'smtp'
  for (const purpose of EMAIL_PURPOSES) {
    const value = input.purposes?.[purpose.key]
    routing.purposes[purpose.key] = value === 'smtp' || value === 'resend' ? value : ''
  }
}

async function loadRouting() {
  loading.value = true
  loadError.value = ''
  try {
    const result = await getEmailPurposeRouting()
    applyRouting(result)
  } catch (error) {
    loadError.value = extractEmailErrorMessage(error, '加载用途分流配置失败')
  } finally {
    loading.value = false
  }
}

async function saveRouting() {
  saving.value = true
  actionError.value = ''
  notice.value = ''
  try {
    const payload: EmailPurposeRouting = {
      global: routing.global,
      purposes: { ...routing.purposes },
    }
    const saved = await updateEmailPurposeRouting(payload)
    applyRouting(saved)
    notice.value = '用途分流配置已保存'
  } catch (error) {
    actionError.value = extractEmailErrorMessage(error, '保存用途分流配置失败')
  } finally {
    saving.value = false
  }
}

function effectiveProvider(purpose: string): string {
  return routing.purposes[purpose] || routing.global
}

onMounted(() => {
  void loadRouting()
})
</script>

<template>
  <section class="space-y-5">
    <div class="card p-5">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">用途分流</h2>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
            为每类邮件指定 SMTP 或 Resend；未指定的用途跟随全局传输选择。
          </p>
        </div>
        <div class="flex items-center gap-2">
          <label class="text-xs text-gray-500 dark:text-dark-400" for="email-global-provider">
            全局传输
          </label>
          <select
            id="email-global-provider"
            v-model="routing.global"
            class="input w-32 py-1.5 text-xs"
            :disabled="loading || saving"
          >
            <option value="smtp">SMTP</option>
            <option value="resend">Resend</option>
          </select>
        </div>
      </div>

      <div v-if="loading" class="mt-6 text-sm text-gray-500 dark:text-dark-300">
        正在加载用途分流配置...
      </div>
      <div
        v-else-if="loadError"
        role="alert"
        class="mt-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300"
      >
        <p>{{ loadError }}</p>
        <button type="button" class="btn btn-secondary btn-sm mt-3" @click="loadRouting">重试</button>
      </div>
      <template v-else>
        <div
          v-if="actionError"
          role="alert"
          class="mt-4 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300"
        >
          {{ actionError }}
        </div>
        <div
          v-if="notice"
          role="status"
          class="mt-4 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950/30 dark:text-emerald-300"
        >
          {{ notice }}
        </div>

        <div class="mt-5 overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
            <thead>
              <tr class="text-left text-xs uppercase tracking-wide text-gray-500 dark:text-dark-400">
                <th class="px-3 py-2 font-medium">用途</th>
                <th class="px-3 py-2 font-medium">说明</th>
                <th class="px-3 py-2 font-medium">指定传输</th>
                <th class="px-3 py-2 font-medium">实际传输</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
              <tr v-for="purpose in EMAIL_PURPOSES" :key="purpose.key">
                <td class="px-3 py-3">
                  <p class="font-medium text-gray-900 dark:text-white">{{ purpose.label }}</p>
                  <p class="mt-0.5 font-mono text-xs text-gray-400">{{ purpose.key }}</p>
                </td>
                <td class="px-3 py-3 text-xs text-gray-500 dark:text-dark-300">
                  {{ purpose.description }}
                </td>
                <td class="px-3 py-3">
                  <select
                    v-model="routing.purposes[purpose.key]"
                    class="input w-36 py-1.5 text-xs"
                    :aria-label="`${purpose.label}传输选择`"
                    :disabled="saving"
                  >
                    <option value="">跟随全局</option>
                    <option value="smtp">SMTP</option>
                    <option value="resend">Resend</option>
                  </select>
                </td>
                <td class="px-3 py-3">
                  <span
                    class="inline-flex rounded-full px-2.5 py-1 text-xs font-medium"
                    :class="
                      effectiveProvider(purpose.key) === 'resend'
                        ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-950/40 dark:text-indigo-300'
                        : 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-200'
                    "
                  >
                    {{ emailProviderLabel(effectiveProvider(purpose.key)) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="mt-5 flex justify-end">
          <button type="button" class="btn btn-primary" :disabled="saving" @click="saveRouting">
            {{ saving ? '保存中...' : '保存用途分流' }}
          </button>
        </div>
      </template>
    </div>
  </section>
</template>
