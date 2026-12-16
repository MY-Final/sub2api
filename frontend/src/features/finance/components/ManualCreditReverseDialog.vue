<template>
  <BaseDialog
    :show="show"
    :title="step === 1 ? t('admin.finance.reverse.title') : t('admin.finance.reverse.confirmTitle')"
    width="normal"
    @close="handleClose"
  >
    <div v-if="step === 1" class="space-y-4" data-test="manual-credit-reverse-form">
      <div v-if="record" class="rounded-lg border border-gray-100 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-800">
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-2">
            <span class="font-mono text-sm font-semibold text-gray-900 dark:text-white">#{{ record.id }}</span>
            <span class="badge badge-success">{{ statusLabel(record.status) }}</span>
          </div>
          <span class="text-xs text-gray-500 dark:text-dark-400">{{ displayDateTime(record.created_at) }}</span>
        </div>
        <p class="mt-1.5 text-sm text-gray-700 dark:text-gray-300">
          <span class="font-mono">#{{ record.user_id }}</span>
          <span class="ml-2">{{ record.user_email || '-' }}</span>
          <span v-if="record.user_username" class="ml-1 text-gray-500 dark:text-dark-400">({{ record.user_username }})</span>
        </p>
        <div class="mt-3 grid grid-cols-3 gap-2 text-sm">
          <div>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.columns.paidAmount') }}</p>
            <p class="mt-0.5 font-mono font-medium text-gray-900 dark:text-white">{{ formatFinanceAmount(record.paid_amount) }}</p>
          </div>
          <div>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.columns.bonusAmount') }}</p>
            <p class="mt-0.5 font-mono font-medium text-gray-900 dark:text-white">{{ formatFinanceAmount(record.bonus_amount) }}</p>
          </div>
          <div>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.columns.totalAmount') }}</p>
            <p class="mt-0.5 font-mono font-medium text-gray-900 dark:text-white">{{ formatFinanceAmount(record.total_amount) }}</p>
          </div>
        </div>
      </div>

      <p class="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800 dark:border-amber-900/40 dark:bg-amber-900/20 dark:text-amber-300">
        {{ t('admin.finance.reverse.description') }}
      </p>

      <div>
        <label class="input-label" for="manual-credit-reverse-reason">
          {{ t('admin.finance.reverse.reason') }}
          <span class="text-red-500">*</span>
        </label>
        <textarea
          id="manual-credit-reverse-reason"
          v-model="reason"
          rows="3"
          class="input w-full"
          :disabled="submitting"
          :placeholder="t('admin.finance.reverse.reasonPlaceholder')"
          data-test="manual-credit-reverse-reason"
        ></textarea>
        <p v-if="visibleReasonError" class="input-error-text" data-test="manual-credit-reverse-reason-error">
          {{ visibleReasonError }}
        </p>
        <p v-else class="input-hint">{{ reasonLength }}/500</p>
      </div>

      <p v-if="submitError" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300" data-test="manual-credit-reverse-error">
        {{ submitError }}
      </p>
    </div>

    <div v-else class="space-y-4" data-test="manual-credit-reverse-confirm">
      <div v-if="record" class="rounded-lg border border-gray-100 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-800">
        <div class="flex items-center gap-2">
          <span class="font-mono text-sm font-semibold text-gray-900 dark:text-white">#{{ record.id }}</span>
          <span class="ml-1 truncate text-sm text-gray-700 dark:text-gray-300">{{ record.user_email || `#${record.user_id}` }}</span>
        </div>
        <div class="mt-3 grid gap-3 sm:grid-cols-2">
          <div class="rounded-lg border border-red-100 bg-white p-3 dark:border-red-900/30 dark:bg-dark-900">
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.reverse.deductPaid') }}</p>
            <p class="mt-1 font-mono text-base font-semibold text-red-600 dark:text-red-400" data-test="manual-credit-reverse-deduct-paid">
              {{ formatNegatedFinanceAmount(record.paid_amount) }}
            </p>
          </div>
          <div class="rounded-lg border border-red-100 bg-white p-3 dark:border-red-900/30 dark:bg-dark-900">
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.reverse.deductBonus') }}</p>
            <p class="mt-1 font-mono text-base font-semibold text-red-600 dark:text-red-400" data-test="manual-credit-reverse-deduct-bonus">
              {{ formatNegatedFinanceAmount(record.bonus_amount) }}
            </p>
          </div>
        </div>
      </div>

      <div class="rounded-lg border border-gray-100 bg-white p-4 text-sm dark:border-dark-700 dark:bg-dark-900">
        <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.reverse.reason') }}</p>
        <p class="mt-1 whitespace-pre-wrap break-words text-gray-900 dark:text-white" data-test="manual-credit-reverse-confirm-reason">{{ reason.trim() }}</p>
      </div>

      <p class="rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800 dark:border-amber-900/40 dark:bg-amber-900/20 dark:text-amber-300">
        {{ t('admin.finance.reverse.description') }}
      </p>

      <p v-if="submitError" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300" data-test="manual-credit-reverse-error">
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
          class="btn btn-danger"
          :disabled="submitting"
          data-test="manual-credit-reverse-next"
          @click="goNext"
        >
          {{ t('admin.finance.reverse.next') }}
        </button>
        <template v-else>
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="submitting"
            data-test="manual-credit-reverse-back"
            @click="goBack"
          >
            {{ t('admin.finance.reverse.back') }}
          </button>
          <button
            type="button"
            class="btn btn-danger"
            :disabled="submitting"
            data-test="manual-credit-reverse-submit"
            @click="submit"
          >
            {{ submitting ? t('admin.finance.reverse.submitting') : t('admin.finance.reverse.submit') }}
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
import { reverseManualCredit } from '@/api/admin/finance'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'
import { isStepUpBlocked, isStepUpCancelled, stepUpBlockReason, useStepUp } from '@/composables/useStepUp'
import { PayloadBoundIdempotencyKey } from '../idempotency'
import { formatFinanceAmount, formatNegatedFinanceAmount } from '../decimal'
import type {
  FinanceMutationResult,
  ManualCredit,
  ManualCreditDetail,
  ReverseManualCreditRequest,
} from '@/types/finance'

const props = defineProps<{
  show: boolean
  record: ManualCredit | null
}>()

const emit = defineEmits<{
  close: []
  success: [result: FinanceMutationResult<ManualCreditDetail>]
  refresh: []
}>()

const { t } = useI18n()
const appStore = useAppStore()
const stepUp = useStepUp()
const pendingKey = new PayloadBoundIdempotencyKey()

const step = ref<1 | 2>(1)
const reason = ref('')
const showErrors = ref(false)
const submitting = ref(false)
const submitError = ref('')

const reasonLength = computed(() => Array.from(reason.value.trim()).length)
const reasonError = computed(() => {
  if (reasonLength.value === 0) return t('admin.finance.reverse.reasonRequired')
  if (reasonLength.value > 500) return t('admin.finance.reverse.reasonTooLong')
  return ''
})
const visibleReasonError = computed(() => {
  if (!reasonError.value) return ''
  if (!showErrors.value && reason.value === '') return ''
  return reasonError.value
})

function statusLabel(status: string): string {
  return status === 'reversed'
    ? t('admin.finance.status.reversed')
    : t('admin.finance.status.completed')
}

function displayDateTime(value: string | null | undefined): string {
  if (!value) return '-'
  return formatDateTime(value) || '-'
}

function resetForm() {
  step.value = 1
  reason.value = ''
  showErrors.value = false
  submitError.value = ''
  pendingKey.reset()
}

function goNext() {
  if (submitting.value) return
  showErrors.value = true
  if (reasonError.value) return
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
  if (submitting.value || !props.record) return
  showErrors.value = true
  if (reasonError.value) {
    step.value = 1
    return
  }

  const recordId = props.record.id
  const payload: ReverseManualCreditRequest = { reason: reason.value.trim() }
  const idempotencyKey = pendingKey.resolve({ recordId, reason: payload.reason })
  submitting.value = true
  submitError.value = ''
  try {
    const result = await stepUp.run(() => reverseManualCredit(recordId, payload, idempotencyKey))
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
      if (code === 'MANUAL_CREDIT_ALREADY_REVERSED' || code === 'INSUFFICIENT_BALANCE_FOR_REVERSAL') {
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
)
</script>
