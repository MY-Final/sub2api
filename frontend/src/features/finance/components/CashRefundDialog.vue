<template>
  <BaseDialog
    :show="show"
    :title="step === 1 ? t('admin.finance.refundCenter.cashDialog.title') : t('admin.finance.refundCenter.cashDialog.confirmTitle')"
    width="wide"
    @close="handleClose"
  >
    <div v-if="loadingDetail" class="space-y-3" data-test="cash-refund-loading">
      <div class="h-16 animate-pulse rounded-lg bg-gray-100 dark:bg-dark-800"></div>
      <div class="h-24 animate-pulse rounded-lg bg-gray-100 dark:bg-dark-800"></div>
    </div>

    <div
      v-else-if="loadError"
      class="space-y-3 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300"
      data-test="cash-refund-load-error"
    >
      <p>{{ loadError }}</p>
      <button type="button" class="btn btn-secondary" @click="loadDetail">
        {{ t('common.retry') }}
      </button>
    </div>

    <div v-else-if="detail" class="space-y-4">
      <div class="rounded-lg border border-gray-100 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-800">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <span class="badge" :class="detail.source_type === 'manual_credit' ? 'badge-primary' : 'badge-gray'">
              {{ sourceTypeLabel(detail.source_type) }}
            </span>
            <span class="font-mono text-sm font-semibold text-gray-900 dark:text-white">#{{ detail.source_id }}</span>
            <span v-if="detail.reference" class="font-mono text-xs text-gray-500 dark:text-dark-400" data-test="cash-refund-reference">
              {{ detail.reference }}
            </span>
          </div>
          <span class="text-xs text-gray-500 dark:text-dark-400">{{ displayDateTime(detail.created_at) }}</span>
        </div>
        <p class="mt-1.5 text-sm text-gray-700 dark:text-gray-300">
          <span class="font-mono">#{{ detail.user_id }}</span>
          <span class="ml-2">{{ detail.user_email || '-' }}</span>
          <span v-if="detail.user_username" class="ml-1 text-gray-500 dark:text-dark-400">({{ detail.user_username }})</span>
        </p>
        <p v-if="detail.description" class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ detail.description }}</p>
      </div>

      <p
        v-if="!detail.cash_eligible"
        class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300"
        data-test="cash-refund-blocked"
      >
        {{ t('admin.finance.refundCenter.cashDialog.blocked', { reason: blockedReason(detail.cash_blocked_reason) }) }}
      </p>

      <div class="grid gap-3 sm:grid-cols-3" data-test="cash-refund-balance">
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.cashDialog.currentBalance') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white">
            {{ formatFinanceAmount(detail.current_balance) }}
          </p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.cashDialog.currentPaid') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white">
            {{ formatFinanceAmount(detail.current_paid_balance) }}
          </p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.cashDialog.currentBonus') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white">
            {{ formatFinanceAmount(detail.current_bonus_balance) }}
          </p>
        </div>
      </div>

      <div class="rounded-lg border border-gray-100 bg-white p-4 dark:border-dark-700 dark:bg-dark-900">
        <dl class="grid gap-3 text-sm sm:grid-cols-2">
          <div>
            <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.cashDialog.refundAmount') }}</dt>
            <dd class="mt-1 font-mono font-semibold text-gray-900 dark:text-white" data-test="cash-refund-amount">
              {{ formatFinanceAmount(detail.amount) }}
            </dd>
          </div>
          <div v-if="isSubscription">
            <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.cashDialog.subscriptionDeduction') }}</dt>
            <dd class="mt-1 font-mono font-semibold text-red-600 dark:text-red-400" data-test="cash-refund-subscription-days">
              −{{ t('admin.finance.refundCenter.cashDialog.subscriptionDays', { days: subscriptionDays }) }}
            </dd>
          </div>
          <template v-else>
            <div>
              <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.cashDialog.paidDeduction') }}</dt>
              <dd class="mt-1 font-mono font-semibold text-red-600 dark:text-red-400" data-test="cash-refund-paid-deduction">
                −{{ formatFinanceAmount(paidDeduction) }}
              </dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.cashDialog.bonusDeduction') }}</dt>
              <dd class="mt-1 font-mono font-semibold text-red-600 dark:text-red-400" data-test="cash-refund-bonus-deduction">
                −{{ formatFinanceAmount(bonusDeduction) }}
              </dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.cashDialog.afterBalance') }}</dt>
              <dd
                class="mt-1 font-mono font-semibold"
                :class="insufficientBalance ? 'text-red-600 dark:text-red-400' : 'text-gray-900 dark:text-white'"
                data-test="cash-refund-after-balance"
              >
                {{ afterBalanceText }}
              </dd>
            </div>
          </template>
        </dl>
      </div>

      <p
        v-if="insufficientBalance"
        class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300"
        data-test="cash-refund-insufficient"
      >
        {{ t('admin.finance.refundCenter.cashDialog.insufficientBalance') }}
      </p>
      <p
        v-if="subscriptionUnavailable"
        class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300"
        data-test="cash-refund-subscription-unavailable"
      >
        {{ t('admin.finance.refundCenter.cashDialog.subscriptionUnavailable') }}
      </p>

      <template v-if="step === 1">
        <div>
          <label class="input-label" for="cash-refund-reason">
            {{ t('admin.finance.refundCenter.cashDialog.reason') }}
            <span class="text-red-500">*</span>
          </label>
          <textarea
            id="cash-refund-reason"
            v-model="reason"
            rows="3"
            class="input w-full"
            :disabled="submitting"
            :placeholder="t('admin.finance.refundCenter.cashDialog.reasonPlaceholder')"
            data-test="cash-refund-reason"
          ></textarea>
          <p v-if="visibleReasonError" class="input-error-text" data-test="cash-refund-reason-error">
            {{ visibleReasonError }}
          </p>
          <p v-else class="input-hint">{{ reasonLength }}/500</p>
        </div>

        <div>
          <label class="flex items-start gap-2 text-sm text-gray-700 dark:text-gray-300">
            <input
              v-model="externalConfirmed"
              type="checkbox"
              class="mt-0.5 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600 dark:bg-dark-800"
              :disabled="submitting"
              data-test="cash-refund-external-confirm"
            />
            <span>{{ t('admin.finance.refundCenter.cashDialog.externalConfirm') }}</span>
          </label>
          <p v-if="showErrors && !externalConfirmed" class="input-error-text" data-test="cash-refund-external-error">
            {{ t('admin.finance.refundCenter.cashDialog.externalConfirmRequired') }}
          </p>
        </div>
      </template>

      <template v-else>
        <div class="rounded-lg border border-gray-100 bg-white p-4 text-sm dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.cashDialog.reason') }}</p>
          <p class="mt-1 whitespace-pre-wrap break-words text-gray-900 dark:text-white" data-test="cash-refund-confirm-reason">
            {{ reason.trim() }}
          </p>
        </div>
        <p class="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800 dark:border-amber-900/40 dark:bg-amber-900/20 dark:text-amber-300">
          {{ t('admin.finance.refundCenter.cashDialog.description') }}
        </p>
      </template>

      <p
        v-if="submitError"
        class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300"
        data-test="cash-refund-error"
      >
        {{ submitError }}
      </p>
    </div>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" :disabled="submitting" @click="handleClose">
          {{ t('common.cancel') }}
        </button>
        <button
          v-if="step === 1"
          type="button"
          class="btn btn-primary"
          :disabled="submitting || loadingDetail || !canProceed"
          data-test="cash-refund-next"
          @click="goNext"
        >
          {{ t('admin.finance.refundCenter.cashDialog.next') }}
        </button>
        <template v-else>
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="submitting"
            data-test="cash-refund-back"
            @click="goBack"
          >
            {{ t('admin.finance.refundCenter.cashDialog.back') }}
          </button>
          <button
            type="button"
            class="btn btn-danger"
            :disabled="submitting || !canProceed"
            data-test="cash-refund-submit"
            @click="submit"
          >
            {{ submitting ? t('admin.finance.refundCenter.cashDialog.submitting') : t('admin.finance.refundCenter.cashDialog.submit') }}
          </button>
        </template>
      </div>
    </template>
  </BaseDialog>

  <TotpStepUpDialog :controller="stepUp" />
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { useAppStore } from '@/stores/app'
import {
  cashRefundManualCredit,
  cashRefundPaymentOrder,
  getRefundSource,
} from '@/api/admin/finance'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'
import { isStepUpBlocked, isStepUpCancelled, stepUpBlockReason, useStepUp } from '@/composables/useStepUp'
import { PayloadBoundIdempotencyKey } from '../idempotency'
import {
  formatFinanceAmount,
  formatScaledFinanceAmount,
  parseSignedFinanceAmount,
} from '../decimal'
import type {
  CashRefundRequest,
  FinanceMutationResult,
  RefundQueueItem,
  RefundRecord,
  RefundSourceDetail,
} from '@/types/finance'

const props = defineProps<{
  show: boolean
  source: RefundQueueItem | null
}>()

const emit = defineEmits<{
  close: []
  success: [result: FinanceMutationResult<RefundRecord>]
  refresh: []
}>()

const { t } = useI18n()
const appStore = useAppStore()
const stepUp = useStepUp()
const pendingKey = new PayloadBoundIdempotencyKey()

const step = ref<1 | 2>(1)
const detail = ref<RefundSourceDetail | null>(null)
const loadingDetail = ref(false)
const loadError = ref('')
const reason = ref('')
const externalConfirmed = ref(false)
const showErrors = ref(false)
const submitting = ref(false)
const submitError = ref('')
let loadSequence = 0

const isSubscription = computed(() =>
  detail.value?.source_type === 'payment_order' && detail.value.source_kind === 'subscription'
)
const refundAmount = computed(() => detail.value?.amount || '0')
const paidDeduction = computed(() => isSubscription.value ? '0' : (detail.value?.paid_amount || '0'))
const bonusDeduction = computed(() => isSubscription.value ? '0' : (detail.value?.bonus_amount || '0'))
const subscriptionDays = computed(() => isSubscription.value ? Number(detail.value?.subscription_days || 0) : 0)

function toScaled(raw: string | null | undefined): bigint {
  return parseSignedFinanceAmount(raw || '0') ?? 0n
}

const afterBalanceScaled = computed(() =>
  toScaled(detail.value?.current_balance) - toScaled(refundAmount.value)
)
const afterPaidScaled = computed(() =>
  toScaled(detail.value?.current_paid_balance) - toScaled(paidDeduction.value)
)
const afterBonusScaled = computed(() =>
  toScaled(detail.value?.current_bonus_balance) - toScaled(bonusDeduction.value)
)
const insufficientBalance = computed(() => {
  if (!detail.value || isSubscription.value) return false
  return afterBalanceScaled.value < 0n || afterPaidScaled.value < 0n || afterBonusScaled.value < 0n
})
const subscriptionUnavailable = computed(() => {
  if (!detail.value || !isSubscription.value) return false
  return subscriptionDays.value <= 0 || !detail.value.cash_eligible
})
const afterBalanceText = computed(() =>
  formatScaledFinanceAmount(afterBalanceScaled.value, 2)
)

const reasonLength = computed(() => Array.from(reason.value.trim()).length)
const reasonError = computed(() => {
  if (reasonLength.value === 0) return t('admin.finance.refundCenter.cashDialog.reasonRequired')
  if (reasonLength.value > 500) return t('admin.finance.refundCenter.cashDialog.reasonTooLong')
  return ''
})
const visibleReasonError = computed(() => {
  if (!reasonError.value) return ''
  if (!showErrors.value && reason.value === '') return ''
  return reasonError.value
})

const canProceed = computed(() =>
  Boolean(detail.value)
  && detail.value!.cash_eligible
  && !insufficientBalance.value
  && !subscriptionUnavailable.value
  && !reasonError.value
  && externalConfirmed.value
  && !loadingDetail.value
  && !loadError.value
)

function sourceTypeLabel(sourceType: string): string {
  if (sourceType === 'payment_order') return t('admin.finance.refundCenter.filters.paymentOrder')
  if (sourceType === 'manual_credit') return t('admin.finance.refundCenter.filters.manualCredit')
  return sourceType || '-'
}

function blockedReason(value: string): string {
  if (!value) return '-'
  const key = `admin.finance.refundCenter.blockedReasons.${value}`
  const translated = t(key)
  return translated === key ? value : translated
}

function displayDateTime(value: string | null | undefined): string {
  if (!value) return '-'
  return formatDateTime(value) || '-'
}

function resetForm() {
  step.value = 1
  detail.value = null
  loadError.value = ''
  reason.value = ''
  externalConfirmed.value = false
  showErrors.value = false
  submitError.value = ''
  pendingKey.reset()
}

async function loadDetail() {
  if (!props.source) return
  const sequence = ++loadSequence
  loadingDetail.value = true
  loadError.value = ''
  try {
    const response = await getRefundSource(props.source.source_type, props.source.source_id)
    if (sequence !== loadSequence) return
    detail.value = response
  } catch (error) {
    if (sequence !== loadSequence) return
    loadError.value = extractI18nErrorMessage(error, t, 'admin.finance.errors', t('common.error'))
  } finally {
    if (sequence === loadSequence) loadingDetail.value = false
  }
}

function goNext() {
  if (submitting.value) return
  showErrors.value = true
  if (!canProceed.value) return
  submitError.value = ''
  step.value = 2
}

function goBack() {
  if (submitting.value) return
  submitError.value = ''
  step.value = 1
}

function handleClose() {
  if (submitting.value) return
  emit('close')
}

async function submit() {
  if (submitting.value || !detail.value || !canProceed.value) return
  showErrors.value = true
  const source = detail.value
  const payload: CashRefundRequest = {
    reason: reason.value.trim(),
    external_refund_completed: externalConfirmed.value,
  }
  const idempotencyKey = pendingKey.resolve({
    sourceType: source.source_type,
    sourceId: source.source_id,
    reason: payload.reason,
    externalRefundCompleted: payload.external_refund_completed,
  })
  submitting.value = true
  submitError.value = ''
  try {
    const result = await stepUp.run(() =>
      source.source_type === 'payment_order'
        ? cashRefundPaymentOrder(source.source_id, payload, idempotencyKey)
        : cashRefundManualCredit(source.source_id, payload, idempotencyKey)
    )
    pendingKey.reset()
    emit('success', result)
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
        pendingKey.reset()
      }
      if ([
        'REFUND_ALREADY_COMPLETED',
        'REFUND_IN_PROGRESS',
        'REFUND_SOURCE_STATUS_INVALID',
        'REFUND_INSUFFICIENT_BALANCE',
        'REFUND_SUBSCRIPTION_UNAVAILABLE',
      ].includes(code ?? '')) {
        emit('refresh')
      }
      message = extractI18nErrorMessage(error, t, 'admin.finance.errors', t('common.error'))
    }
    submitError.value = message
    appStore.showError(message)
  } finally {
    submitting.value = false
  }
}

watch(
  () => [props.show, props.source?.source_type, props.source?.source_id] as const,
  ([visible]) => {
    loadSequence += 1
    if (visible && props.source) {
      resetForm()
      void loadDetail()
    } else {
      loadingDetail.value = false
    }
  },
  { immediate: true },
)
</script>
