<template>
  <div class="space-y-4">
    <div class="card p-4">
      <div class="flex flex-wrap items-center gap-3">
        <Select
          v-model="filters.status"
          :options="statusOptions"
          class="w-40"
          data-test="refund-batch-status-filter"
          @change="reloadFromFirstPage"
        />
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="loading"
          :title="t('common.refresh')"
          data-test="refund-batches-refresh"
          @click="loadBatches(pagination.page)"
        >
          <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
        </button>
        <span class="ml-auto text-sm text-gray-500 dark:text-dark-400" data-test="refund-batches-total">
          {{ t('admin.finance.refundCenter.batches.total') }}: {{ pagination.total }}
        </span>
      </div>
      <p class="mt-2 text-xs text-gray-500 dark:text-dark-400">
        {{ t('admin.finance.refundCenter.batches.description') }}
      </p>
    </div>

    <div v-if="loading && batches.length === 0" class="space-y-3" data-test="refund-batches-loading">
      <div v-for="i in 3" :key="i" class="card p-4">
        <div class="h-4 w-40 animate-pulse rounded bg-gray-200 dark:bg-dark-700"></div>
        <div class="mt-3 h-3 w-64 animate-pulse rounded bg-gray-200 dark:bg-dark-700"></div>
      </div>
    </div>

    <div v-else-if="batches.length === 0" class="card p-12 text-center text-sm text-gray-500 dark:text-dark-400" data-test="refund-batches-empty">
      {{ t('admin.finance.refundCenter.batches.empty') }}
    </div>

    <div v-else class="space-y-3">
      <article
        v-for="batch in batches"
        :key="batch.id"
        class="card p-4"
        :data-test="`refund-batch-card-${batch.id}`"
      >
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-mono text-sm font-semibold text-gray-900 dark:text-white">#{{ batch.id }}</span>
              <span class="badge" :class="batchStatusClass(batch.status)" data-test="refund-batch-status">
                {{ batchStatusLabel(batch.status) }}
              </span>
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ displayDateTime(batch.created_at) }}</span>
            </div>
            <p class="max-w-3xl break-words text-sm text-gray-700 dark:text-gray-300" :title="batch.reason">
              {{ batch.reason }}
            </p>
          </div>
          <button
            type="button"
            class="btn btn-secondary"
            data-test="refund-batch-view"
            @click="openDetail(batch.id)"
          >
            <Icon name="eye" size="sm" />
            {{ t('admin.finance.refundCenter.batches.actions.view') }}
          </button>
        </div>

        <div class="mt-3 flex flex-wrap items-center gap-3 text-xs text-gray-500 dark:text-dark-400">
          <span class="font-mono">
            {{ t('admin.finance.refundCenter.batches.progress', { processed: batch.processed_count, total: batch.total_count }) }}
          </span>
          <span class="text-emerald-600 dark:text-emerald-400">
            {{ t('admin.finance.refundCenter.batches.succeededCount', { count: batch.succeeded_count }) }}
          </span>
          <span :class="batch.failed_count > 0 ? 'text-red-600 dark:text-red-400' : ''">
            {{ t('admin.finance.refundCenter.batches.failedCount', { count: batch.failed_count }) }}
          </span>
        </div>
        <div class="mt-2 h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700" aria-hidden="true">
          <div
            class="h-full rounded-full bg-primary-500 transition-all"
            :style="{ width: `${batchProgress(batch)}%` }"
          ></div>
        </div>
        <p v-if="batch.error_message" class="mt-2 text-xs text-red-600 dark:text-red-400">
          {{ batch.error_message }}
        </p>
      </article>
    </div>

    <Pagination
      v-if="pagination.total > 0"
      :page="pagination.page"
      :total="pagination.total"
      :page-size="pagination.page_size"
      @update:page="handlePageChange"
      @update:pageSize="handlePageSizeChange"
    />

    <BaseDialog
      :show="detailOpen"
      :title="detail ? t('admin.finance.refundCenter.batches.detail.title') + ` #${detail.id}` : t('admin.finance.refundCenter.batches.detail.title')"
      width="extra-wide"
      @close="closeDetail"
    >
      <div v-if="detailLoading && !detail" class="py-8 text-center text-sm text-gray-500 dark:text-dark-400">
        {{ t('admin.finance.refundCenter.batches.detail.loading') }}
      </div>
      <div
        v-else-if="detailError"
        class="space-y-3 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300"
        data-test="refund-batch-detail-error"
      >
        <p>{{ detailError }}</p>
        <button type="button" class="btn btn-secondary" @click="loadDetail(detailId)">
          {{ t('common.retry') }}
        </button>
      </div>
      <div v-else-if="detail" class="space-y-4">
        <div class="grid gap-3 rounded-lg border border-gray-100 bg-gray-50 p-4 text-sm sm:grid-cols-2 dark:border-dark-700 dark:bg-dark-800">
          <div>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.batchDialog.reason') }}</p>
            <p class="mt-1 break-words text-gray-900 dark:text-white">{{ detail.reason }}</p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <span class="badge" :class="batchStatusClass(detail.status)">
              {{ batchStatusLabel(detail.status) }}
            </span>
            <span class="font-mono text-xs text-gray-600 dark:text-dark-300">
              {{ t('admin.finance.refundCenter.batches.progress', { processed: detail.processed_count, total: detail.total_count }) }}
            </span>
          </div>
          <div>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.batches.columns.createdAt') }}</p>
            <p class="mt-1 text-gray-900 dark:text-white">{{ displayDateTime(detail.created_at) }}</p>
          </div>
          <div>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.batches.detail.finishedAt') }}</p>
            <p class="mt-1 text-gray-900 dark:text-white">{{ displayDateTime(detail.finished_at) }}</p>
          </div>
        </div>

        <p v-if="detail.error_message" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300">
          {{ detail.error_message }}
        </p>

        <div class="rounded-lg border border-gray-100 dark:border-dark-700">
          <DataTable :columns="itemColumns" :data="detail.items || []" row-key="id">
            <template #cell-source="{ row }">
              <div class="min-w-0 space-y-0.5 text-left">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="badge" :class="row.source_type === 'manual_credit' ? 'badge-primary' : 'badge-gray'">
                    {{ sourceTypeLabel(row.source_type) }}
                  </span>
                  <span class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.source_id }}</span>
                </div>
                <div v-if="row.reference" class="max-w-56 truncate font-mono text-xs text-gray-500 dark:text-dark-400" :title="row.reference">
                  {{ row.reference }}
                </div>
              </div>
            </template>
            <template #cell-user="{ row }">
              <div class="min-w-0 space-y-0.5 text-left">
                <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.user_id }}</div>
                <div class="max-w-56 truncate text-xs text-gray-600 dark:text-dark-300" :title="row.user_email">
                  {{ row.user_email || '-' }}
                </div>
              </div>
            </template>
            <template #cell-amount="{ row }">
              <span class="font-mono text-sm text-gray-900 dark:text-white">{{ formatFinanceAmount(row.refund_amount) }}</span>
            </template>
            <template #cell-split="{ row }">
              <div class="space-y-0.5 text-left text-xs text-gray-700 dark:text-gray-300">
                <div>{{ t('admin.finance.refundCenter.columns.paid') }}: <span class="font-mono">{{ formatFinanceAmount(row.paid_amount) }}</span></div>
                <div>{{ t('admin.finance.refundCenter.columns.bonus') }}: <span class="font-mono">{{ formatFinanceAmount(row.bonus_amount) }}</span></div>
                <div v-if="row.subscription_days > 0" class="text-gray-500 dark:text-dark-400">
                  {{ t('admin.finance.refundCenter.columns.subscriptionDays', { days: row.subscription_days }) }}
                </div>
              </div>
            </template>
            <template #cell-result="{ row }">
              <div class="space-y-1 text-left">
                <span class="badge" :class="itemStatusClass(row.status)">
                  {{ itemStatusLabel(row.status) }}
                </span>
                <p v-if="row.error_code || row.error_message" class="max-w-64 break-words text-xs text-red-600 dark:text-red-400" :title="row.error_message">
                  {{ itemErrorText(row) }}
                </p>
              </div>
            </template>
            <template #cell-refund_record="{ row }">
              <span class="font-mono text-xs text-gray-600 dark:text-dark-300">
                {{ row.refund_record_id ? `#${row.refund_record_id}` : '-' }}
              </span>
            </template>
          </DataTable>
        </div>

        <div
          v-if="detail.status === 'failed' && hasUnfinishedItems"
          class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-gray-100 bg-gray-50 p-3 dark:border-dark-700 dark:bg-dark-800"
          data-test="refund-batch-retry-section"
        >
          <p class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('admin.finance.refundCenter.batches.detail.retryHint') }}
          </p>
          <button
            type="button"
            class="btn btn-primary"
            :disabled="retrying"
            data-test="refund-batch-retry"
            @click="retryUnfinished"
          >
            {{ retrying ? t('admin.finance.refundCenter.batches.actions.retrying') : t('admin.finance.refundCenter.batches.actions.retry') }}
          </button>
        </div>
        <p v-if="retryError" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300" data-test="refund-batch-retry-error">
          {{ retryError }}
        </p>
      </div>
    </BaseDialog>

    <TotpStepUpDialog :controller="stepUp" />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useAppStore } from '@/stores/app'
import { getRefundBatch, listRefundBatches, retryRefundBatch } from '@/api/admin/finance'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'
import { isStepUpBlocked, isStepUpCancelled, stepUpBlockReason, useStepUp } from '@/composables/useStepUp'
import { PayloadBoundIdempotencyKey } from '../idempotency'
import { formatFinanceAmount } from '../decimal'
import type { Column } from '@/components/common/types'
import type {
  RefundBatch,
  RefundBatchItem,
  RefundBatchStatus,
} from '@/types/finance'

const emit = defineEmits<{
  refresh: []
}>()

const { t } = useI18n()
const appStore = useAppStore()
const stepUp = useStepUp()
const retryKey = new PayloadBoundIdempotencyKey()

const loading = ref(false)
const batches = ref<RefundBatch[]>([])
const pagination = reactive({ page: 1, page_size: 10, total: 0, pages: 1 })
const filters = reactive({ status: '' as RefundBatchStatus | '' })

const detailOpen = ref(false)
const detailId = ref<number | null>(null)
const detail = ref<RefundBatch | null>(null)
const detailLoading = ref(false)
const detailError = ref('')
const retrying = ref(false)
const retryError = ref('')

let loadSequence = 0
let detailSequence = 0
let pollTimer: ReturnType<typeof setInterval> | null = null
let polling = false

const statusOptions = computed(() => [
  { value: '', label: t('admin.finance.refundCenter.filters.allStatuses') },
  { value: 'pending', label: t('admin.finance.refundCenter.batches.status.pending') },
  { value: 'running', label: t('admin.finance.refundCenter.batches.status.running') },
  { value: 'succeeded', label: t('admin.finance.refundCenter.batches.status.succeeded') },
  { value: 'failed', label: t('admin.finance.refundCenter.batches.status.failed') },
])

const itemColumns = computed<Column[]>(() => [
  { key: 'source', label: t('admin.finance.refundCenter.batches.detail.itemColumns.source') },
  { key: 'user', label: t('admin.finance.refundCenter.batches.detail.itemColumns.user') },
  { key: 'amount', label: t('admin.finance.refundCenter.batches.detail.itemColumns.amount') },
  { key: 'split', label: t('admin.finance.refundCenter.columns.split') },
  { key: 'result', label: t('admin.finance.refundCenter.batches.detail.itemColumns.result') },
  { key: 'refund_record', label: t('admin.finance.refundCenter.batches.detail.itemColumns.refundRecord') },
])

const hasUnfinishedItems = computed(() =>
  (detail.value?.items || []).some((item) => item.status !== 'succeeded')
)

function batchActive(batch: RefundBatch | null | undefined): boolean {
  return batch?.status === 'pending' || batch?.status === 'running'
}

function displayDateTime(value: string | null | undefined): string {
  if (!value) return '-'
  return formatDateTime(value) || '-'
}

function batchStatusLabel(status: string): string {
  return t(`admin.finance.refundCenter.batches.status.${status}`)
}

function batchStatusClass(status: string): string {
  if (status === 'succeeded') return 'badge-success'
  if (status === 'failed') return 'badge-danger'
  if (status === 'running') return 'badge-primary'
  return 'badge-warning'
}

function itemStatusLabel(status: string): string {
  return t(`admin.finance.refundCenter.batches.itemStatus.${status}`)
}

function itemStatusClass(status: string): string {
  if (status === 'succeeded') return 'badge-success'
  if (status === 'failed') return 'badge-danger'
  return 'badge-warning'
}

function batchProgress(batch: RefundBatch): number {
  if (batch.total_count <= 0) return 0
  return Math.min(100, Math.round((batch.processed_count / batch.total_count) * 100))
}

function sourceTypeLabel(sourceType: string): string {
  if (sourceType === 'payment_order') return t('admin.finance.refundCenter.filters.paymentOrder')
  if (sourceType === 'manual_credit') return t('admin.finance.refundCenter.filters.manualCredit')
  return sourceType || '-'
}

function itemErrorText(item: RefundBatchItem): string {
  if (item.error_code) {
    const key = `admin.finance.errors.${item.error_code}`
    const translated = t(key)
    if (translated !== key) return translated
  }
  return item.error_message || item.error_code
}

function filterParams(): { status?: RefundBatchStatus } {
  if (!filters.status) return {}
  return { status: filters.status }
}

async function loadBatches(targetPage: number = pagination.page, silent = false) {
  const sequence = ++loadSequence
  if (!silent) loading.value = true
  try {
    const response = await listRefundBatches({
      ...filterParams(),
      page: targetPage,
      page_size: pagination.page_size,
    })
    if (sequence !== loadSequence) return
    batches.value = response.items || []
    pagination.total = Number(response.total || 0)
    pagination.page = Number(response.page || targetPage)
    pagination.pages = Number(response.pages || 1)
    if (Number(response.page_size) > 0) {
      pagination.page_size = Number(response.page_size)
    }
  } catch (error) {
    if (sequence !== loadSequence || silent) return
    appStore.showError(
      extractI18nErrorMessage(error, t, 'admin.finance.errors', t('common.error')),
    )
  } finally {
    if (sequence === loadSequence && !silent) {
      loading.value = false
    }
  }
}

function reloadFromFirstPage() {
  pagination.page = 1
  void loadBatches(1)
}

function handlePageChange(page: number) {
  pagination.page = page
  void loadBatches(page)
}

function handlePageSizeChange(pageSize: number) {
  pagination.page_size = pageSize
  pagination.page = 1
  void loadBatches(1)
}

async function openDetail(batchID: number) {
  detailOpen.value = true
  detailId.value = batchID
  detail.value = null
  detailError.value = ''
  retryError.value = ''
  retryKey.reset()
  await loadDetail(batchID)
}

function closeDetail() {
  if (retrying.value) return
  detailOpen.value = false
  detailId.value = null
  detail.value = null
  detailError.value = ''
  retryError.value = ''
  detailSequence += 1
}

async function loadDetail(batchID: number | null, silent = false) {
  if (!batchID) return
  const sequence = ++detailSequence
  if (!silent) detailLoading.value = true
  try {
    const response = await getRefundBatch(batchID)
    if (sequence !== detailSequence) return
    detail.value = response
    detailError.value = ''
  } catch (error) {
    if (sequence !== detailSequence || silent) return
    detailError.value = extractI18nErrorMessage(error, t, 'admin.finance.errors', t('common.error'))
  } finally {
    if (sequence === detailSequence && !silent) {
      detailLoading.value = false
    }
  }
}

async function retryUnfinished() {
  if (retrying.value || !detail.value) return
  const batchID = detail.value.id
  const idempotencyKey = retryKey.resolve({ batchID })
  retrying.value = true
  retryError.value = ''
  try {
    const result = await stepUp.run(() => retryRefundBatch(batchID, idempotencyKey))
    retryKey.reset()
    appStore.showSuccess(
      result.replayed
        ? t('admin.finance.refundCenter.batches.retryReplayed')
        : t('admin.finance.refundCenter.batches.retrySuccess'),
    )
    retrying.value = false
    closeDetail()
    pagination.page = 1
    await loadBatches(1)
    emit('refresh')
  } catch (error) {
    if (isStepUpCancelled(error)) return
    let message = ''
    if (isStepUpBlocked(error)) {
      message = stepUpBlockReason(error) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN'
        ? t('stepUp.adminApiKeyForbidden')
        : t('stepUp.notEnabled')
    } else {
      const code = extractApiErrorCode(error)
      if (code === 'IDEMPOTENCY_KEY_CONFLICT') {
        retryKey.reset()
      }
      message = extractI18nErrorMessage(error, t, 'admin.finance.errors', t('common.error'))
    }
    retryError.value = message
    appStore.showError(message)
  } finally {
    retrying.value = false
  }
}

async function poll() {
  if (polling) return
  const listActive = batches.value.some((batch) => batchActive(batch))
  const currentDetailActive = detailOpen.value && batchActive(detail.value)
  if (!listActive && !currentDetailActive) return
  polling = true
  try {
    if (listActive) await loadBatches(pagination.page, true)
    if (currentDetailActive && detailId.value) await loadDetail(detailId.value, true)
  } finally {
    polling = false
  }
}

onMounted(() => {
  void loadBatches(1)
  pollTimer = setInterval(() => {
    void poll()
  }, 2500)
})

onBeforeUnmount(() => {
  if (pollTimer) clearInterval(pollTimer)
  pollTimer = null
  loadSequence += 1
  detailSequence += 1
})
</script>
