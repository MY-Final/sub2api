<template>
  <BaseDialog
    :show="show"
    :title="step === 1 ? t('admin.finance.refundCenter.batchDialog.title') : t('admin.finance.refundCenter.batchDialog.confirmTitle')"
    width="wide"
    @close="handleClose"
  >
    <div class="space-y-4">
      <p class="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800 dark:border-amber-900/40 dark:bg-amber-900/20 dark:text-amber-300">
        {{ t('admin.finance.refundCenter.batchDialog.description') }}
      </p>

      <div class="grid grid-cols-2 gap-3 sm:grid-cols-4" data-test="batch-create-summary">
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.batchDialog.count') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white" data-test="batch-create-count">{{ items.length }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.batchDialog.totalAmount') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white" data-test="batch-create-total">{{ formattedTotal }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.batchDialog.paidAmount') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-red-600 dark:text-red-400" data-test="batch-create-paid">−{{ formattedPaid }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.batchDialog.bonusAmount') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-red-600 dark:text-red-400" data-test="batch-create-bonus">−{{ formattedBonus }}</p>
        </div>
      </div>

      <p v-if="totalSubscriptionDays > 0" class="text-sm text-gray-600 dark:text-dark-300" data-test="batch-create-subscription-days">
        {{ t('admin.finance.refundCenter.batchDialog.subscriptionDays') }}:
        <span class="font-mono">{{ t('admin.finance.refundCenter.cashDialog.subscriptionDays', { days: totalSubscriptionDays }) }}</span>
      </p>

      <template v-if="step === 1">
        <div>
          <label class="input-label" for="refund-batch-reason">
            {{ t('admin.finance.refundCenter.batchDialog.reason') }}
            <span class="text-red-500">*</span>
          </label>
          <textarea
            id="refund-batch-reason"
            v-model="reason"
            rows="3"
            class="input w-full"
            :disabled="submitting"
            :placeholder="t('admin.finance.refundCenter.batchDialog.reasonPlaceholder')"
            data-test="refund-batch-reason"
          ></textarea>
          <p v-if="visibleReasonError" class="input-error-text" data-test="refund-batch-reason-error">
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
              data-test="refund-batch-external-confirm"
            />
            <span>{{ t('admin.finance.refundCenter.batchDialog.externalConfirm') }}</span>
          </label>
          <p v-if="showErrors && !externalConfirmed" class="input-error-text" data-test="refund-batch-external-error">
            {{ t('admin.finance.refundCenter.batchDialog.externalConfirmRequired') }}
          </p>
        </div>
      </template>

      <template v-else>
        <div class="rounded-lg border border-gray-100 bg-white p-4 text-sm dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.refundCenter.batchDialog.reason') }}</p>
          <p class="mt-1 whitespace-pre-wrap break-words text-gray-900 dark:text-white" data-test="refund-batch-confirm-reason">
            {{ reason.trim() }}
          </p>
        </div>
        <p class="text-sm text-gray-600 dark:text-dark-300">
          {{ t('admin.finance.refundCenter.selection.selectedCount', { count: items.length }) }}
        </p>
      </template>

      <p
        v-if="submitError"
        class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300"
        data-test="refund-batch-error"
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
          :disabled="submitting || !canProceed"
          data-test="refund-batch-next"
          @click="goNext"
        >
          {{ t('admin.finance.refundCenter.batchDialog.next') }}
        </button>
        <template v-else>
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="submitting"
            data-test="refund-batch-back"
            @click="goBack"
          >
            {{ t('admin.finance.refundCenter.batchDialog.back') }}
          </button>
          <button
            type="button"
            class="btn btn-primary"
            :disabled="submitting || !canProceed"
            data-test="refund-batch-submit"
            @click="submit"
          >
            {{ submitting ? t('admin.finance.refundCenter.batchDialog.submitting') : t('admin.finance.refundCenter.batchDialog.submit') }}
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
import { createRefundBatch } from '@/api/admin/finance'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import { isStepUpBlocked, isStepUpCancelled, stepUpBlockReason, useStepUp } from '@/composables/useStepUp'
import { PayloadBoundIdempotencyKey } from '../idempotency'
import {
  formatScaledFinanceAmount,
  parseSignedFinanceAmount,
} from '../decimal'
import type {
  CreateRefundBatchRequest,
  FinanceMutationResult,
  RefundBatch,
  RefundQueueItem,
} from '@/types/finance'

const props = defineProps<{
  show: boolean
  items: RefundQueueItem[]
}>()

const emit = defineEmits<{
  close: []
  success: [result: FinanceMutationResult<RefundBatch>]
  refresh: []
}>()

const { t } = useI18n()
const appStore = useAppStore()
const stepUp = useStepUp()
const pendingKey = new PayloadBoundIdempotencyKey()

const step = ref<1 | 2>(1)
const reason = ref('')
const externalConfirmed = ref(false)
const showErrors = ref(false)
const submitting = ref(false)
const submitError = ref('')

function toScaled(raw: string | null | undefined): bigint {
  return parseSignedFinanceAmount(raw || '0') ?? 0n
}

const totalScaled = computed(() => props.items.reduce((sum, item) => sum + toScaled(item.amount), 0n))
const paidScaled = computed(() => props.items.reduce((sum, item) => sum + toScaled(item.paid_amount), 0n))
const bonusScaled = computed(() => props.items.reduce((sum, item) => sum + toScaled(item.bonus_amount), 0n))
const totalSubscriptionDays = computed(() =>
  props.items.reduce((sum, item) => {
    if (item.source_type === 'payment_order' && item.source_kind === 'subscription') {
      return sum + Number(item.subscription_days || 0)
    }
    return sum
  }, 0)
)
const formattedTotal = computed(() => formatScaledFinanceAmount(totalScaled.value, 2))
const formattedPaid = computed(() => formatScaledFinanceAmount(paidScaled.value, 2))
const formattedBonus = computed(() => formatScaledFinanceAmount(bonusScaled.value, 2))

const reasonLength = computed(() => Array.from(reason.value.trim()).length)
const reasonError = computed(() => {
  if (reasonLength.value === 0) return t('admin.finance.refundCenter.batchDialog.reasonRequired')
  if (reasonLength.value > 500) return t('admin.finance.refundCenter.batchDialog.reasonTooLong')
  return ''
})
const visibleReasonError = computed(() => {
  if (!reasonError.value) return ''
  if (!showErrors.value && reason.value === '') return ''
  return reasonError.value
})
const canProceed = computed(() =>
  props.items.length > 0
  && props.items.length <= 200
  && !reasonError.value
  && externalConfirmed.value
)

function resetForm() {
  step.value = 1
  reason.value = ''
  externalConfirmed.value = false
  showErrors.value = false
  submitError.value = ''
  pendingKey.reset()
}

function handleClose() {
  if (submitting.value) return
  emit('close')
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

async function submit() {
  if (submitting.value || !canProceed.value) return
  showErrors.value = true
  const payload: CreateRefundBatchRequest = {
    reason: reason.value.trim(),
    external_refund_completed: true,
    items: props.items.map((item) => ({
      source_type: item.source_type,
      source_id: item.source_id,
    })),
  }
  const idempotencyKey = pendingKey.resolve(payload)
  submitting.value = true
  submitError.value = ''
  try {
    const result = await stepUp.run(() => createRefundBatch(payload, idempotencyKey))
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
      if (code === 'IDEMPOTENCY_KEY_CONFLICT' || code === 'REFUND_BATCH_PAYLOAD_CONFLICT') {
        pendingKey.reset()
      }
      if (code === 'REFUND_SOURCE_NOT_FOUND' || code === 'REFUND_SOURCE_TYPE_INVALID' || code === 'REFUND_SOURCE_ID_INVALID') {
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
  () => props.show,
  (visible) => {
    if (visible) resetForm()
  },
  { immediate: true },
)
</script>
