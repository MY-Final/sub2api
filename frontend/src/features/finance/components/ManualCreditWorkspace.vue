<template>
  <div class="space-y-4">
    <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.summary.count') }}</p>
        <p class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white" data-test="manual-credit-summary-count">{{ summary.count }}</p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.summary.paidAmount') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-emerald-600 dark:text-emerald-400" data-test="manual-credit-summary-paid">{{ formatFinanceAmount(summary.paid_amount) }}</p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.summary.bonusAmount') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-amber-600 dark:text-amber-400" data-test="manual-credit-summary-bonus">{{ formatFinanceAmount(summary.bonus_amount) }}</p>
      </div>
      <div class="card p-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.summary.totalAmount') }}</p>
        <p class="mt-1 font-mono text-2xl font-semibold text-gray-900 dark:text-white" data-test="manual-credit-summary-total">{{ formatFinanceAmount(summary.total_amount) }}</p>
      </div>
    </div>

    <div class="card p-4">
      <div class="flex flex-wrap items-center gap-3">
        <div class="w-full sm:w-64">
          <input
            v-model="filters.keyword"
            type="text"
            class="input"
            :placeholder="t('admin.finance.filters.keywordPlaceholder')"
            :title="t('admin.finance.filters.keyword')"
            data-test="manual-credit-keyword"
            @input="debounceKeyword"
            @keyup.enter="reloadFromFirstPage"
          />
        </div>
        <Select
          v-model="filters.status"
          :options="statusOptions"
          class="w-36"
          data-test="manual-credit-status"
          @change="reloadFromFirstPage"
        />
        <input
          v-model="filters.user_id"
          type="text"
          inputmode="numeric"
          class="input w-28"
          :placeholder="t('admin.finance.filters.userIdPlaceholder')"
          :title="t('admin.finance.filters.userId')"
          data-test="manual-credit-user-id"
          @keyup.enter="reloadFromFirstPage"
        />
        <input
          v-model="filters.operator_id"
          type="text"
          inputmode="numeric"
          class="input w-32"
          :placeholder="t('admin.finance.filters.operatorIdPlaceholder')"
          :title="t('admin.finance.filters.operatorId')"
          data-test="manual-credit-operator-id"
          @keyup.enter="reloadFromFirstPage"
        />
        <input
          v-model="filters.start_at"
          type="date"
          class="input w-40"
          :title="t('admin.finance.filters.startAt')"
          data-test="manual-credit-start-at"
          @change="reloadFromFirstPage"
        />
        <input
          v-model="filters.end_at"
          type="date"
          class="input w-40"
          :title="t('admin.finance.filters.endAt')"
          data-test="manual-credit-end-at"
          @change="reloadFromFirstPage"
        />
        <button
          type="button"
          class="btn btn-secondary"
          :title="t('admin.finance.filters.reset')"
          data-test="manual-credit-reset"
          @click="resetFilters"
        >
          {{ t('admin.finance.filters.reset') }}
        </button>
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="loading"
          :title="t('common.refresh')"
          data-test="manual-credit-refresh"
          @click="loadManualCredits(pagination.page)"
        >
          <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
        </button>
        <div class="flex flex-1 flex-wrap items-center justify-end gap-2">
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="exporting || loading"
            data-test="manual-credit-export"
            @click="handleExport"
          >
            <Icon name="download" size="sm" />
            {{ exporting ? t('admin.finance.export.exporting') : t('admin.finance.actions.export') }}
          </button>
          <button
            type="button"
            class="btn btn-primary"
            data-test="manual-credit-create"
            @click="createDialogOpen = true"
          >
            <Icon name="plus" size="sm" />
            {{ t('admin.finance.actions.create') }}
          </button>
        </div>
      </div>
      <p v-if="filtersError" class="input-error-text mt-2" data-test="manual-credit-filter-error">{{ filtersError }}</p>
    </div>

    <div class="card p-4">
      <DataTable :columns="columns" :data="credits" :loading="loading" row-key="id">
        <template #cell-id="{ value }">
          <span class="font-mono text-sm text-gray-900 dark:text-white">#{{ value }}</span>
        </template>
        <template #cell-user="{ row }">
          <div class="min-w-0 space-y-0.5">
            <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.user_id }}</div>
            <div class="max-w-56 truncate text-sm text-gray-700 dark:text-gray-300" :title="row.user_email">{{ row.user_email || '-' }}</div>
            <div v-if="row.user_username" class="max-w-56 truncate text-xs text-gray-500 dark:text-dark-400">{{ row.user_username }}</div>
          </div>
        </template>
        <template #cell-paid_amount="{ value }">
          <span class="font-mono text-sm text-gray-900 dark:text-white">{{ formatFinanceAmount(value) }}</span>
        </template>
        <template #cell-bonus_amount="{ value }">
          <span class="font-mono text-sm text-gray-900 dark:text-white">{{ formatFinanceAmount(value) }}</span>
        </template>
        <template #cell-total_amount="{ value }">
          <span class="font-mono text-sm font-medium text-gray-900 dark:text-white">{{ formatFinanceAmount(value) }}</span>
        </template>
        <template #cell-reason="{ value }">
          <span class="block max-w-56 truncate text-sm text-gray-700 dark:text-gray-300" :title="value">{{ value || '-' }}</span>
        </template>
        <template #cell-operator="{ row }">
          <div class="space-y-0.5">
            <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.operator_id }}</div>
            <div v-if="row.operator_username" class="max-w-40 truncate text-xs text-gray-500 dark:text-dark-400">{{ row.operator_username }}</div>
          </div>
        </template>
        <template #cell-status="{ value }">
          <span class="badge" :class="value === 'reversed' ? 'badge-gray' : 'badge-success'" data-test="manual-credit-row-status">
            {{ statusLabel(value) }}
          </span>
        </template>
        <template #cell-created_at="{ value }">
          <span class="text-xs text-gray-600 dark:text-dark-300">{{ displayDateTime(value) }}</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="flex items-center gap-1">
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20"
              data-test="manual-credit-view"
              @click="openDetail(row)"
            >
              <Icon name="eye" size="sm" />
              {{ t('admin.finance.actions.detail') }}
            </button>
            <button
              v-if="row.status === 'completed'"
              type="button"
              class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
              data-test="manual-credit-reverse-open"
              @click="openReverse(row)"
            >
              <Icon name="swap" size="sm" />
              {{ t('admin.finance.actions.reverse') }}
            </button>
          </div>
        </template>
      </DataTable>
    </div>

    <Pagination
      v-if="pagination.total > 0"
      :page="pagination.page"
      :total="pagination.total"
      :page-size="pagination.page_size"
      @update:page="handlePageChange"
      @update:pageSize="handlePageSizeChange"
    />

    <ManualCreditFormDialog
      :show="createDialogOpen"
      @close="createDialogOpen = false"
      @success="handleCreateSuccess"
    />

    <ManualCreditDetailDialog
      :show="detailDialogOpen"
      :credit-id="detailCreditId"
      :reload-token="detailReloadToken"
      @close="detailDialogOpen = false"
      @reverse="handleDetailReverse"
    />

    <ManualCreditReverseDialog
      :show="reverseDialogOpen"
      :record="reverseTarget"
      @close="closeReverseDialog"
      @success="handleReverseSuccess"
      @refresh="handleReverseRefresh"
    />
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
  exportManualCredits,
  listManualCredits,
} from '@/api/admin/finance'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { downloadCsvBlob } from '@/utils/csv'
import { formatDateTime } from '@/utils/format'
import { formatFinanceAmount } from '../decimal'
import ManualCreditFormDialog from './ManualCreditFormDialog.vue'
import ManualCreditDetailDialog from './ManualCreditDetailDialog.vue'
import ManualCreditReverseDialog from './ManualCreditReverseDialog.vue'
import type { Column } from '@/components/common/types'
import type {
  FinanceMutationResult,
  ManualCredit,
  ManualCreditDetail,
  ManualCreditListParams,
  ManualCreditStatus,
  ManualCreditSummary,
} from '@/types/finance'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const exporting = ref(false)
const credits = ref<ManualCredit[]>([])
const summary = ref<ManualCreditSummary>({
  count: 0,
  paid_amount: '0.00000000',
  bonus_amount: '0.00000000',
  total_amount: '0.00000000',
})
const pagination = reactive({ page: 1, page_size: 20, total: 0, pages: 1 })
const filters = reactive({
  keyword: '',
  status: '' as ManualCreditStatus | '',
  user_id: '',
  operator_id: '',
  start_at: '',
  end_at: '',
})
const filtersError = ref('')

const createDialogOpen = ref(false)
const detailDialogOpen = ref(false)
const detailCreditId = ref<number | null>(null)
const detailReloadToken = ref(0)
const reverseDialogOpen = ref(false)
const reverseTarget = ref<ManualCredit | null>(null)

let debounceTimer: ReturnType<typeof setTimeout> | null = null
let loadSequence = 0

const statusOptions = computed(() => [
  { value: '', label: t('admin.finance.filters.allStatuses') },
  { value: 'completed', label: t('admin.finance.status.completed') },
  { value: 'reversed', label: t('admin.finance.status.reversed') },
])

const columns = computed<Column[]>(() => [
  { key: 'id', label: t('admin.finance.columns.id') },
  { key: 'user', label: t('admin.finance.columns.user') },
  { key: 'paid_amount', label: t('admin.finance.columns.paidAmount') },
  { key: 'bonus_amount', label: t('admin.finance.columns.bonusAmount') },
  { key: 'total_amount', label: t('admin.finance.columns.totalAmount') },
  { key: 'reason', label: t('admin.finance.columns.reason') },
  { key: 'operator', label: t('admin.finance.columns.operator') },
  { key: 'status', label: t('admin.finance.columns.status') },
  { key: 'created_at', label: t('admin.finance.columns.createdAt') },
  { key: 'actions', label: t('admin.finance.columns.actions') },
])

function userTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone
  } catch {
    return 'UTC'
  }
}

function statusLabel(status: string): string {
  return status === 'reversed'
    ? t('admin.finance.status.reversed')
    : t('admin.finance.status.completed')
}

function displayDateTime(value: string | null | undefined): string {
  if (!value) return '-'
  return formatDateTime(value) || '-'
}

function reportFilterError(message: string): null {
  filtersError.value = message
  appStore.showError(message)
  return null
}

function buildFilterParams(): ManualCreditListParams | null {
  let userId: number | undefined
  let operatorId: number | undefined
  const userIdText = filters.user_id.trim()
  const operatorIdText = filters.operator_id.trim()

  if (userIdText) {
    if (!/^[1-9]\d*$/.test(userIdText)) {
      return reportFilterError(t('admin.finance.filters.invalidUserId'))
    }
    userId = Number(userIdText)
  }
  if (operatorIdText) {
    if (!/^[1-9]\d*$/.test(operatorIdText)) {
      return reportFilterError(t('admin.finance.filters.invalidOperatorId'))
    }
    operatorId = Number(operatorIdText)
  }
  if (filters.start_at && filters.end_at && filters.start_at > filters.end_at) {
    return reportFilterError(t('admin.finance.filters.dateRangeInvalid'))
  }

  filtersError.value = ''
  return {
    user_id: userId,
    operator_id: operatorId,
    start_at: filters.start_at || undefined,
    end_at: filters.end_at || undefined,
    keyword: filters.keyword.trim() || undefined,
    status: filters.status,
    timezone: userTimezone(),
  }
}

async function loadManualCredits(targetPage: number = pagination.page) {
  const filterParams = buildFilterParams()
  if (!filterParams) return
  const sequence = ++loadSequence
  loading.value = true
  try {
    const response = await listManualCredits({
      ...filterParams,
      page: targetPage,
      page_size: pagination.page_size,
    })
    if (sequence !== loadSequence) return
    credits.value = response.items || []
    summary.value = response.summary || summary.value
    pagination.total = Number(response.total || 0)
    pagination.page = Number(response.page || targetPage)
    pagination.pages = Number(response.pages || 1)
    if (Number(response.page_size) > 0) {
      pagination.page_size = Number(response.page_size)
    }
  } catch (error) {
    if (sequence !== loadSequence) return
    appStore.showError(
      extractI18nErrorMessage(error, t, 'admin.finance.errors', t('common.error')),
    )
  } finally {
    if (sequence === loadSequence) {
      loading.value = false
    }
  }
}

function reloadFromFirstPage() {
  if (debounceTimer) {
    clearTimeout(debounceTimer)
    debounceTimer = null
  }
  pagination.page = 1
  void loadManualCredits(1)
}

function debounceKeyword() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => reloadFromFirstPage(), 300)
}

function resetFilters() {
  filters.keyword = ''
  filters.status = ''
  filters.user_id = ''
  filters.operator_id = ''
  filters.start_at = ''
  filters.end_at = ''
  filtersError.value = ''
  reloadFromFirstPage()
}

function handlePageChange(page: number) {
  pagination.page = page
  void loadManualCredits(page)
}

function handlePageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  void loadManualCredits(1)
}

async function handleExport() {
  if (exporting.value) return
  const filterParams = buildFilterParams()
  if (!filterParams) return
  exporting.value = true
  try {
    const result = await exportManualCredits(filterParams)
    downloadCsvBlob(result.filename, result.blob)
    appStore.showSuccess(t('admin.finance.export.success'))
  } catch (error) {
    appStore.showError(
      extractI18nErrorMessage(error, t, 'admin.finance.errors', t('admin.finance.export.failed')),
    )
  } finally {
    exporting.value = false
  }
}

function openDetail(record: ManualCredit) {
  detailCreditId.value = record.id
  detailDialogOpen.value = true
}

function openReverse(record: ManualCredit) {
  if (record.status !== 'completed') return
  detailDialogOpen.value = false
  reverseTarget.value = record
  reverseDialogOpen.value = true
}

function closeReverseDialog() {
  reverseDialogOpen.value = false
  reverseTarget.value = null
}

function handleCreateSuccess(result: FinanceMutationResult<ManualCredit>) {
  createDialogOpen.value = false
  appStore.showSuccess(
    result.replayed
      ? t('admin.finance.form.successReplayed')
      : t('admin.finance.form.success'),
  )
  reloadFromFirstPage()
}

function handleReverseSuccess(result: FinanceMutationResult<ManualCreditDetail>) {
  closeReverseDialog()
  detailReloadToken.value += 1
  appStore.showSuccess(
    result.replayed
      ? t('admin.finance.reverse.successReplayed')
      : t('admin.finance.reverse.success'),
  )
  reloadFromFirstPage()
}

function handleReverseRefresh() {
  void loadManualCredits(pagination.page)
}

function handleDetailReverse(record: ManualCredit) {
  openReverse(record)
}

onMounted(() => {
  void loadManualCredits(1)
})

onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
  loadSequence += 1
})
</script>
