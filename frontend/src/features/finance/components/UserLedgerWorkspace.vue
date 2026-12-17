<template>
  <div class="space-y-4">
    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('ledger.cards.balance') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-gray-900 dark:text-white" data-test="user-ledger-balance">
          {{ formatFinanceAmount(snapshot.balance) }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('ledger.cards.paidBalance') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-emerald-600 dark:text-emerald-400" data-test="user-ledger-paid">
          {{ formatFinanceAmount(snapshot.paid_balance) }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('ledger.cards.bonusBalance') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-amber-600 dark:text-amber-400" data-test="user-ledger-bonus">
          {{ formatFinanceAmount(snapshot.bonus_balance) }}
        </p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('ledger.cards.frozenBalance') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-gray-900 dark:text-white" data-test="user-ledger-frozen">
          {{ formatFinanceAmount(snapshot.frozen_balance) }}
        </p>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          {{
            t('ledger.cards.frozenSplit', {
              paid: formatFinanceAmount(snapshot.frozen_paid_balance),
              bonus: formatFinanceAmount(snapshot.frozen_bonus_balance),
            })
          }}
        </p>
      </div>
    </div>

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
          <span>{{ t('ledger.filters.startAt') }}</span>
          <input
            v-model="filters.start_at"
            type="date"
            class="input w-40"
            :title="t('ledger.filters.startAt')"
            data-test="user-ledger-start-at"
            @change="reloadFromFirstPage"
          />
        </label>
        <label class="flex items-center gap-2 text-sm text-gray-600 dark:text-dark-300">
          <span>{{ t('ledger.filters.endAt') }}</span>
          <input
            v-model="filters.end_at"
            type="date"
            class="input w-40"
            :title="t('ledger.filters.endAt')"
            data-test="user-ledger-end-at"
            @change="reloadFromFirstPage"
          />
        </label>
        <Select
          v-model="filters.operation"
          :options="operationOptions"
          class="w-44"
          data-test="user-ledger-operation"
          @change="reloadFromFirstPage"
        />
        <button
          type="button"
          class="btn btn-secondary"
          data-test="user-ledger-reset"
          @click="resetFilters"
        >
          {{ t('ledger.filters.reset') }}
        </button>
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="loading"
          :title="t('common.refresh')"
          @click="loadLedger(pagination.page)"
        >
          <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
        </button>
      </div>
      <p v-if="filtersError" class="input-error-text mt-2" data-test="user-ledger-filter-error">{{ filtersError }}</p>
    </div>

    <div class="card overflow-hidden">
      <div class="flex items-center justify-between border-b border-gray-200 px-4 py-3 dark:border-dark-700">
        <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('ledger.title') }}</h2>
        <span class="text-xs text-gray-500 dark:text-dark-400">
          {{ t('ledger.table.summary', { total: pagination.total }) }}
        </span>
      </div>
      <LedgerTransactionsTable mode="user" :items="items" :loading="loading" />
      <Pagination
        v-if="pagination.total > 0"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { getMyLedger } from '@/api/ledger'
import { extractI18nErrorMessage } from '@/utils/apiError'
import {
  LEDGER_OPERATION_OPTIONS,
  isLedgerDateRangeValid,
  resolveLedgerDatePreset,
  resolveLedgerTimezone,
} from '@/utils/ledger'
import { formatFinanceAmount } from '../decimal'
import LedgerTransactionsTable from './LedgerTransactionsTable.vue'
import type { LedgerListParams, LedgerTransaction, UserLedgerSnapshot } from '@/types/finance'
import type { LedgerDatePreset } from '@/utils/ledger'

const { t } = useI18n()
const appStore = useAppStore()

const filters = reactive({
  start_at: '',
  end_at: '',
  operation: '',
})
const filtersError = ref('')
const loading = ref(false)
const snapshot = ref<UserLedgerSnapshot>({
  balance: '0.00000000',
  paid_balance: '0.00000000',
  bonus_balance: '0.00000000',
  frozen_balance: '0.00000000',
  frozen_paid_balance: '0.00000000',
  frozen_bonus_balance: '0.00000000',
})
const items = ref<LedgerTransaction[]>([])
const pagination = reactive({ page: 1, page_size: 20, total: 0, pages: 1 })

let loadSequence = 0

const presets = computed<{ value: LedgerDatePreset; label: string }[]>(() => [
  { value: 'today', label: t('ledger.filters.today') },
  { value: '7d', label: t('ledger.filters.last7Days') },
  { value: '30d', label: t('ledger.filters.last30Days') },
])

const operationOptions = computed(() => [
  { value: '', label: t('ledger.filters.allOperations') },
  ...LEDGER_OPERATION_OPTIONS.map((option) => ({
    value: option.value,
    label: t(`ledger.operations.${option.key}`),
  })),
])

function buildParams(page: number): LedgerListParams | null {
  if (!isLedgerDateRangeValid(filters.start_at, filters.end_at)) {
    filtersError.value = t('ledger.filters.dateRangeInvalid')
    return null
  }
  filtersError.value = ''
  return {
    start_at: filters.start_at || undefined,
    end_at: filters.end_at || undefined,
    operation: filters.operation || undefined,
    timezone: resolveLedgerTimezone(),
    page,
    page_size: pagination.page_size,
  }
}

async function loadLedger(targetPage: number = pagination.page) {
  const params = buildParams(targetPage)
  if (!params) return
  const sequence = ++loadSequence
  loading.value = true
  try {
    const response = await getMyLedger(params)
    if (sequence !== loadSequence) return
    snapshot.value = response.snapshot
    items.value = response.items || []
    pagination.total = Number(response.total || 0)
    pagination.page = Number(response.page || targetPage)
    pagination.pages = Number(response.pages || 1)
    if (Number(response.page_size) > 0) pagination.page_size = Number(response.page_size)
  } catch (error) {
    if (sequence === loadSequence) {
      appStore.showError(
        extractI18nErrorMessage(error, t, 'admin.finance.errors', t('common.error'))
      )
    }
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}

function reloadFromFirstPage() {
  pagination.page = 1
  void loadLedger(1)
}

function applyPreset(preset: LedgerDatePreset) {
  const range = resolveLedgerDatePreset(preset)
  filters.start_at = range.start
  filters.end_at = range.end
  reloadFromFirstPage()
}

function resetFilters() {
  filters.start_at = ''
  filters.end_at = ''
  filters.operation = ''
  filtersError.value = ''
  reloadFromFirstPage()
}

function handlePageChange(page: number) {
  pagination.page = page
  void loadLedger(page)
}

function handlePageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  void loadLedger(1)
}

onMounted(() => {
  void loadLedger(1)
})

onBeforeUnmount(() => {
  loadSequence += 1
})
</script>
