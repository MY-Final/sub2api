<template>
  <section class="card" data-testid="token-activity-card">
    <div class="flex flex-wrap items-start justify-between gap-4 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <div class="flex items-start gap-3">
        <div class="rounded-xl bg-primary-100 p-2.5 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">
          <Icon name="activity" size="lg" />
        </div>
        <div>
          <h2 class="text-lg font-medium text-gray-900 dark:text-white">
            {{ t('profile.tokenActivity.title') }}
          </h2>
          <p class="mt-0.5 text-sm text-gray-500 dark:text-dark-400">
            {{ t('profile.tokenActivity.description') }}
          </p>
        </div>
      </div>
      <dl v-if="!loading && !error" class="flex flex-wrap items-center gap-x-6 gap-y-2 text-right">
        <div>
          <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('profile.tokenActivity.today') }}</dt>
          <dd class="text-base font-semibold tabular-nums text-gray-900 dark:text-white" :title="formatNumberLocaleString(todayTokens)">
            {{ formatCompactNumber(todayTokens) }}
          </dd>
        </div>
        <div>
          <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('profile.tokenActivity.last365Days') }}</dt>
          <dd class="text-base font-semibold tabular-nums text-gray-900 dark:text-white" :title="formatNumberLocaleString(totalTokens)">
            {{ formatCompactNumber(totalTokens) }}
          </dd>
        </div>
      </dl>
    </div>

    <div class="px-6 py-6">
      <div v-if="error" class="flex min-h-40 flex-col items-center justify-center gap-3 text-center">
        <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('profile.tokenActivity.loadFailed') }}</p>
        <button type="button" class="btn btn-secondary btn-sm" @click="load">{{ t('profile.tokenActivity.retry') }}</button>
      </div>
      <div v-else-if="loading" class="flex min-h-40 items-center justify-center">
        <Icon name="refresh" size="lg" class="animate-spin text-primary-500" />
      </div>
      <div v-else class="space-y-3 rounded-xl border border-gray-200 bg-gray-50/60 p-4 dark:border-dark-600 dark:bg-dark-800/60">
        <p :id="helpId" class="sr-only">{{ t('profile.tokenActivity.keyboardHint') }}</p>
        <div ref="scrollRef" role="region" :aria-label="t('profile.tokenActivity.calendar')" class="overflow-x-auto overflow-y-hidden">
          <table
            ref="gridRef"
            role="grid"
            :aria-label="t('profile.tokenActivity.calendar')"
            :aria-describedby="helpId"
            class="w-full table-fixed border-separate"
            style="border-spacing: 3px"
            :style="{ minWidth: `${weekCount * 14 + 32}px` }"
          >
            <thead>
              <tr>
                <th class="w-8 p-0" aria-hidden="true" />
                <th
                  v-for="week in weekCount"
                  :key="week"
                  scope="col"
                  class="h-5 overflow-visible whitespace-nowrap p-0 text-left text-[11px] font-normal text-gray-500 dark:text-dark-400"
                >
                  {{ months.get(week - 1) }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="weekday in 7" :key="weekday - 1">
                <td class="select-none whitespace-nowrap pr-1 text-right text-[10px] leading-none text-gray-500 dark:text-dark-400">
                  {{ weekday - 1 === 1 || weekday - 1 === 3 || weekday - 1 === 5 ? weekdayLabels[weekday - 1] : '' }}
                </td>
                <td v-for="week in weekCount" :key="week" class="p-0">
                  <button
                    v-if="dayAt(week - 1, weekday - 1)"
                    type="button"
                    :data-day="dayAt(week - 1, weekday - 1)!.timestamp"
                    :data-level="levelOf(dayAt(week - 1, weekday - 1)!)"
                    :aria-label="dayAt(week - 1, weekday - 1)!.label"
                    :aria-pressed="dayAt(week - 1, weekday - 1)!.timestamp === selectedDay?.timestamp"
                    :title="dayAt(week - 1, weekday - 1)!.label"
                    :tabindex="dayAt(week - 1, weekday - 1)!.timestamp === selectedDay?.timestamp ? 0 : -1"
                    :class="[
                      'block aspect-square h-auto w-full min-w-0 rounded-[3px] border-0 p-0 transition-opacity hover:opacity-80 focus-visible:z-10 focus-visible:ring-2 focus-visible:ring-primary-500',
                      COLORS[levelOf(dayAt(week - 1, weekday - 1)!)],
                      dayAt(week - 1, weekday - 1)!.timestamp === selectedDay?.timestamp ? 'ring-1 ring-primary-500 ring-offset-1 ring-offset-white dark:ring-offset-dark-800' : '',
                    ]"
                    @click="selectedTimestamp = dayAt(week - 1, weekday - 1)!.timestamp"
                    @focus="selectedTimestamp = dayAt(week - 1, weekday - 1)!.timestamp"
                    @keydown="onCellKeydown($event, dayAt(week - 1, weekday - 1)!)"
                  />
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3 text-xs text-gray-500 dark:text-dark-400">
          <p aria-live="polite">{{ selectedDay?.label }}</p>
          <div class="flex items-center gap-1" aria-hidden="true">
            <span>{{ t('profile.tokenActivity.less') }}</span>
            <span v-for="(color, index) in COLORS" :key="index" :class="['size-3 rounded-[3px]', color]" />
            <span>{{ t('profile.tokenActivity.more') }}</span>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { usageAPI } from '@/api/usage'
import { formatCompactNumber, formatNumberLocaleString } from '@/utils/format'
import { TOKEN_ACTIVITY_DAYS, formatLocalDate, loadTokenActivity, startOfLocalDay } from '@/utils/tokenActivity'

const COLORS = [
  'bg-gray-200 dark:bg-dark-700',
  'bg-emerald-200 dark:bg-emerald-950',
  'bg-emerald-400 dark:bg-emerald-800',
  'bg-emerald-500 dark:bg-emerald-600',
  'bg-emerald-600 dark:bg-emerald-400',
]
const DAY_MS = 86400 * 1000

interface ActivityDay {
  timestamp: number
  date: Date
  tokens: number
  label: string
}

const { t, locale } = useI18n()
const localeTag = computed(() => locale?.value || 'en')
const helpId = useId()
const scrollRef = ref<HTMLElement | null>(null)
const gridRef = ref<HTMLElement | null>(null)
const loading = ref(true)
const error = ref(false)
const today = ref(startOfLocalDay(new Date()))
const totals = ref<Map<string, number>>(new Map())
const selectedTimestamp = ref<number | null>(null)

const days = computed<ActivityDay[]>(() => {
  const dateFormatter = new Intl.DateTimeFormat(localeTag.value, { year: 'numeric', month: 'short', day: 'numeric' })
  return Array.from({ length: TOKEN_ACTIVITY_DAYS }, (_, index) => {
    const timestamp = today.value - (TOKEN_ACTIVITY_DAYS - 1 - index) * DAY_MS
    const date = new Date(timestamp)
    const tokens = totals.value.get(formatLocalDate(date)) ?? 0
    return {
      timestamp,
      date,
      tokens,
      label: t('profile.tokenActivity.dayLabel', {
        date: dateFormatter.format(date),
        value: formatCompactNumber(tokens),
        tokens: formatNumberLocaleString(tokens),
      }),
    }
  })
})

const firstWeekday = computed(() => days.value[0]?.date.getDay() ?? 0)
const weekCount = computed(() => Math.ceil((firstWeekday.value + days.value.length) / 7))
const maximum = computed(() => Math.max(0, ...days.value.map((day) => day.tokens)))
const totalTokens = computed(() => days.value.reduce((sum, day) => sum + day.tokens, 0))
const todayTokens = computed(() => days.value[days.value.length - 1]?.tokens ?? 0)
const selectedDay = computed(() => days.value.find((day) => day.timestamp === selectedTimestamp.value) ?? days.value[days.value.length - 1])

const months = computed(() => {
  const monthFormatter = new Intl.DateTimeFormat(localeTag.value, { month: 'short' })
  const labels = new Map<number, string>()
  days.value.forEach((day, index) => {
    if (index === 0 || day.date.getDate() === 1) {
      labels.set(Math.floor((firstWeekday.value + index) / 7), monthFormatter.format(day.date))
    }
  })
  return labels
})

const weekdayLabels = computed(() => {
  const formatter = new Intl.DateTimeFormat(localeTag.value, { weekday: 'short' })
  const baseSunday = startOfLocalDay(new Date(2024, 0, 7))
  return Array.from({ length: 7 }, (_, idx) => formatter.format(new Date(baseSunday + idx * DAY_MS)))
})

function dayAt(week: number, weekday: number): ActivityDay | undefined {
  const index = week * 7 + weekday - firstWeekday.value
  return days.value[index]
}

function levelOf(day: ActivityDay): number {
  return day.tokens > 0 && maximum.value > 0 ? Math.ceil((day.tokens / maximum.value) * 4) : 0
}

async function load(): Promise<void> {
  loading.value = true
  error.value = false
  try {
    totals.value = await loadTokenActivity(async (startDate, endDate) => {
      const response = await usageAPI.getDashboardTrend({ start_date: startDate, end_date: endDate, granularity: 'day' })
      return response.trend ?? []
    }, today.value)
    await nextTick()
    if (scrollRef.value) scrollRef.value.scrollLeft = scrollRef.value.scrollWidth
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

function onCellKeydown(event: KeyboardEvent, day: ActivityDay): void {
  const steps: Record<string, number> = { ArrowLeft: -7, ArrowRight: 7, ArrowUp: -1, ArrowDown: 1 }
  const step = steps[event.key]
  if (step == null) return
  event.preventDefault()
  const index = days.value.findIndex((item) => item.timestamp === day.timestamp)
  const next = days.value[Math.max(0, Math.min(index + step, days.value.length - 1))]
  gridRef.value?.querySelector<HTMLButtonElement>(`[data-day="${next.timestamp}"]`)?.focus()
}

onMounted(() => {
  void load()
})
</script>

