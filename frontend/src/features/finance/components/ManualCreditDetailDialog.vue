<template>
  <BaseDialog
    :show="show"
    :title="t('admin.finance.detail.title')"
    width="wide"
    @close="handleClose"
  >
    <div v-if="loading" class="flex flex-col items-center justify-center gap-3 py-10" data-test="manual-credit-detail-loading">
      <div class="h-6 w-6 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"></div>
      <span class="text-sm text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.loading') }}</span>
    </div>

    <div v-else-if="errorMessage" class="space-y-4" data-test="manual-credit-detail-error">
      <p class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300">
        {{ errorMessage }}
      </p>
      <div class="flex justify-end">
        <button type="button" class="btn btn-secondary" @click="loadDetail">
          {{ t('admin.finance.detail.retry') }}
        </button>
      </div>
    </div>

    <div v-else-if="detail" class="space-y-5" data-test="manual-credit-detail">
      <div class="flex flex-wrap items-start justify-between gap-3 rounded-lg border border-gray-100 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-800">
        <div>
          <div class="flex items-center gap-2">
            <span class="font-mono text-base font-semibold text-gray-900 dark:text-white">#{{ detail.record.id }}</span>
            <span class="badge" :class="detail.record.status === 'reversed' ? 'badge-gray' : 'badge-success'" data-test="manual-credit-detail-status">
              {{ statusLabel(detail.record.status) }}
            </span>
          </div>
          <p class="mt-1.5 text-sm text-gray-700 dark:text-gray-300">
            <span class="font-mono">#{{ detail.record.user_id }}</span>
            <span class="ml-2">{{ detail.record.user_email || '-' }}</span>
            <span v-if="detail.record.user_username" class="ml-1 text-gray-500 dark:text-dark-400">({{ detail.record.user_username }})</span>
          </p>
        </div>
        <div class="text-right text-xs text-gray-500 dark:text-dark-400">
          <p>{{ t('admin.finance.columns.createdAt') }}</p>
          <p class="mt-1 text-gray-700 dark:text-gray-300">{{ displayDateTime(detail.record.created_at) }}</p>
        </div>
      </div>

      <div class="grid gap-3 sm:grid-cols-3">
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.columns.paidAmount') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white" data-test="manual-credit-detail-paid">{{ formatFinanceAmount(detail.record.paid_amount) }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.columns.bonusAmount') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white" data-test="manual-credit-detail-bonus">{{ formatFinanceAmount(detail.record.bonus_amount) }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.columns.totalAmount') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white" data-test="manual-credit-detail-total">{{ formatFinanceAmount(detail.record.total_amount) }}</p>
        </div>
      </div>

      <div class="grid gap-4 rounded-lg border border-gray-100 bg-white p-4 dark:border-dark-700 dark:bg-dark-900 sm:grid-cols-2">
        <div class="sm:col-span-2">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.reason') }}</p>
          <p class="mt-1 whitespace-pre-wrap break-words text-sm text-gray-900 dark:text-white" data-test="manual-credit-detail-reason">{{ detail.record.reason || '-' }}</p>
        </div>
        <div>
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.operator') }}</p>
          <p class="mt-1 break-words text-sm text-gray-900 dark:text-white">
            <span class="font-mono">#{{ detail.record.operator_id }}</span>
            <span v-if="detail.record.operator_username" class="ml-1">{{ detail.record.operator_username }}</span>
          </p>
        </div>
        <div>
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.idempotencyKey') }}</p>
          <p class="mt-1 break-all font-mono text-sm text-gray-900 dark:text-white" data-test="manual-credit-detail-idempotency">{{ detail.record.idempotency_key || '-' }}</p>
        </div>
        <div>
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.reference') }}</p>
          <p class="mt-1 break-words text-sm text-gray-900 dark:text-white" data-test="manual-credit-detail-reference">{{ detail.record.reference || '-' }}</p>
        </div>
        <div>
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.remark') }}</p>
          <p class="mt-1 whitespace-pre-wrap break-words text-sm text-gray-900 dark:text-white">{{ detail.record.remark || '-' }}</p>
        </div>
      </div>

      <div
        v-if="detail.record.status === 'reversed' || detail.record.reversed_at"
        class="rounded-lg border border-amber-200 bg-amber-50 p-4 dark:border-amber-900/40 dark:bg-amber-900/20"
        data-test="manual-credit-detail-reversal"
      >
        <p class="text-sm font-medium text-amber-800 dark:text-amber-300">{{ t('admin.finance.detail.reversedSection') }}</p>
        <div class="mt-2 grid gap-3 sm:grid-cols-3">
          <div>
            <p class="text-xs text-amber-700/80 dark:text-amber-300/80">{{ t('admin.finance.detail.reversedAt') }}</p>
            <p class="mt-1 text-sm text-amber-900 dark:text-amber-100">{{ displayDateTime(detail.record.reversed_at) }}</p>
          </div>
          <div>
            <p class="text-xs text-amber-700/80 dark:text-amber-300/80">{{ t('admin.finance.detail.reversalOperator') }}</p>
            <p class="mt-1 text-sm text-amber-900 dark:text-amber-100">
              <span class="font-mono">#{{ detail.record.reversal_operator_id ?? '-' }}</span>
              <span v-if="detail.record.reversal_operator_username" class="ml-1">{{ detail.record.reversal_operator_username }}</span>
            </p>
          </div>
          <div class="sm:col-span-3">
            <p class="text-xs text-amber-700/80 dark:text-amber-300/80">{{ t('admin.finance.detail.reversalReason') }}</p>
            <p class="mt-1 whitespace-pre-wrap break-words text-sm text-amber-900 dark:text-amber-100">{{ detail.record.reversal_reason || '-' }}</p>
          </div>
        </div>
      </div>

      <div>
        <h4 class="mb-2 text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.finance.detail.balanceChange') }}</h4>
        <div class="grid gap-3 sm:grid-cols-2">
          <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
            <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.before') }}</p>
            <dl class="mt-2 space-y-1.5 text-sm">
              <div class="flex justify-between gap-3">
                <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.paidBalance') }}</dt>
                <dd class="font-mono text-gray-900 dark:text-white" data-test="manual-credit-before-paid">{{ formatFinanceAmount(detail.before.paid_balance) }}</dd>
              </div>
              <div class="flex justify-between gap-3">
                <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.bonusBalance') }}</dt>
                <dd class="font-mono text-gray-900 dark:text-white" data-test="manual-credit-before-bonus">{{ formatFinanceAmount(detail.before.bonus_balance) }}</dd>
              </div>
              <div class="flex justify-between gap-3 border-t border-gray-100 pt-1.5 dark:border-dark-700">
                <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.totalBalance') }}</dt>
                <dd class="font-mono text-gray-900 dark:text-white">{{ formatFinanceAmount(detail.before.balance) }}</dd>
              </div>
            </dl>
          </div>
          <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
            <p class="text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.after') }}</p>
            <dl class="mt-2 space-y-1.5 text-sm">
              <div class="flex justify-between gap-3">
                <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.paidBalance') }}</dt>
                <dd class="font-mono text-gray-900 dark:text-white" data-test="manual-credit-after-paid">{{ formatFinanceAmount(detail.after.paid_balance) }}</dd>
              </div>
              <div class="flex justify-between gap-3">
                <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.bonusBalance') }}</dt>
                <dd class="font-mono text-gray-900 dark:text-white" data-test="manual-credit-after-bonus">{{ formatFinanceAmount(detail.after.bonus_balance) }}</dd>
              </div>
              <div class="flex justify-between gap-3 border-t border-gray-100 pt-1.5 dark:border-dark-700">
                <dt class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.totalBalance') }}</dt>
                <dd class="font-mono text-gray-900 dark:text-white">{{ formatFinanceAmount(detail.after.balance) }}</dd>
              </div>
            </dl>
          </div>
        </div>
      </div>

      <div>
        <h4 class="mb-2 text-sm font-semibold text-gray-900 dark:text-white">
          {{ t('admin.finance.detail.operations') }}
          <span class="ml-1 text-xs font-normal text-gray-500 dark:text-dark-400">({{ detail.operations.length }})</span>
        </h4>
        <p v-if="detail.operations.length === 0" class="text-sm text-gray-500 dark:text-dark-400">
          {{ t('admin.finance.detail.noOperations') }}
        </p>
        <div v-else class="space-y-2.5" data-test="manual-credit-operations">
          <div
            v-for="operation in detail.operations"
            :key="operation.id"
            class="rounded-lg border border-gray-100 bg-gray-50 p-3 dark:border-dark-700 dark:bg-dark-800"
            :data-test="`manual-credit-operation-${operation.operation_type}`"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <span
                  class="badge"
                  :class="operation.operation_type === 'manual_credit_reversal' ? 'badge-warning' : 'badge-success'"
                >
                  {{ operationTypeLabel(operation.operation_type) }}
                </span>
                <span class="font-mono text-xs text-gray-500 dark:text-dark-400">#{{ operation.id }}</span>
              </div>
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ displayDateTime(operation.created_at) }}</span>
            </div>

            <div class="mt-2.5 grid gap-2 text-xs sm:grid-cols-2">
              <div>
                <span class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.operationDeltas') }}</span>
                <div class="mt-1 flex flex-wrap gap-3 font-mono text-sm">
                  <span class="text-gray-900 dark:text-white">{{ t('admin.finance.detail.paidBalance') }} {{ formatSignedFinanceAmount(operation.paid_delta) }}</span>
                  <span class="text-gray-900 dark:text-white">{{ t('admin.finance.detail.bonusBalance') }} {{ formatSignedFinanceAmount(operation.bonus_delta) }}</span>
                </div>
              </div>
              <div>
                <span class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.operationBalanceBeforeAfter') }}</span>
                <div class="mt-1 space-y-0.5 font-mono text-sm text-gray-900 dark:text-white">
                  <p>{{ t('admin.finance.detail.paidBalance') }}: {{ formatFinanceAmount(operation.paid_before) }} → {{ formatFinanceAmount(operation.paid_after) }}</p>
                  <p>{{ t('admin.finance.detail.bonusBalance') }}: {{ formatFinanceAmount(operation.bonus_before) }} → {{ formatFinanceAmount(operation.bonus_after) }}</p>
                </div>
              </div>
            </div>

            <div class="mt-2.5 grid gap-1.5 text-xs text-gray-600 dark:text-gray-300 sm:grid-cols-2">
              <p>
                <span class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.operator') }}:</span>
                <span class="ml-1 font-mono">#{{ operation.operator_id }}</span>
                <span v-if="operation.operator_username" class="ml-1">{{ operation.operator_username }}</span>
              </p>
              <p>
                <span class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.operationTarget') }}:</span>
                <span class="ml-1 font-mono">#{{ operation.target_user_id }}</span>
              </p>
              <p class="sm:col-span-2">
                <span class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.form.reason') }}:</span>
                <span class="ml-1 whitespace-pre-wrap break-words">{{ operation.reason || '-' }}</span>
              </p>
              <p v-if="operation.reversal_id != null" class="sm:col-span-2" data-test="manual-credit-operation-reversal-id">
                <span class="text-gray-500 dark:text-dark-400">{{ t('admin.finance.detail.associatedReversal') }}:</span>
                <span class="ml-1 font-mono">#{{ operation.reversal_id }}</span>
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" @click="handleClose">
          {{ t('common.close') }}
        </button>
        <button
          v-if="detail && detail.record.status === 'completed'"
          type="button"
          class="btn btn-danger"
          data-test="manual-credit-detail-reverse"
          @click="emit('reverse', detail.record)"
        >
          {{ t('admin.finance.actions.reverse') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { getManualCredit } from '@/api/admin/finance'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'
import { formatFinanceAmount, formatSignedFinanceAmount } from '../decimal'
import type { ManualCredit, ManualCreditDetail, ManualCreditStatus } from '@/types/finance'

const props = withDefaults(defineProps<{
  show: boolean
  creditId: number | null
  reloadToken?: number
}>(), {
  reloadToken: 0,
})

const emit = defineEmits<{
  close: []
  reverse: [record: ManualCredit]
}>()

const { t } = useI18n()

const loading = ref(false)
const detail = ref<ManualCreditDetail | null>(null)
const errorMessage = ref('')
let loadSequence = 0

function statusLabel(status: ManualCreditStatus | string): string {
  return status === 'reversed'
    ? t('admin.finance.status.reversed')
    : t('admin.finance.status.completed')
}

function operationTypeLabel(type: string): string {
  return type === 'manual_credit_reversal'
    ? t('admin.finance.detail.operationTypes.manual_credit_reversal')
    : t('admin.finance.detail.operationTypes.manual_credit')
}

function displayDateTime(value: string | null | undefined): string {
  if (!value) return '-'
  return formatDateTime(value) || '-'
}

async function loadDetail() {
  if (!props.creditId) return
  const sequence = ++loadSequence
  loading.value = true
  errorMessage.value = ''
  try {
    const response = await getManualCredit(props.creditId)
    if (sequence !== loadSequence) return
    detail.value = response
  } catch (error) {
    if (sequence !== loadSequence) return
    detail.value = null
    errorMessage.value = extractI18nErrorMessage(error, t, 'admin.finance.errors', t('common.error'))
  } finally {
    if (sequence === loadSequence) {
      loading.value = false
    }
  }
}

function handleClose() {
  emit('close')
}

watch(
  () => [props.show, props.creditId, props.reloadToken] as const,
  ([visible]) => {
    if (visible && props.creditId) {
      void loadDetail()
      return
    }
    if (!visible) {
      loadSequence += 1
      loading.value = false
      detail.value = null
      errorMessage.value = ''
    }
  },
  { immediate: true },
)
</script>
