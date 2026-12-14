<template>
  <div class="grid gap-6 lg:grid-cols-5">
    <section class="card p-4 sm:p-6 lg:col-span-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h2 class="font-semibold text-gray-900 dark:text-white">{{ t('checkin.calendar') }}</h2>
          <time :datetime="month" class="text-sm text-gray-500 dark:text-dark-400" aria-live="polite">{{ monthLabel }}</time>
        </div>
        <div class="flex items-center gap-1">
          <button class="btn btn-ghost btn-icon" :aria-label="t('checkin.previousMonth')" @click="moveMonth(-1)">
            <Icon name="chevronLeft" size="sm" />
          </button>
          <button class="btn btn-ghost px-2" :disabled="month === currentMonth" @click="selectMonth(currentMonth)">
            {{ t('common.today') }}
          </button>
          <button class="btn btn-ghost btn-icon" :aria-label="t('checkin.nextMonth')" @click="moveMonth(1)">
            <Icon name="chevronRight" size="sm" />
          </button>
        </div>
      </div>
      <div v-if="loading" class="mt-4 h-72 animate-pulse rounded-xl bg-gray-100 dark:bg-dark-700" role="status">
        <span class="sr-only">{{ t('common.loading') }}</span>
      </div>
      <div v-else-if="failed" class="py-12 text-center">
        <p role="alert" class="mb-4 text-sm text-gray-500 dark:text-dark-400">{{ t('checkin.loadFailed') }}</p>
        <button class="btn btn-secondary" @click="selectMonth(month)">{{ t('common.tryAgain') }}</button>
      </div>
      <template v-else>
        <div class="mt-4 grid grid-cols-7 gap-1 text-center sm:gap-2">
          <span v-for="weekday in weekdays" :key="weekday" class="py-2 text-xs text-gray-500 dark:text-dark-400">
            {{ weekday }}
          </span>
          <button
            v-for="day in days"
            :key="day.date"
            type="button"
            class="relative flex h-11 items-center justify-center rounded-lg text-sm tabular-nums sm:h-12"
            :class="[
              day.inMonth ? 'text-gray-700 dark:text-dark-200' : 'text-gray-300 dark:text-dark-600',
              day.date === current.today && 'ring-2 ring-inset ring-primary-500',
              day.amount !== undefined && 'bg-emerald-50 font-semibold hover:bg-emerald-100 dark:bg-emerald-900/30 dark:hover:bg-emerald-900/50'
            ]"
            :aria-label="day.label"
            :aria-current="day.date === current.today ? 'date' : undefined"
            :disabled="day.amount === undefined"
            :title="day.label"
            @click="selected = day.label"
          >
            {{ day.number }}
            <Icon v-if="day.amount !== undefined" name="check" size="xs" class="absolute bottom-0.5 text-emerald-600 dark:text-emerald-400" />
          </button>
        </div>
        <div class="mt-4 flex flex-wrap items-center gap-4 text-xs text-gray-500 dark:text-dark-400">
          <span class="flex items-center gap-2">
            <span class="h-3 w-3 rounded border-2 border-primary-500"></span>{{ t('common.today') }}
          </span>
          <span class="flex items-center gap-1">
            <Icon name="check" size="sm" class="text-emerald-600 dark:text-emerald-400" />{{ t('checkin.checked') }}
          </span>
          <span aria-live="polite" class="tabular-nums">{{ selected }}</span>
        </div>
      </template>
    </section>
    <section class="card p-4 sm:p-6 lg:col-span-2">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="font-semibold text-gray-900 dark:text-white">{{ t('checkin.records') }}</h2>
        <time :datetime="month" class="text-sm tabular-nums text-gray-500 dark:text-dark-400">{{ month }}</time>
      </div>
      <p v-if="loading || failed" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">
        {{ loading ? t('common.loading') : t('checkin.loadFailed') }}
      </p>
      <ul v-else-if="records.length" class="mt-4 max-h-80 divide-y divide-gray-100 overflow-y-auto dark:divide-dark-700">
        <li v-for="record in records" :key="record.checkin_date" class="flex flex-wrap items-center justify-between gap-2 py-3 text-sm tabular-nums">
          <time :datetime="record.checkin_date" class="text-gray-700 dark:text-dark-200">{{ record.checkin_date }}</time>
          <span class="font-medium text-emerald-700 dark:text-emerald-400">+{{ formatBalanceAmount(record.amount) }}</span>
        </li>
      </ul>
      <div v-else class="flex flex-col items-center gap-3 py-12 text-sm text-gray-500 sm:py-24 dark:text-dark-400">
        <Icon name="calendar" size="xl" />
        {{ t('checkin.empty') }}
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { userAPI, type CheckinRecord, type CheckinStatus } from '@/api/user'
import Icon from '@/components/icons/Icon.vue'
import { formatBalanceAmount } from '@/utils/balance'

const props = defineProps<{ current: CheckinStatus['stats'] }>()
const emit = defineEmits<{ refresh: [] }>()
const { t, locale } = useI18n()
const currentMonth = computed(() => props.current.today.slice(0, 7))
const month = ref(currentMonth.value)
const selected = ref('')
const history = ref<CheckinRecord[]>([])
const loading = ref(false)
const failed = ref(false)
let requestId = 0
const firstDay = computed(() => new Date(`${month.value}-01T00:00:00Z`))
const monthLabel = computed(() => firstDay.value.toLocaleDateString(locale.value, {
  month: 'long', year: 'numeric', timeZone: 'UTC'
}))
const records = computed(() => {
  const source = month.value === currentMonth.value ? props.current.records : history.value
  return [...source].sort((left, right) => right.checkin_date.localeCompare(left.checkin_date))
})

const days = computed(() => {
  const awards = new Map(records.value.map(record => [record.checkin_date, record.amount]))
  const first = firstDay.value
  const offset = (first.getUTCDay() + 6) % 7
  const last = new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0))
  const length = Math.ceil((offset + last.getUTCDate()) / 7) * 7
  return Array.from({ length }, (_, index) => {
    const day = new Date(first)
    day.setUTCDate(index + 1 - offset)
    const date = day.toISOString().slice(0, 10)
    const amount = awards.get(date)
    const label = amount === undefined ? date : `${date} ${t('checkin.checked')} +${formatBalanceAmount(amount)}`
    return { date, number: day.getUTCDate(), inMonth: date.startsWith(month.value), amount, label }
  })
})

const weekdays = computed(() => {
  const formatter = new Intl.DateTimeFormat(locale.value, { weekday: 'short', timeZone: 'UTC' })
  return days.value.slice(0, 7).map(day => formatter.format(new Date(day.date)))
})

function moveMonth(offset: number) {
  const target = new Date(firstDay.value)
  target.setUTCMonth(target.getUTCMonth() + offset)
  void selectMonth(target.toISOString().slice(0, 7))
}

async function selectMonth(target: string) {
  const currentRequest = ++requestId
  selected.value = ''
  month.value = target
  failed.value = false
  loading.value = target !== currentMonth.value
  if (!loading.value) return
  try {
    const result = await userAPI.getCheckinStatus(target)
    if (currentRequest !== requestId) return
    if (!result.enabled || result.stats.today !== props.current.today) {
      emit('refresh')
      return
    }
    history.value = result.stats.records
  } catch {
    if (currentRequest === requestId) failed.value = true
  } finally {
    if (currentRequest === requestId) loading.value = false
  }
}
</script>
