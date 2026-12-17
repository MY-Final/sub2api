<template>
  <div class="space-y-4">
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

    <RefundQueueTable
      :items="items"
      :loading="loading"
      @cash-refund="openCashRefund"
    />

    <Pagination
      v-if="pagination.total > 0"
      :page="pagination.page"
      :total="pagination.total"
      :page-size="pagination.page_size"
      @update:page="handlePageChange"
      @update:pageSize="handlePageSizeChange"
    />

    <CashRefundDialog
      :show="cashDialogOpen"
      :source="cashTarget"
      @close="closeCashDialog"
      @success="handleCashRefundSuccess"
      @refresh="handleCashRefundRefresh"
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
import RefundQueueTable from './RefundQueueTable.vue'
import CashRefundDialog from './CashRefundDialog.vue'
import type {
  FinanceMutationResult,
  RefundQueueItem,
  RefundQueueParams,
  RefundQueueStatus,
  RefundRecord,
  RefundSourceType,
} from '@/types/finance'

const { t } = useI18n()
const appStore = useAppStore()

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

const cashDialogOpen = ref(false)
const cashTarget = ref<RefundQueueItem | null>(null)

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

onMounted(() => {
  void loadQueue(1)
})

onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
  loadSequence += 1
})
</script>
