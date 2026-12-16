<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  getEmailStatistics,
  getResendQuota,
  type EmailStatistics,
  type ResendQuota,
} from '@/api/admin/email'
import { emailProviderLabel, emailPurposeLabel } from '../constants'
import {
  extractEmailErrorMessage,
  formatQuotaLimit,
  quotaUsagePercent,
} from '../viewModel'

const dayOptions = [7, 14, 30, 90]
const days = ref(14)
const loading = ref(true)
const loadError = ref('')
const stats = ref<EmailStatistics | null>(null)
const quota = ref<ResendQuota>({ daily: 100, monthly: 3000 })

const dailyUsagePercent = computed(() =>
  quotaUsagePercent(stats.value?.resend_today.delivered ?? 0, quota.value.daily)
)
const monthlyUsagePercent = computed(() =>
  quotaUsagePercent(stats.value?.resend_month.delivered ?? 0, quota.value.monthly)
)
const maxDailyDelivered = computed(() => {
  const rows = stats.value?.daily ?? []
  return Math.max(1, ...rows.map((row) => row.delivered))
})

async function loadStatistics() {
  loading.value = true
  loadError.value = ''
  try {
    const [statistics, quotaResult] = await Promise.all([
      getEmailStatistics(days.value),
      getResendQuota(),
    ])
    stats.value = statistics
    quota.value = quotaResult
  } catch (error) {
    loadError.value = extractEmailErrorMessage(error, '加载发送统计失败')
  } finally {
    loading.value = false
  }
}

function changeDays(nextDays: number) {
  days.value = nextDays
  void loadStatistics()
}

function dailyBarWidth(delivered: number): string {
  const percent = Math.round((delivered / maxDailyDelivered.value) * 100)
  return `${Math.max(2, percent)}%`
}

onMounted(() => {
  void loadStatistics()
})
</script>

<template>
  <section class="space-y-5">
    <div class="card p-5">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">发送统计</h2>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
            按日期、用途与传输聚合投递与失败次数；当月与当日数据用于 Resend 配额判断。
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <div class="flex items-center gap-2">
            <label class="text-xs text-gray-500 dark:text-dark-400" for="email-statistics-days">
              明细范围
            </label>
            <select
              id="email-statistics-days"
              class="input w-24 py-1.5 text-xs"
              :value="days"
              @change="changeDays(Number(($event.target as HTMLSelectElement).value))"
            >
              <option v-for="option in dayOptions" :key="option" :value="option">
                {{ option }} 天
              </option>
            </select>
          </div>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="loadStatistics">
            {{ loading ? '刷新中...' : '刷新' }}
          </button>
        </div>
      </div>

      <div
        v-if="loadError"
        role="alert"
        class="mt-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300"
      >
        <p>{{ loadError }}</p>
        <button type="button" class="btn btn-secondary btn-sm mt-3" @click="loadStatistics">重试</button>
      </div>
    </div>

    <template v-if="!loadError">
      <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <div class="card p-5">
          <p class="text-xs text-gray-500 dark:text-dark-400">今日总计</p>
          <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ stats?.today.delivered ?? 0 }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">投递成功</p>
          <p class="mt-3 text-xs text-red-600 dark:text-red-400">
            失败 {{ stats?.today.failed ?? 0 }} 次
          </p>
        </div>
        <div class="card p-5">
          <p class="text-xs text-gray-500 dark:text-dark-400">本月总计</p>
          <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ stats?.month.delivered ?? 0 }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">投递成功</p>
          <p class="mt-3 text-xs text-red-600 dark:text-red-400">
            失败 {{ stats?.month.failed ?? 0 }} 次
          </p>
        </div>
        <div class="card p-5">
          <div class="flex items-start justify-between gap-2">
            <p class="text-xs text-gray-500 dark:text-dark-400">Resend 今日</p>
            <span class="text-[11px] text-gray-400">
              配额 {{ formatQuotaLimit(quota.daily) }}
            </span>
          </div>
          <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ stats?.resend_today.delivered ?? 0 }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
            占每日配额 {{ dailyUsagePercent }}%
          </p>
          <div class="mt-3 h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
            <div
              class="h-full rounded-full bg-primary-500 transition-all"
              :style="{ width: `${dailyUsagePercent}%` }"
            />
          </div>
        </div>
        <div class="card p-5">
          <div class="flex items-start justify-between gap-2">
            <p class="text-xs text-gray-500 dark:text-dark-400">Resend 本月</p>
            <span class="text-[11px] text-gray-400">
              配额 {{ formatQuotaLimit(quota.monthly) }}
            </span>
          </div>
          <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ stats?.resend_month.delivered ?? 0 }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
            占每月配额 {{ monthlyUsagePercent }}%
          </p>
          <div class="mt-3 h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
            <div
              class="h-full rounded-full bg-indigo-500 transition-all"
              :style="{ width: `${monthlyUsagePercent}%` }"
            />
          </div>
        </div>
      </div>

      <div
        v-if="stats && !stats.resend_in_use"
        class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-800 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-200"
      >
        当前全局与各用途均未选择 Resend，Resend 配额暂不会被消耗。
      </div>

      <div class="grid gap-5 xl:grid-cols-2">
        <div class="card p-5">
          <div class="mb-4 flex items-center justify-between gap-3">
            <div>
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">按用途汇总</h3>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
                当前自然月，按用途与传输聚合
              </p>
            </div>
            <span class="text-xs text-gray-500 dark:text-dark-400">
              全局：{{ emailProviderLabel(stats?.provider ?? 'smtp') }}
            </span>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
              <thead>
                <tr class="text-left text-xs uppercase tracking-wide text-gray-500 dark:text-dark-400">
                  <th class="px-2 py-2 font-medium">用途</th>
                  <th class="px-2 py-2 font-medium">传输</th>
                  <th class="px-2 py-2 text-right font-medium">成功</th>
                  <th class="px-2 py-2 text-right font-medium">失败</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                <tr v-for="row in stats?.purposes ?? []" :key="`${row.purpose}:${row.provider}`">
                  <td class="px-2 py-2.5">
                    <p class="text-gray-900 dark:text-white">{{ emailPurposeLabel(row.purpose) }}</p>
                    <p class="font-mono text-xs text-gray-400">{{ row.purpose }}</p>
                  </td>
                  <td class="px-2 py-2.5 text-gray-600 dark:text-dark-200">
                    {{ emailProviderLabel(row.provider) }}
                  </td>
                  <td class="px-2 py-2.5 text-right font-medium text-gray-900 dark:text-white">
                    {{ row.delivered }}
                  </td>
                  <td class="px-2 py-2.5 text-right text-red-600 dark:text-red-400">
                    {{ row.failed }}
                  </td>
                </tr>
                <tr v-if="(stats?.purposes.length ?? 0) === 0">
                  <td colspan="4" class="px-2 py-8 text-center text-xs text-gray-400">
                    本月暂无发送记录
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div class="card p-5">
          <div class="mb-4">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">逐日明细</h3>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
              {{ stats?.start_date }} 至 {{ stats?.end_date }}
            </p>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
              <thead>
                <tr class="text-left text-xs uppercase tracking-wide text-gray-500 dark:text-dark-400">
                  <th class="px-2 py-2 font-medium">日期</th>
                  <th class="px-2 py-2 font-medium">用途 / 传输</th>
                  <th class="px-2 py-2 font-medium">投递量</th>
                  <th class="px-2 py-2 text-right font-medium">成功 / 失败</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
                <tr v-for="row in stats?.daily ?? []" :key="`${row.date}:${row.purpose}:${row.provider}`">
                  <td class="whitespace-nowrap px-2 py-2.5 font-mono text-xs text-gray-600 dark:text-dark-200">
                    {{ row.date }}
                  </td>
                  <td class="px-2 py-2.5">
                    <p class="text-gray-900 dark:text-white">
                      {{ emailPurposeLabel(row.purpose) }}
                      <span class="text-xs text-gray-400"> · {{ emailProviderLabel(row.provider) }}</span>
                    </p>
                    <div class="mt-1.5 h-1.5 w-32 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
                      <div
                        class="h-full rounded-full bg-primary-500"
                        :style="{ width: dailyBarWidth(row.delivered) }"
                      />
                    </div>
                  </td>
                  <td class="px-2 py-2.5 font-medium text-gray-900 dark:text-white">
                    {{ row.delivered }}
                  </td>
                  <td class="whitespace-nowrap px-2 py-2.5 text-right text-xs">
                    <span class="text-emerald-600 dark:text-emerald-400">{{ row.delivered }}</span>
                    <span class="text-gray-300 dark:text-dark-600"> / </span>
                    <span class="text-red-600 dark:text-red-400">{{ row.failed }}</span>
                  </td>
                </tr>
                <tr v-if="(stats?.daily.length ?? 0) === 0">
                  <td colspan="4" class="px-2 py-8 text-center text-xs text-gray-400">
                    所选范围内暂无发送记录
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </template>
  </section>
</template>
