<template>
  <div class="space-y-4">
    <div
      class="inline-flex rounded-lg border border-gray-200 bg-gray-50 p-1 dark:border-dark-700 dark:bg-dark-800"
      role="tablist"
      :aria-label="t('admin.finance.refundCenter.title')"
    >
      <button
        type="button"
        role="tab"
        class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
        :class="tabClass(activeTab === 'queue')"
        :aria-selected="activeTab === 'queue'"
        data-test="refund-tab-queue"
        @click="switchTab('queue')"
      >
        {{ t('admin.finance.refundCenter.tabs.queue') }}
      </button>
      <button
        type="button"
        role="tab"
        class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
        :class="tabClass(activeTab === 'batches')"
        :aria-selected="activeTab === 'batches'"
        data-test="refund-tab-batches"
        @click="switchTab('batches')"
      >
        {{ t('admin.finance.refundCenter.tabs.batches') }}
      </button>
    </div>

    <template v-if="activeTab === 'queue'">
      <div class="card p-4">
        <div class="flex flex-wrap items-center gap-3">
          <div class="w-full sm:w-64">
            <input
              v-model="filters.keyword"
              type="text"
              class="input"
              :placeholder="t('admin.finance.refundCenter.filters.keywordPlaceholder')"
              :title="t('admin.finance.refundCenter.filters.keyword')"
              data-test="refund-queue-keyword"
              @input="debounceKeyword"
              @keyup.enter="reloadFromFirstPage"
            />
          </div>
          <Select
            v-model="filters.source_type"
            :options="sourceTypeOptions"
            class="w-40"
            data-test="refund-queue-source-type"
            @change="reloadFromFirstPage"
          />
          <Select
            v-model="filters.status"
            :options="statusOptions"
            class="w-36"
            data-test="refund-queue-status"
            @change="reloadFromFirstPage"
          />
          <input
            v-model="filters.start_at"
            type="date"
            class="input w-40"
            :title="t('admin.finance.refundCenter.filters.startAt')"
            data-test="refund-queue-start-at"
            @change="reloadFromFirstPage"
          />
          <input
            v-model="filters.end_at"
            type="date"
            class="input w-40"
            :title="t('admin.finance.refundCenter.filters.endAt')"
            data-test="refund-queue-end-at"
            @change="reloadFromFirstPage"
          />
          <button
            type="button"
            class="btn btn-secondary"
            :title="t('admin.finance.refundCenter.filters.reset')"
            data-test="refund-queue-reset"
            @click="resetFilters"
          >
            {{ t('admin.finance.refundCenter.filters.reset') }}
          </button>
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="loading"
            :title="t('common.refresh')"
            data-test="refund-queue-refresh"
            @click="loadQueue(pagination.page)"
          >
            <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
          </button>
          <span class="ml-auto text-sm text-gray-500 dark:text-dark-400" data-test="refund-queue-total">
            {{ t('admin.finance.refundCenter.summary.total') }}: {{ pagination.total }}
          </span>
        </div>
        <p v-if="filtersError" class="input-error-text mt-2" data-test="refund-queue-filter-error">
          {{ filtersError }}
        </p>
      </div>

      <div class="card flex flex-wrap items-center justify-between gap-3 p-3" data-test="refund-queue-selection">
        <div class="space-y-1">
          <p class="text-sm font-medium text-gray-900 dark:text-white" data-test="refund-selection-count">
            {{ t('admin.finance.refundCenter.selection.selectedCount', { count: selectedCount }) }}
            <span v-if="selectedCount > 0" class="ml-2 font-mono text-xs text-gray-500 dark:text-dark-400" data-test="refund-selection-total">
              {{ t('admin.finance.refundCenter.selection.selectedTotal', { amount: formattedSelectedTotal }) }}
            </span>
          </p>
          <p class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('admin.finance.refundCenter.selection.hint') }}
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="selectedCount === 0"
            data-test="refund-selection-clear"
            @click="clearSelection"
          >
            {{ t('admin.finance.refundCenter.selection.clear') }}
          </button>
          <button
            type="button"
            class="btn btn-primary"
            :disabled="selectedCount === 0"
            data-test="refund-batch-create-open"
            @click="openBatchDialog"
          >
            <Icon name="plus" size="sm" />
            {{ t('admin.finance.refundCenter.selection.createBatch') }} ({{ selectedCount }})
          </button>
        </div>
      </div>

      <RefundQueueTable
        :items="items"
        :loading="loading"
        selectable
        :selected-keys="selectedKeys"
        :selection-limit-reached="selectionLimitReached"
        @cash-refund="openCashRefund"
        @selection-change="handleSelectionChange"
      />

      <Pagination
        v-if="pagination.total > 0"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
    </template>

    <RefundBatches v-else @refresh="handleBatchesRefresh" />

    <CashRefundDialog
      :show="cashDialogOpen"
      :source="cashTarget"
      @close="closeCashDialog"
      @success="handleCashRefundSuccess"
      @refresh="handleCashRefundRefresh"
    />

    <RefundBatchCreateDialog
      :show="batchDialogOpen"
      :items="selectedItems"
      @close="closeBatchDialog"
      @success="handleBatchCreateSuccess"
      @refresh="handleBatchCreateRefresh"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { listRefundQueue } from '@/api/admin/finance'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatScaledFinanceAmount, parseSignedFinanceAmount } from '../decimal'
import RefundQueueTable from './RefundQueueTable.vue'
import CashRefundDialog from './CashRefundDialog.vue'
import RefundBatchCreateDialog from './RefundBatchCreateDialog.vue'
import RefundBatches from './RefundBatches.vue'
import type {
  FinanceMutationResult,
  RefundBatch,
  RefundQueueItem,
  RefundQueueParams,
  RefundQueueStatus,
  RefundRecord,
  RefundSourceType,
} from '@/types/finance'

const REFUND_BATCH_MAX_ITEMS = 200

const { t } = useI18n()
const appStore = useAppStore()

const activeTab = ref<'queue' | 'batches'>('queue')
const loading = ref(false)
const items = ref<RefundQueueItem[]>([])
const pagination = reactive({ page: 1, page_size: 20, total: 0, pages: 1 })
const filters = reactive({
  keyword: '',
  source_type: '' as RefundSourceType | '',
  status: 'unrefunded' as RefundQueueStatus | '',
  start_at: '',
  end_at: '',
})
const filtersError = ref('')

const selectedRows = ref<Record<string, RefundQueueItem>>({})
const cashDialogOpen = ref(false)
const cashTarget = ref<RefundQueueItem | null>(null)
const batchDialogOpen = ref(false)

let debounceTimer: ReturnType<typeof setTimeout> | null = null
let loadSequence = 0

const sourceTypeOptions = computed(() => [
  { value: '', label: t('admin.finance.refundCenter.filters.allSources') },
  { value: 'payment_order', label: t('admin.finance.refundCenter.filters.paymentOrder') },
  { value: 'manual_credit', label: t('admin.finance.refundCenter.filters.manualCredit') },
])

const statusOptions = computed(() => [
  { value: 'unrefunded', label: t('admin.finance.refundCenter.filters.unrefunded') },
  { value: 'all', label: t('admin.finance.refundCenter.filters.allStatuses') },
  { value: 'refundable', label: t('admin.finance.refundCenter.filters.refundable') },
  { value: 'processing', label: t('admin.finance.refundCenter.filters.processing') },
  { value: 'refunded', label: t('admin.finance.refundCenter.filters.refunded') },
])

const selectedKeys = computed(() => Object.keys(selectedRows.value))
const selectedItems = computed(() => Object.values(selectedRows.value))
const selectedCount = computed(() => selectedItems.value.length)
const selectionLimitReached = computed(() => selectedCount.value >= REFUND_BATCH_MAX_ITEMS)
const selectedTotal = computed(() =>
  selectedItems.value.reduce(
    (sum, row) => sum + (parseSignedFinanceAmount(row.amount) ?? 0n),
    0n,
  )
)
const formattedSelectedTotal = computed(() => formatScaledFinanceAmount(selectedTotal.value, 2))

function tabClass(active: boolean): string {
  if (active) {
    return 'bg-white text-primary-600 shadow-sm dark:bg-dark-900 dark:text-primary-400'
  }
  return 'text-gray-600 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'
}

function selectionKey(row: Pick<RefundQueueItem, 'source_type' | 'source_id'>): string {
  return `${row.source_type}:${row.source_id}`
}

function userTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone
  } catch {
    return 'UTC'
  }
}

function reportFilterError(message: string): null {
  filtersError.value = message
  appStore.showError(message)
  return null
}

function buildFilterParams(): RefundQueueParams | null {
  if (filters.start_at && filters.end_at && filters.start_at > filters.end_at) {
    return reportFilterError(t('admin.finance.refundCenter.filters.dateRangeInvalid'))
  }
  filtersError.value = ''
  return {
    source_type: filters.source_type,
    status: filters.status,
    keyword: filters.keyword.trim() || undefined,
    start_at: filters.start_at || undefined,
    end_at: filters.end_at || undefined,
    timezone: userTimezone(),
  }
}

function syncSelectionWithItems() {
  if (selectedCount.value === 0) return
  const pageRows = new Map(items.value.map((row) => [selectionKey(row), row]))
  const next: Record<string, RefundQueueItem> = { ...selectedRows.value }
  for (const [key, row] of pageRows) {
    if (!next[key]) continue
    if (!row.cash_eligible) {
      delete next[key]
      continue
    }
    next[key] = row
  }
  selectedRows.value = next
}

function clearSelection() {
  selectedRows.value = {}
}

function removeSelection(row: Pick<RefundQueueItem, 'source_type' | 'source_id'>) {
  const key = selectionKey(row)
  if (!selectedRows.value[key]) return
  const next = { ...selectedRows.value }
  delete next[key]
  selectedRows.value = next
}

function handleSelectionChange(keys: Array<string | number>) {
  const wanted = new Set(keys.map((key) => String(key)))
  const pageRows = new Map(items.value.map((row) => [selectionKey(row), row]))
  const next: Record<string, RefundQueueItem> = {}

  for (const key of selectedKeys.value) {
    if (wanted.has(key)) next[key] = selectedRows.value[key]
  }
  for (const key of wanted) {
    if (next[key]) continue
    const row = pageRows.get(key)
    if (!row?.cash_eligible) continue
    if (Object.keys(next).length >= REFUND_BATCH_MAX_ITEMS) break
    next[key] = row
  }
  selectedRows.value = next
}

async function loadQueue(targetPage: number = pagination.page) {
  const filterParams = buildFilterParams()
  if (!filterParams) return
  const sequence = ++loadSequence
  loading.value = true
  try {
    const response = await listRefundQueue({
      ...filterParams,
      page: targetPage,
      page_size: pagination.page_size,
    })
    if (sequence !== loadSequence) return
    items.value = response.items || []
    pagination.total = Number(response.total || 0)
    pagination.page = Number(response.page || targetPage)
    pagination.pages = Number(response.pages || 1)
    if (Number(response.page_size) > 0) {
      pagination.page_size = Number(response.page_size)
    }
    syncSelectionWithItems()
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
  clearSelection()
  pagination.page = 1
  void loadQueue(1)
}

function debounceKeyword() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    reloadFromFirstPage()
  }, 300)
}

function resetFilters() {
  filters.keyword = ''
  filters.source_type = ''
  filters.status = 'unrefunded'
  filters.start_at = ''
  filters.end_at = ''
  filtersError.value = ''
  reloadFromFirstPage()
}

function handlePageChange(page: number) {
  pagination.page = page
  void loadQueue(page)
}

function handlePageSizeChange(pageSize: number) {
  pagination.page_size = pageSize
  pagination.page = 1
  void loadQueue(1)
}

function switchTab(tab: 'queue' | 'batches') {
  if (activeTab.value === tab) return
  activeTab.value = tab
  if (tab === 'queue') {
    void loadQueue(pagination.page)
  }
}

function openCashRefund(row: RefundQueueItem) {
  if (!row.cash_eligible) return
  cashTarget.value = row
  cashDialogOpen.value = true
}

function closeCashDialog() {
  cashDialogOpen.value = false
  cashTarget.value = null
}

function handleCashRefundSuccess(result: FinanceMutationResult<RefundRecord>) {
  removeSelection(result.data)
  closeCashDialog()
  appStore.showSuccess(
    result.replayed
      ? t('admin.finance.refundCenter.cashDialog.successReplayed')
      : t('admin.finance.refundCenter.cashDialog.success'),
  )
  void loadQueue(pagination.page)
}

function handleCashRefundRefresh() {
  void loadQueue(pagination.page)
}

function openBatchDialog() {
  if (selectedCount.value === 0 || selectedCount.value > REFUND_BATCH_MAX_ITEMS) return
  batchDialogOpen.value = true
}

function closeBatchDialog() {
  batchDialogOpen.value = false
}

function handleBatchCreateSuccess(result: FinanceMutationResult<RefundBatch>) {
  batchDialogOpen.value = false
  clearSelection()
  activeTab.value = 'batches'
  appStore.showSuccess(
    result.replayed
      ? t('admin.finance.refundCenter.batchDialog.successReplayed')
      : t('admin.finance.refundCenter.batchDialog.success'),
  )
  void loadQueue(pagination.page)
}

function handleBatchCreateRefresh() {
  clearSelection()
  void loadQueue(pagination.page)
}

function handleBatchesRefresh() {
  void loadQueue(pagination.page)
}

onMounted(() => {
  void loadQueue(1)
})

onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
  loadSequence += 1
})
</script>
