<template>
  <DataTable :columns="columns" :data="items" :loading="loading" row-key="id">
    <template #cell-created_at="{ value }">
      <span class="whitespace-nowrap text-xs text-gray-600 dark:text-dark-300">{{ displayDateTime(value) }}</span>
    </template>
    <template #cell-user="{ row }">
      <div class="min-w-0 space-y-0.5">
        <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.user_id }}</div>
        <div v-if="row.user_email" class="max-w-56 truncate text-xs text-gray-600 dark:text-dark-300" :title="row.user_email">
          {{ row.user_email }}
        </div>
        <div v-if="row.user_username" class="max-w-56 truncate text-xs text-gray-500 dark:text-dark-400">
          {{ row.user_username }}
        </div>
      </div>
    </template>
    <template #cell-operation="{ value }">
      <span class="badge badge-gray whitespace-nowrap">{{ operationLabel(value) }}</span>
    </template>
    <template #cell-paid_delta="{ value }">
      <span class="whitespace-nowrap font-mono text-sm" :class="deltaClass(value)">
        {{ formatSignedFinanceAmount(value) }}
      </span>
    </template>
    <template #cell-bonus_delta="{ value }">
      <span class="whitespace-nowrap font-mono text-sm" :class="deltaClass(value)">
        {{ formatSignedFinanceAmount(value) }}
      </span>
    </template>
    <template #cell-balance_after="{ row }">
      <div
        class="space-y-0.5 whitespace-nowrap font-mono text-xs"
        :title="t(`${columnsPrefix}.balanceAfterHint`)"
      >
        <div class="text-gray-900 dark:text-white">{{ formatFinanceAmount(row.paid_after) }}</div>
        <div class="text-gray-500 dark:text-dark-400">{{ formatFinanceAmount(row.bonus_after) }}</div>
      </div>
    </template>
    <template #cell-operator="{ row }">
      <div v-if="row.operator_id || row.operator_username" class="space-y-0.5">
        <div v-if="row.operator_id" class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.operator_id }}</div>
        <div v-if="row.operator_username" class="max-w-40 truncate text-xs text-gray-500 dark:text-dark-400">
          {{ row.operator_username }}
        </div>
      </div>
      <span v-else class="text-gray-400 dark:text-dark-500">-</span>
    </template>
    <template #cell-reference="{ value }">
      <span class="block max-w-48 truncate font-mono text-xs text-gray-700 dark:text-gray-300" :title="value">
        {{ value || '-' }}
      </span>
    </template>
    <template #cell-reason="{ value }">
      <span class="block max-w-56 truncate text-sm text-gray-700 dark:text-gray-300" :title="value">
        {{ value || '-' }}
      </span>
    </template>
  </DataTable>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import DataTable from '@/components/common/DataTable.vue'
import { formatDateTime } from '@/utils/format'
import { ledgerOperationKey } from '@/utils/ledger'
import { formatFinanceAmount, formatSignedFinanceAmount } from '../decimal'
import { ledgerDeltaTone } from '../ledger'
import type { Column } from '@/components/common/types'
import type { LedgerTransaction } from '@/types/finance'

const props = withDefaults(
  defineProps<{
    items: LedgerTransaction[]
    loading?: boolean
    mode: 'admin' | 'user'
  }>(),
  { loading: false }
)

const { t } = useI18n()

const columnsPrefix = computed(() =>
  props.mode === 'admin'
    ? 'admin.finance.ledger.transactions.columns'
    : 'ledger.table.columns'
)
const operationsPrefix = computed(() =>
  props.mode === 'admin' ? 'admin.finance.ledger.operations' : 'ledger.operations'
)

const columns = computed<Column[]>(() => {
  const prefix = columnsPrefix.value
  const result: Column[] = [{ key: 'created_at', label: t(`${prefix}.createdAt`) }]
  if (props.mode === 'admin') {
    result.push({ key: 'user', label: t(`${prefix}.user`) })
  }
  result.push(
    { key: 'operation', label: t(`${prefix}.operation`) },
    { key: 'paid_delta', label: t(`${prefix}.paidDelta`) },
    { key: 'bonus_delta', label: t(`${prefix}.bonusDelta`) },
    { key: 'balance_after', label: t(`${prefix}.balanceAfter`) }
  )
  if (props.mode === 'admin') {
    result.push({ key: 'operator', label: t(`${prefix}.operator`) })
  }
  result.push(
    { key: 'reference', label: t(`${prefix}.reference`) },
    { key: 'reason', label: t(`${prefix}.reason`) }
  )
  return result
})

function displayDateTime(value: string | null | undefined): string {
  if (!value) return '-'
  return formatDateTime(value) || '-'
}

function operationLabel(operation: string): string {
  const key = ledgerOperationKey(operation)
  if (key === 'other' && operation.trim()) return operation.trim()
  return t(`${operationsPrefix.value}.${key}`)
}

function deltaClass(value: string | null | undefined): string {
  const tone = ledgerDeltaTone(value)
  if (tone === 'positive') return 'text-emerald-600 dark:text-emerald-400'
  if (tone === 'negative') return 'text-red-600 dark:text-red-400'
  return 'text-gray-500 dark:text-dark-400'
}
</script>
