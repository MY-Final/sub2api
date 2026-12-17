<template>
  <div class="card p-4">
    <DataTable
      :columns="columns"
      :data="items"
      :loading="loading"
      :row-key="resolveRowKey"
      :selectable="selectable"
      :selected-keys="selectedKeys"
      :is-row-selectable="isRowSelectable"
      @update:selected-keys="handleSelectionChange"
    >
      <template #cell-source="{ row }">
        <div class="min-w-0 space-y-0.5 text-left">
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="badge" :class="row.source_type === 'manual_credit' ? 'badge-primary' : 'badge-gray'">
              {{ sourceTypeLabel(row.source_type) }}
            </span>
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ sourceKindLabel(row.source_kind) }}</span>
          </div>
          <div class="font-mono text-sm text-gray-900 dark:text-white" :title="`${row.source_type}:${row.source_id}`">
            #{{ row.source_id }}
          </div>
          <div v-if="row.reference" class="max-w-56 truncate font-mono text-xs text-gray-500 dark:text-dark-400" :title="row.reference">
            {{ row.reference }}
          </div>
        </div>
      </template>

      <template #cell-user="{ row }">
        <div class="min-w-0 space-y-0.5 text-left">
          <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.user_id }}</div>
          <div class="max-w-56 truncate text-sm text-gray-700 dark:text-gray-300" :title="row.user_email">
            {{ row.user_email || '-' }}
          </div>
          <div v-if="row.user_username" class="max-w-56 truncate text-xs text-gray-500 dark:text-dark-400">
            {{ row.user_username }}
          </div>
        </div>
      </template>

      <template #cell-amount="{ value }">
        <span class="font-mono text-sm font-medium text-gray-900 dark:text-white">{{ formatFinanceAmount(value) }}</span>
      </template>

      <template #cell-split="{ row }">
        <div class="space-y-0.5 text-left text-xs">
          <div class="text-gray-700 dark:text-gray-300">
            {{ t('admin.finance.refundCenter.columns.paid') }}:
            <span class="font-mono">{{ formatFinanceAmount(row.paid_amount) }}</span>
          </div>
          <div class="text-gray-700 dark:text-gray-300">
            {{ t('admin.finance.refundCenter.columns.bonus') }}:
            <span class="font-mono">{{ formatFinanceAmount(row.bonus_amount) }}</span>
          </div>
          <div v-if="isSubscriptionOrder(row)" class="text-gray-500 dark:text-dark-400">
            {{ t('admin.finance.refundCenter.columns.subscriptionDays', { days: subscriptionDays(row) }) }}
          </div>
        </div>
      </template>

      <template #cell-state="{ row }">
        <div class="space-y-1 text-left">
          <span class="badge" :class="stateBadgeClass(row.refund_state)">
            {{ stateLabel(row.refund_state) }}
          </span>
          <p v-if="!row.cash_eligible" class="max-w-48 text-xs text-gray-500 dark:text-dark-400" :title="blockedReason(row.cash_blocked_reason)">
            {{ blockedReason(row.cash_blocked_reason) }}
          </p>
        </div>
      </template>

      <template #cell-created_at="{ value }">
        <span class="text-xs text-gray-600 dark:text-dark-300">{{ displayDateTime(value) }}</span>
      </template>

      <template #cell-actions="{ row }">
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium"
          :class="row.cash_eligible
            ? 'text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20'
            : 'cursor-not-allowed text-gray-400 dark:text-dark-500'"
          :disabled="!row.cash_eligible"
          :title="row.cash_eligible ? t('admin.finance.refundCenter.actions.cashRefund') : blockedReason(row.cash_blocked_reason)"
          data-test="refund-cash-open"
          @click.stop="emit('cash-refund', row)"
        >
          <Icon name="creditCard" size="sm" />
          {{ t('admin.finance.refundCenter.actions.cashRefund') }}
        </button>
      </template>
    </DataTable>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import DataTable from '@/components/common/DataTable.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime } from '@/utils/format'
import { formatFinanceAmount } from '../decimal'
import type { Column } from '@/components/common/types'
import type { RefundQueueItem, RefundState } from '@/types/finance'

const props = withDefaults(defineProps<{
  items: RefundQueueItem[]
  loading?: boolean
  selectable?: boolean
  selectedKeys?: Array<string | number>
  selectionLimitReached?: boolean
}>(), {
  loading: false,
  selectable: false,
  selectedKeys: () => [],
  selectionLimitReached: false,
})

const emit = defineEmits<{
  'cash-refund': [row: RefundQueueItem]
  selectionChange: [keys: Array<string | number>]
}>()

const { t } = useI18n()

const columns = computed<Column[]>(() => [
  { key: 'source', label: t('admin.finance.refundCenter.columns.source') },
  { key: 'user', label: t('admin.finance.refundCenter.columns.user') },
  { key: 'amount', label: t('admin.finance.refundCenter.columns.amount') },
  { key: 'split', label: t('admin.finance.refundCenter.columns.split') },
  { key: 'state', label: t('admin.finance.refundCenter.columns.state') },
  { key: 'created_at', label: t('admin.finance.refundCenter.columns.createdAt') },
  { key: 'actions', label: t('admin.finance.refundCenter.columns.actions') },
])

function sourceTypeLabel(sourceType: string): string {
  if (sourceType === 'payment_order') return t('admin.finance.refundCenter.filters.paymentOrder')
  if (sourceType === 'manual_credit') return t('admin.finance.refundCenter.filters.manualCredit')
  return sourceType || '-'
}

function sourceKindLabel(sourceKind: string): string {
  const key = `admin.finance.refundCenter.sourceKinds.${sourceKind}`
  const translated = t(key)
  return translated === key ? sourceKind || '-' : translated
}

function stateLabel(state: RefundState): string {
  return t(`admin.finance.refundCenter.states.${state}`)
}

function stateBadgeClass(state: RefundState): string {
  if (state === 'refunded') return 'badge-gray'
  if (state === 'processing') return 'badge-warning'
  return 'badge-success'
}

function blockedReason(reason: string): string {
  if (!reason) return ''
  const key = `admin.finance.refundCenter.blockedReasons.${reason}`
  const translated = t(key)
  return translated === key ? reason : translated
}

function isSubscriptionOrder(row: RefundQueueItem): boolean {
  return row.source_type === 'payment_order' && row.source_kind === 'subscription'
}

function subscriptionDays(row: RefundQueueItem): number {
  return Number(row.subscription_days || 0)
}

function resolveRowKey(row: RefundQueueItem): string {
  return `${row.source_type}:${row.source_id}`
}

function displayDateTime(value: string | null | undefined): string {
  if (!value) return '-'
  return formatDateTime(value) || '-'
}

function isRowSelectable(row: RefundQueueItem): boolean {
  if (row.cash_eligible !== true) return false
  if (!props.selectionLimitReached) return true
  return props.selectedKeys.includes(resolveRowKey(row))
}

function handleSelectionChange(keys: Array<string | number>) {
  emit('selectionChange', keys)
}
</script>
