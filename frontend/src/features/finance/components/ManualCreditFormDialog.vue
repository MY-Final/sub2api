<template>
  <BaseDialog
    :show="show"
    :title="step === 1 ? t('admin.finance.form.title') : t('admin.finance.form.confirmTitle')"
    width="normal"
    @close="handleClose"
  >
    <form v-if="step === 1" class="space-y-4" data-test="manual-credit-form" @submit.prevent="goNext">
      <div>
        <label class="input-label">{{ t('admin.finance.form.user') }}</label>
        <FinanceUserPicker
          :model-value="selectedUser"
          :disabled="submitting"
          @update:model-value="selectedUser = $event"
        />
        <p
          v-if="showErrors && !selectedUser"
          class="input-error-text"
          data-test="manual-credit-user-error"
        >
          {{ t('admin.finance.form.selectUserRequired') }}
        </p>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="input-label" for="manual-credit-paid">
            {{ t('admin.finance.form.paidAmount') }}
          </label>
          <input
            id="manual-credit-paid"
            v-model="paidAmount"
            type="text"
            inputmode="decimal"
            autocomplete="off"
            class="input"
            :disabled="submitting"
            :placeholder="t('admin.finance.form.amountPlaceholder')"
            data-test="manual-credit-paid"
          />
          <p v-if="paidError" class="input-error-text" data-test="manual-credit-paid-error">
            {{ paidError }}
          </p>
        </div>
        <div>
          <label class="input-label" for="manual-credit-bonus">
            {{ t('admin.finance.form.bonusAmount') }}
          </label>
          <input
            id="manual-credit-bonus"
            v-model="bonusAmount"
            type="text"
            inputmode="decimal"
            autocomplete="off"
            class="input"
            :disabled="submitting"
            :placeholder="t('admin.finance.form.amountPlaceholder')"
            data-test="manual-credit-bonus"
          />
          <p v-if="bonusError" class="input-error-text" data-test="manual-credit-bonus-error">
            {{ bonusError }}
          </p>
        </div>
      </div>

      <p v-if="visibleAmountsError" class="input-error-text" data-test="manual-credit-amount-error">
        {{ visibleAmountsError }}
      </p>
      <p v-else class="input-hint">{{ t('admin.finance.form.amountHint') }}</p>

      <div>
        <label class="input-label" for="manual-credit-reason">
          {{ t('admin.finance.form.reason') }}
          <span class="text-red-500">*</span>
        </label>
        <textarea
          id="manual-credit-reason"
          v-model="reason"
          rows="3"
          class="input w-full"
          :disabled="submitting"
          :placeholder="t('admin.finance.form.reasonPlaceholder')"
          data-test="manual-credit-reason"
        ></textarea>
        <p v-if="visibleReasonError" class="input-error-text" data-test="manual-credit-reason-error">
          {{ visibleReasonError }}
        </p>
        <p v-else class="input-hint">{{ reasonLength }}/500</p>
      </div>

      <div>
        <label class="input-label" for="manual-credit-reference">
          {{ t('admin.finance.form.reference') }}
        </label>
        <input
          id="manual-credit-reference"
          v-model="reference"
          type="text"
          autocomplete="off"
          class="input"
          :disabled="submitting"
          :placeholder="t('admin.finance.form.referencePlaceholder')"
          data-test="manual-credit-reference"
        />
        <p v-if="referenceError" class="input-error-text" data-test="manual-credit-reference-error">
          {{ referenceError }}
        </p>
      </div>

      <div>
        <label class="input-label" for="manual-credit-remark">
          {{ t('admin.finance.form.remark') }}
        </label>
        <textarea
          id="manual-credit-remark"
          v-model="remark"
          rows="2"
          class="input w-full"
          :disabled="submitting"
          :placeholder="t('admin.finance.form.remarkPlaceholder')"
          data-test="manual-credit-remark"
        ></textarea>
        <p v-if="remarkError" class="input-error-text" data-test="manual-credit-remark-error">
          {{ remarkError }}
        </p>
      </div>

      <p v-if="submitError" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300" data-test="manual-credit-error">
        {{ submitError }}
      </p>
    </form>

    <div v-else class="space-y-4" data-test="manual-credit-confirm">
      <div class="rounded-lg border border-gray-100 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-800">
        <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.form.user') }}</p>
        <p class="mt-1 text-sm font-medium text-gray-900 dark:text-white" data-test="manual-credit-confirm-user">
          <span class="font-mono">#{{ selectedUser?.id }}</span>
          <span class="ml-2">{{ selectedUser?.email }}</span>
          <span v-if="selectedUser?.username" class="ml-1 text-gray-500 dark:text-dark-400">({{ selectedUser.username }})</span>
        </p>
      </div>

      <div class="grid gap-3 sm:grid-cols-3">
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.form.confirmPaidDelta') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-emerald-600 dark:text-emerald-400" data-test="manual-credit-confirm-paid">
            +{{ formatFinanceAmount(paidCanonical) }}
          </p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.form.confirmBonusDelta') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-amber-600 dark:text-amber-400" data-test="manual-credit-confirm-bonus">
            +{{ formatFinanceAmount(bonusCanonical) }}
          </p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.form.confirmTotalDelta') }}</p>
          <p class="mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white" data-test="manual-credit-confirm-total">
            +{{ totalPreview }}
          </p>
        </div>
      </div>

      <div class="space-y-3 rounded-lg border border-gray-100 bg-white p-4 text-sm dark:border-dark-700 dark:bg-dark-900">
        <div>
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.form.reason') }}</p>
          <p class="mt-1 break-words text-gray-900 dark:text-white" data-test="manual-credit-confirm-reason">{{ reason.trim() }}</p>
        </div>
        <div v-if="reference.trim()">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.form.reference') }}</p>
          <p class="mt-1 break-words text-gray-900 dark:text-white">{{ reference.trim() }}</p>
        </div>
        <div v-if="remark.trim()">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.finance.form.remark') }}</p>
          <p class="mt-1 whitespace-pre-wrap break-words text-gray-900 dark:text-white">{{ remark.trim() }}</p>
        </div>
      </div>

      <p class="rounded-lg border border-blue-200 bg-blue-50 p-3 text-sm text-blue-800 dark:border-blue-700/50 dark:bg-blue-900/20 dark:text-blue-300">
        {{ t('admin.finance.form.confirmHint') }}
      </p>

      <p v-if="submitError" class="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/40 dark:bg-red-900/20 dark:text-red-300" data-test="manual-credit-error">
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
          :disabled="submitting"
          data-test="manual-credit-next"
          @click="goNext"
        >
          {{ t('admin.finance.form.next') }}
        </button>
        <template v-else>
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="submitting"
            data-test="manual-credit-back"
            @click="goBack"
          >
            {{ t('admin.finance.form.back') }}
          </button>
          <button
            type="button"
            class="btn btn-primary"
            :disabled="submitting"
            data-test="manual-credit-submit"
            @click="submit"
          >
            {{ submitting ? t('admin.finance.form.submitting') : t('admin.finance.form.submit') }}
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
import FinanceUserPicker from './FinanceUserPicker.vue'
import { useAppStore } from '@/stores/app'
import { createManualCredit } from '@/api/admin/finance'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import { isStepUpBlocked, isStepUpCancelled, stepUpBlockReason, useStepUp } from '@/composables/useStepUp'
import { PayloadBoundIdempotencyKey } from '../idempotency'
import {
  exceedsMaxFinanceAmount,
  formatFinanceAmount,
  formatScaledFinanceAmount,
  parseFinanceAmount,
} from '../decimal'
import type { CreateManualCreditRequest, FinanceMutationResult, FinanceUserOption, ManualCredit } from '@/types/finance'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  close: []
  success: [result: FinanceMutationResult<ManualCredit>]
}>()

const { t } = useI18n()
const appStore = useAppStore()
const stepUp = useStepUp()
const pendingKey = new PayloadBoundIdempotencyKey()

const step = ref<1 | 2>(1)
const selectedUser = ref<FinanceUserOption | null>(null)
const paidAmount = ref('')
const bonusAmount = ref('')
const reason = ref('')
const reference = ref('')
const remark = ref('')
const showErrors = ref(false)
const submitting = ref(false)
const submitError = ref('')

const paidText = computed(() => paidAmount.value.trim())
const bonusText = computed(() => bonusAmount.value.trim())
const paidParsed = computed(() => parseFinanceAmount(paidText.value === '' ? '0' : paidText.value))
const bonusParsed = computed(() => parseFinanceAmount(bonusText.value === '' ? '0' : bonusText.value))
const paidCanonical = computed(() => (paidParsed.value.ok ? paidParsed.value.canonical : '0'))
const bonusCanonical = computed(() => (bonusParsed.value.ok ? bonusParsed.value.canonical : '0'))

const paidError = computed(() => {
  if (paidText.value === '' || paidParsed.value.ok) return ''
  return paidParsed.value.reason === 'out_of_range'
    ? t('admin.finance.form.amountTooLarge')
    : t('admin.finance.form.amountInvalid')
})

const bonusError = computed(() => {
  if (bonusText.value === '' || bonusParsed.value.ok) return ''
  return bonusParsed.value.reason === 'out_of_range'
    ? t('admin.finance.form.amountTooLarge')
    : t('admin.finance.form.amountInvalid')
})

const totalPreview = computed(() => {
  if (!paidParsed.value.ok || !bonusParsed.value.ok) return '0.00'
  const sum = paidParsed.value.scaled + bonusParsed.value.scaled
  return formatScaledFinanceAmount(sum, 2)
})

const amountsError = computed(() => {
  if (paidError.value) return paidError.value
  if (bonusError.value) return bonusError.value
  if (!paidParsed.value.ok || !bonusParsed.value.ok) return ''
  const sum = paidParsed.value.scaled + bonusParsed.value.scaled
  if (sum === 0n) return t('admin.finance.form.amountZero')
  if (exceedsMaxFinanceAmount(sum)) return t('admin.finance.form.amountTooLarge')
  return ''
})

const reasonLength = computed(() => Array.from(reason.value.trim()).length)
const reasonError = computed(() => {
  if (reasonLength.value === 0) return t('admin.finance.form.reasonRequired')
  if (reasonLength.value > 500) return t('admin.finance.form.reasonTooLong')
  return ''
})
const referenceError = computed(() =>
  Array.from(reference.value.trim()).length > 128 ? t('admin.finance.form.referenceTooLong') : '',
)
const remarkError = computed(() =>
  Array.from(remark.value.trim()).length > 500 ? t('admin.finance.form.remarkTooLong') : '',
)

const visibleAmountsError = computed(() => {
  if (!amountsError.value) return ''
  if (!showErrors.value && paidText.value === '' && bonusText.value === '') return ''
  return amountsError.value
})

const visibleReasonError = computed(() => {
  if (!reasonError.value) return ''
  if (!showErrors.value && reason.value === '') return ''
  return reasonError.value
})

const canProceed = computed(() =>
  selectedUser.value !== null &&
  amountsError.value === '' &&
  reasonError.value === '' &&
  referenceError.value === '' &&
  remarkError.value === '',
)

function resetForm() {
  step.value = 1
  selectedUser.value = null
  paidAmount.value = ''
  bonusAmount.value = ''
  reason.value = ''
  reference.value = ''
  remark.value = ''
  showErrors.value = false
  submitError.value = ''
  pendingKey.reset()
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
  if (submitting.value) return
  showErrors.value = true
  if (!canProceed.value || !selectedUser.value) {
    step.value = 1
    return
  }

  const payload: CreateManualCreditRequest = {
    user_id: selectedUser.value.id,
    paid_amount: paidCanonical.value,
    bonus_amount: bonusCanonical.value,
    reason: reason.value.trim(),
    reference: reference.value.trim(),
    remark: remark.value.trim(),
  }
  const idempotencyKey = pendingKey.resolve(payload)
  submitting.value = true
  submitError.value = ''
  try {
    const result = await stepUp.run(() => createManualCredit(payload, idempotencyKey))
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
      if (extractApiErrorCode(error) === 'IDEMPOTENCY_KEY_CONFLICT') {
        pendingKey.reset()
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
