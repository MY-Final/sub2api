<template>
  <BaseDialog :show="show" :title="operation === 'add' ? t('admin.users.deposit') : t('admin.users.withdraw')" width="narrow" @close="$emit('close')">
    <form v-if="user" id="balance-form" @submit.prevent="handleBalanceSubmit" class="space-y-5">
      <div class="flex items-center gap-3 rounded-xl bg-gray-50 p-4 dark:bg-dark-700">
        <div class="flex h-10 w-10 items-center justify-center rounded-full bg-primary-100"><span class="text-lg font-medium text-primary-700">{{ user.email.charAt(0).toUpperCase() }}</span></div>
        <div class="min-w-0 flex-1">
          <p class="truncate font-medium text-gray-900 dark:text-gray-100">{{ user.email }}</p>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.users.currentBalance') }}: {{ formatBalanceAmount(user.balance) }}</p>
          <BalanceBreakdown :paid="user.paid_balance" :bonus="user.bonus_balance" />
        </div>
      </div>
      <div class="space-y-2">
        <BalanceAmountInputs v-model:paid="form.paid" v-model:bonus="form.bonus" step="0.00000001" />
        <div class="flex flex-wrap items-center justify-between gap-2 text-sm">
          <span>{{ operation === 'add' ? t('admin.users.depositAmount') : t('admin.users.withdrawAmount') }}: {{ formatBalanceAmount(amount) }}</span>
          <button v-if="operation === 'subtract'" type="button" @click="fillAllBalance" class="btn btn-secondary">{{ t('admin.users.withdrawAll') }}</button>
        </div>
      </div>
      <div><label for="balance-notes" class="input-label">{{ t('admin.users.notes') }}</label><textarea id="balance-notes" v-model="form.notes" rows="3" class="input"></textarea></div>
      <p v-if="insufficientBalance" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ t('admin.users.insufficientBalance') }}</p>
      <div v-else-if="amount > 0" class="rounded-xl border border-blue-200 bg-blue-50 p-4 dark:border-blue-800 dark:bg-blue-950">
        <div class="flex items-center justify-between text-sm">
          <span class="text-gray-700 dark:text-gray-300">{{ t('admin.users.newBalance') }}:</span>
          <span class="font-bold text-gray-900 dark:text-gray-100">{{ formatBalanceAmount(user.balance + direction * amount) }}</span>
        </div>
        <BalanceBreakdown
          :paid="user.paid_balance != null ? user.paid_balance + direction * form.paid : undefined"
          :bonus="user.bonus_balance != null ? user.bonus_balance + direction * form.bonus : undefined"
          class="mt-1 justify-end"
        />
      </div>
    </form>
    <template #footer>
      <div class="flex justify-end gap-3">
        <button @click="$emit('close')" class="btn btn-secondary">{{ t('common.cancel') }}</button>
        <button type="submit" form="balance-form" :disabled="submitting || !amount || insufficientBalance" class="btn" :class="operation === 'add' ? 'bg-emerald-600 text-white' : 'btn-danger'">{{ submitting ? t('common.saving') : t('common.confirm') }}</button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { PayloadBoundIdempotencyKey } from '@/api/idempotency'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'
import type { AdminUser } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import BalanceBreakdown from '@/components/common/BalanceBreakdown.vue'
import BalanceAmountInputs from '@/components/admin/BalanceAmountInputs.vue'
import { balanceTotal, formatBalanceAmount } from '@/utils/balance'

const props = defineProps<{ show: boolean, user: AdminUser | null, operation: 'add' | 'subtract' }>()
const emit = defineEmits<{ close: []; success: [userId: number] }>()
const { t } = useI18n()
const appStore = useAppStore()
const submitting = ref(false)
const form = reactive({ paid: 0, bonus: 0, notes: '' })
const pendingKey = new PayloadBoundIdempotencyKey()
const amount = computed(() => balanceTotal(form.paid, form.bonus))
const direction = computed(() => props.operation === 'add' ? 1 : -1)
const insufficientBalance = computed(() => {
  const user = props.user
  if (!user || props.operation !== 'subtract') return false
  return amount.value > user.balance ||
    (user.paid_balance != null && form.paid > Math.max(0, user.paid_balance)) ||
    (user.bonus_balance != null && form.bonus > Math.max(0, user.bonus_balance))
})

watch(() => props.show, (show) => {
  if (show) {
    Object.assign(form, { paid: 0, bonus: 0, notes: '' })
    pendingKey.reset()
  }
})

// 填入全部余额
const fillAllBalance = () => {
  if (!props.user) return
  const available = Math.max(0, props.user.balance)
  form.bonus = Math.min(available, Math.max(0, props.user.bonus_balance ?? 0))
  form.paid = Number((available - form.bonus).toFixed(8))
}

const handleBalanceSubmit = async () => {
  if (!props.user || submitting.value) return
  if (amount.value <= 0) {
    appStore.showError(t('admin.users.amountRequired'))
    return
  }
  if (insufficientBalance.value) {
    appStore.showError(t('admin.users.insufficientBalance'))
    return
  }
  const userId = props.user.id
  const payload = {
    user_id: userId,
    balance: amount.value,
    bonus_amount: form.bonus,
    operation: props.operation,
    notes: form.notes
  }
  const idempotencyKey = pendingKey.resolve(payload)
  submitting.value = true
  try {
    await adminAPI.users.updateBalance(
      userId,
      amount.value,
      props.operation,
      form.notes,
      form.bonus,
      idempotencyKey
    )
    pendingKey.reset()
    appStore.showSuccess(t('common.success'))
    emit('success', userId)
    if (props.user?.id === userId) emit('close')
  } catch (error) {
    if (extractApiErrorCode(error) === 'IDEMPOTENCY_KEY_CONFLICT') {
      pendingKey.reset()
    }
    appStore.showError(extractApiErrorMessage(error, t('common.error')))
  } finally {
    submitting.value = false
  }
}
</script>
