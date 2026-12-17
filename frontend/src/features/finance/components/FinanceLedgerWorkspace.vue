<template>
  <div class="space-y-4">
    <div class="card p-4">
      <div class="flex flex-wrap items-end gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <button
            v-for="preset in presets"
            :key="preset.value"
            type="button"
            class="btn btn-secondary btn-sm"
            @click="applyPreset(preset.value)"
          >
            {{ preset.label }}
          </button>
        </div>
        <label class="flex items-center gap-2 text-sm text-gray-600 dark:text-dark-300">
          <span>{{ t('admin.finance.ledger.filters.startAt') }}</span>
          <input
            v-model="filters.start_at"
            type="date"
            class="input w-40"
            :title="t('admin.finance.ledger.filters.startAt')"
            data-test="ledger-start-at"
            @change="reloadFromFirstPage"
          />
        </label>
        <label class="flex items-center gap-2 text-sm text-gray-600 dark:text-dark-300">
          <span>{{ t('admin.finance.ledger.filters.endAt') }}</span>
          <input
            v-model="filters.end_at"
            type="date"
            class="input w-40"
            :title="t('admin.finance.ledger.filters.endAt')"
            data-test="ledger-end-at"
            @change="reloadFromFirstPage"
          />
        </label>
        <input
          v-model="filters.keyword"
          type="text"
          class="input w-full sm:w-60"
          :placeholder="t('admin.finance.ledger.filters.keywordPlaceholder')"
          :title="t('admin.finance.ledger.filters.keyword')"
          data-test="ledger-keyword"
          @input="debounceKeyword"
          @keyup.enter="reloadFromFirstPage"
        />
        <Select
          v-model="filters.operation"
          :options="operationOptions"
          class="w-44"
          data-test="ledger-operation"
          @change="reloadFromFirstPage"
        />
        <button
          type="button"
          class="btn btn-secondary"
          data-test="ledger-reset"
          @click="resetFilters"
        >
          {{ t('admin.finance.ledger.filters.reset') }}
        </button>
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="loadingSummary || loadingDaily || loadingTransactions"
          :title="t('common.refresh')"
          @click="reloadFromFirstPage"
        >
          <Icon
            name="refresh"
            size="md"
            :class="loadingSummary || loadingDaily || loadingTransactions ? 'animate-spin' : ''"
          />
        </button>
      </div>
      <p v-if="filtersError" class="input-error-text mt-2" data-test="ledger-filter-error">{{ filtersError }}</p>
    </div>

    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.ledger.cards.totalBalance') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-gray-900 dark:text-white" data-test="ledger-total-balance">
          {{ formatFinanceAmount(summary.total_balance) }}
        </p>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          {{
            t('admin.finance.ledger.cards.balanceSplit', {
              paid: formatFinanceAmount(summary.paid_balance),
              bonus: formatFinanceAmount(summary.bonus_balance),
            })
          }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.ledger.cards.rangeCost') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-primary-600 dark:text-primary-400" data-test="ledger-range-cost">
          {{ formatFinanceAmount(summary.range_total_cost) }}
        </p>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          {{
            t('admin.finance.ledger.cards.rangeCostSplit', {
              paid: formatFinanceAmount(summary.range_paid_cost),
              bonus: formatFinanceAmount(summary.range_bonus_cost),
            })
          }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.ledger.cards.rangeRequests') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-gray-900 dark:text-white" data-test="ledger-range-requests">
          {{ summary.range_requests }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.ledger.cards.todayCheckin') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-amber-600 dark:text-amber-400" data-test="ledger-checkin-amount">
          {{ formatFinanceAmount(summary.today_checkin_amount) }}
        </p>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          {{ t('admin.finance.ledger.cards.todayCheckinUsers', { count: summary.today_checkin_users }) }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.ledger.cards.debtUsers') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-red-600 dark:text-red-400" data-test="ledger-debt-users">
          {{ summary.debt_users }}
        </p>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          {{ t('admin.finance.ledger.cards.debtAmount', { amount: formatFinanceAmount(summary.debt_amount) }) }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.ledger.cards.frozenBalance') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-gray-900 dark:text-white" data-test="ledger-frozen-balance">
          {{ formatFinanceAmount(summary.frozen_balance) }}
        </p>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          {{
            t('admin.finance.ledger.cards.frozenSplit', {
              paid: formatFinanceAmount(summary.frozen_paid_balance),
              bonus: formatFinanceAmount(summary.frozen_bonus_balance),
            })
          }}
        </p>
      </div>
    </div>

    <div class="card overflow-hidden">
      <div class="border-b border-gray-200 px-4 py-3 dark:border-dark-700">
        <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.finance.ledger.credits.title') }}</h2>
      </div>
      <DataTable
        :columns="creditColumns"
        :data="summary.credits"
        :loading="loadingSummary"
        row-key="operation"
      >
        <template #empty>
          <p class="py-6 text-center text-sm text-gray-500 dark:text-dark-400">{{ t('admin.finance.ledger.credits.empty') }}</p>
        </template>
        <template #cell-operation="{ value }">
          <span class="badge badge-gray whitespace-nowrap">{{ operationLabel(value) }}</span>
        </template>
        <template #cell-paid_in="{ value }">
          <span class="font-mono text-sm text-gray-900 dark:text-white">{{ formatFinanceAmount(value) }}</span>
        </template>
        <template #cell-bonus_in="{ value }">
          <span class="font-mono text-sm text-gray-900 dark:text-white">{{ formatFinanceAmount(value) }}</span>
        </template>
        <template #cell-total_in="{ value }">
          <span class="font-mono text-sm font-medium text-emerald-600 dark:text-emerald-400">{{ formatFinanceAmount(value) }}</span>
        </template>
        <template #cell-count="{ value }">
          <span class="font-mono text-sm text-gray-700 dark:text-gray-300">{{ value }}</span>
        </template>
      </DataTable>
    </div>

    <div class="card overflow-hidden">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-200 px-4 py-3 dark:border-dark-700">
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
            :class="
              activeTab === 'daily'
                ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                : 'text-gray-600 hover:bg-gray-50 dark:text-dark-300 dark:hover:bg-dark-700'
            "
            data-test="ledger-tab-daily"
            @click="activeTab = 'daily'"
          >
            {{ t('admin.finance.ledger.tabs.daily') }}
          </button>
          <button
            type="button"
            class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
            :class="
              activeTab === 'transactions'
                ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                : 'text-gray-600 hover:bg-gray-50 dark:text-dark-300 dark:hover:bg-dark-700'
            "
            data-test="ledger-tab-transactions"
            @click="activeTab = 'transactions'"
          >
            {{ t('admin.finance.ledger.tabs.transactions') }}
          </button>
        </div>
        <p v-if="activeTab === 'daily'" class="text-xs text-gray-500 dark:text-dark-400">
          {{ dailySummaryText }}
        </p>
      </div>

      <template v-if="activeTab === 'daily'">
        <DataTable :columns="dailyColumns" :data="daily.items" :loading="loadingDaily" :row-key="dailyRowKey">
          <template #cell-date="{ value }">
            <span class="font-mono text-sm text-gray-900 dark:text-white">{{ value }}</span>
          </template>
          <template #cell-user="{ row }">
            <div class="min-w-0 space-y-0.5">
              <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.user_id }}</div>
              <div v-if="row.user_email" class="max-w-56 truncate text-xs text-gray-600 dark:text-dark-300" :title="row.user_email">
                {{ row.user_email }}
              </div>
              <div v-if="row.user_username" class="max-w-56 truncate text-xs text-gray-500 dark:text-dark-400">
                {{ row.user_username }}
              </div>
            </div>
          </template>
          <template #cell-paid_cost="{ value }">
            <span class="font-mono text-sm text-gray-900 dark:text-white">{{ formatFinanceAmount(value) }}</span>
          </template>
          <template #cell-bonus_cost="{ value }">
            <span class="font-mono text-sm text-gray-900 dark:text-white">{{ formatFinanceAmount(value) }}</span>
          </template>
          <template #cell-total_cost="{ value }">
            <span class="font-mono text-sm font-medium text-gray-900 dark:text-white">{{ formatFinanceAmount(value) }}</span>
          </template>
          <template #cell-requests="{ value }">
            <span class="font-mono text-sm text-gray-700 dark:text-gray-300">{{ value }}</span>
          </template>
        </DataTable>
        <Pagination
          v-if="daily.total > 0"
          :page="daily.page"
          :total="daily.total"
          :page-size="daily.page_size"
          @update:page="handleDailyPageChange"
          @update:pageSize="handleDailyPageSizeChange"
        />
      </template>

      <template v-else>
        <LedgerTransactionsTable
          mode="admin"
          :items="transactions.items"
          :loading="loadingTransactions"
        />
        <Pagination
          v-if="transactions.total > 0"
          :page="transactions.page"
          :total="transactions.total"
          :page-size="transactions.page_size"
          @update:page="handleTransactionPageChange"
          @update:pageSize="handleTransactionPageSizeChange"
        />
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import {
  getLedgerSummary,
  listLedgerDailyUsage,
  listLedgerTransactions,
} from '@/api/admin/finance'
import { extractI18nErrorMessage } from '@/utils/apiError'
import {
  LEDGER_OPERATION_OPTIONS,
  isLedgerDateRangeValid,
  ledgerOperationKey,
  resolveLedgerDatePreset,
  resolveLedgerTimezone,
} from '@/utils/ledger'
import { formatFinanceAmount } from '../decimal'
import LedgerTransactionsTable from './LedgerTransactionsTable.vue'
import type { Column } from '@/components/common/types'
import type {
  LedgerDailyUsage,
  LedgerListParams,
  LedgerSummary,
  LedgerTransaction,
} from '@/types/finance'
import type { LedgerDatePreset } from '@/utils/ledger'

const { t } = useI18n()
const appStore = useAppStore()

const initialRange = resolveLedgerDatePreset('today')
const filters = reactive({
  start_at: initialRange.start,
  end_at: initialRange.end,
  keyword: '',
  operation: '',
})
const filtersError = ref('')
const activeTab = ref<'daily' | 'transactions'>('daily')

const summary = ref<LedgerSummary>(emptySummary())
const loadingSummary = ref(false)
const loadingDaily = ref(false)
const loadingTransactions = ref(false)
const daily = reactive({
  items: [] as LedgerDailyUsage[],
  total: 0,
  page: 1,
  page_size: 20,
  pages: 1,
  summary: {
    paid_cost: '0.00000000',
    bonus_cost: '0.00000000',
    total_cost: '0.00000000',
    requests: 0,
  },
})
const transactions = reactive({
  items: [] as LedgerTransaction[],
  total: 0,
  page: 1,
  page_size: 20,
  pages: 1,
})

let keywordTimer: ReturnType<typeof setTimeout> | null = null
let summarySequence = 0
let dailySequence = 0
let transactionSequence = 0

const presets = computed<{ value: LedgerDatePreset; label: string }[]>(() => [
  { value: 'today', label: t('admin.finance.ledger.filters.today') },
  { value: '7d', label: t('admin.finance.ledger.filters.last7Days') },
  { value: '30d', label: t('admin.finance.ledger.filters.last30Days') },
])

const operationOptions = computed(() => [
  { value: '', label: t('admin.finance.ledger.filters.allOperations') },
  ...LEDGER_OPERATION_OPTIONS.map((option) => ({
    value: option.value,
    label: t(`admin.finance.ledger.operations.${option.key}`),
  })),
])

const creditColumns = computed<Column[]>(() => [
  { key: 'operation', label: t('admin.finance.ledger.credits.columns.operation') },
  { key: 'paid_in', label: t('admin.finance.ledger.credits.columns.paidIn') },
  { key: 'bonus_in', label: t('admin.finance.ledger.credits.columns.bonusIn') },
  { key: 'total_in', label: t('admin.finance.ledger.credits.columns.totalIn') },
  { key: 'count', label: t('admin.finance.ledger.credits.columns.count') },
])

const dailyColumns = computed<Column[]>(() => [
  { key: 'date', label: t('admin.finance.ledger.daily.columns.date') },
  { key: 'user', label: t('admin.finance.ledger.daily.columns.user') },
  { key: 'paid_cost', label: t('admin.finance.ledger.daily.columns.paidCost') },
  { key: 'bonus_cost', label: t('admin.finance.ledger.daily.columns.bonusCost') },
  { key: 'total_cost', label: t('admin.finance.ledger.daily.columns.totalCost') },
  { key: 'requests', label: t('admin.finance.ledger.daily.columns.requests') },
])

const dailySummaryText = computed(() =>
  t('admin.finance.ledger.daily.summary', {
    paid: formatFinanceAmount(daily.summary.paid_cost),
    bonus: formatFinanceAmount(daily.summary.bonus_cost),
    total: formatFinanceAmount(daily.summary.total_cost),
  })
)

function emptySummary(): LedgerSummary {
  return {
    total_balance: '0.00000000',
    paid_balance: '0.00000000',
    bonus_balance: '0.00000000',
    frozen_balance: '0.00000000',
    frozen_paid_balance: '0.00000000',
    frozen_bonus_balance: '0.00000000',
    range_paid_cost: '0.00000000',
    range_bonus_cost: '0.00000000',
    range_total_cost: '0.00000000',
    range_requests: 0,
    today_checkin_amount: '0.00000000',
    today_checkin_users: 0,
    debt_users: 0,
    debt_amount: '0.00000000',
    credits: [],
  }
}

function operationLabel(operation: string): string {
  const key = ledgerOperationKey(operation)
  if (key === 'other' && operation.trim()) return operation.trim()
  return t(`admin.finance.ledger.operations.${key}`)
}

function dailyRowKey(row: LedgerDailyUsage): string {
  return `${row.date}:${row.user_id}`
}

function reportError(error: unknown) {
  appStore.showError(
    extractI18nErrorMessage(error, t, 'admin.finance.errors', t('common.error'))
  )
}

function buildBaseParams(): LedgerListParams | null {
  if (!isLedgerDateRangeValid(filters.start_at, filters.end_at)) {
    filtersError.value = t('admin.finance.ledger.filters.dateRangeInvalid')
    return null
  }
  filtersError.value = ''
  return {
    start_at: filters.start_at || undefined,
    end_at: filters.end_at || undefined,
    keyword: filters.keyword.trim() || undefined,
    timezone: resolveLedgerTimezone(),
  }
}

async function loadSummary() {
  const params = buildBaseParams()
  if (!params) return
  const sequence = ++summarySequence
  loadingSummary.value = true
  try {
    const response = await getLedgerSummary(params)
    if (sequence !== summarySequence) return
    summary.value = response
  } catch (error) {
    if (sequence === summarySequence) reportError(error)
  } finally {
    if (sequence === summarySequence) loadingSummary.value = false
  }
}

async function loadDaily(targetPage: number = daily.page) {
  const params = buildBaseParams()
  if (!params) return
  const sequence = ++dailySequence
  loadingDaily.value = true
  try {
    const response = await listLedgerDailyUsage({
      ...params,
      page: targetPage,
      page_size: daily.page_size,
    })
    if (sequence !== dailySequence) return
    daily.items = response.items || []
    daily.total = Number(response.total || 0)
    daily.page = Number(response.page || targetPage)
    daily.pages = Number(response.pages || 1)
    if (Number(response.page_size) > 0) daily.page_size = Number(response.page_size)
    daily.summary = response.summary
  } catch (error) {
    if (sequence === dailySequence) reportError(error)
  } finally {
    if (sequence === dailySequence) loadingDaily.value = false
  }
}

async function loadTransactions(targetPage: number = transactions.page) {
  const params = buildBaseParams()
  if (!params) return
  const sequence = ++transactionSequence
  loadingTransactions.value = true
  try {
    const response = await listLedgerTransactions({
      ...params,
      operation: filters.operation || undefined,
      page: targetPage,
      page_size: transactions.page_size,
    })
    if (sequence !== transactionSequence) return
    transactions.items = response.items || []
    transactions.total = Number(response.total || 0)
    transactions.page = Number(response.page || targetPage)
    transactions.pages = Number(response.pages || 1)
    if (Number(response.page_size) > 0) transactions.page_size = Number(response.page_size)
  } catch (error) {
    if (sequence === transactionSequence) reportError(error)
  } finally {
    if (sequence === transactionSequence) loadingTransactions.value = false
  }
}

function reloadFromFirstPage() {
  if (keywordTimer) {
    clearTimeout(keywordTimer)
    keywordTimer = null
  }
  daily.page = 1
  transactions.page = 1
  void loadSummary()
  void loadDaily(1)
  void loadTransactions(1)
}

function debounceKeyword() {
  if (keywordTimer) clearTimeout(keywordTimer)
  keywordTimer = setTimeout(reloadFromFirstPage, 300)
}

function applyPreset(preset: LedgerDatePreset) {
  const range = resolveLedgerDatePreset(preset)
  filters.start_at = range.start
  filters.end_at = range.end
  reloadFromFirstPage()
}

function resetFilters() {
  const range = resolveLedgerDatePreset('today')
  filters.start_at = range.start
  filters.end_at = range.end
  filters.keyword = ''
  filters.operation = ''
  filtersError.value = ''
  reloadFromFirstPage()
}

function handleDailyPageChange(page: number) {
  daily.page = page
  void loadDaily(page)
}

function handleDailyPageSizeChange(size: number) {
  daily.page_size = size
  daily.page = 1
  void loadDaily(1)
}

function handleTransactionPageChange(page: number) {
  transactions.page = page
  void loadTransactions(page)
}

function handleTransactionPageSizeChange(size: number) {
  transactions.page_size = size
  transactions.page = 1
  void loadTransactions(1)
}

onMounted(() => {
  reloadFromFirstPage()
})

onBeforeUnmount(() => {
  if (keywordTimer) clearTimeout(keywordTimer)
  summarySequence += 1
  dailySequence += 1
  transactionSequence += 1
})
</script>
