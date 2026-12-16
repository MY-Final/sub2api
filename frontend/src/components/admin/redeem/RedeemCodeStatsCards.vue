<template>
  <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4" data-test="redeem-stats">
    <section class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm dark:border-dark-700 dark:bg-dark-800">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.redeem.stats.totalTitle') }}
          </p>
          <p
            class="mt-1 text-2xl font-semibold tabular-nums text-gray-900 dark:text-white"
            data-test="stat-total"
          >
            {{ displayCount(stats?.total) }}
          </p>
        </div>
        <div class="rounded-lg bg-primary-50 p-2 text-primary-600 dark:bg-primary-900/30 dark:text-primary-300">
          <Icon name="gift" size="md" />
        </div>
      </div>
      <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
        {{ t('admin.redeem.stats.basedOnFilter') }}
      </p>
      <dl class="mt-3 grid grid-cols-2 gap-x-4 gap-y-2 border-t border-gray-100 pt-3 text-xs dark:border-dark-700">
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.status.unused') }}</dt>
          <dd class="font-medium tabular-nums text-green-600 dark:text-green-400">
            {{ displayCount(stats?.unused) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.status.used') }}</dt>
          <dd class="font-medium tabular-nums text-gray-700 dark:text-gray-200">
            {{ displayCount(stats?.used) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.status.expired') }}</dt>
          <dd class="font-medium tabular-nums text-red-600 dark:text-red-400">
            {{ displayCount(stats?.expired) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.status.disabled') }}</dt>
          <dd class="font-medium tabular-nums text-amber-600 dark:text-amber-400">
            {{ displayCount(stats?.disabled) }}
          </dd>
        </div>
      </dl>
    </section>

    <section class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm dark:border-dark-700 dark:bg-dark-800">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.redeem.stats.redeemedAmount') }}
          </p>
          <p
            class="mt-1 text-2xl font-semibold tabular-nums text-gray-900 dark:text-white"
            data-test="stat-redeemed"
          >
            {{ displayAmount(stats?.redeemed_amount) }}
          </p>
        </div>
        <div class="rounded-lg bg-green-100 p-2 text-green-600 dark:bg-green-900/30 dark:text-green-400">
          <Icon name="dollar" size="md" />
        </div>
      </div>
      <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
        {{ t('admin.redeem.stats.redeemedHint') }}
      </p>
      <dl class="mt-3 space-y-2 border-t border-gray-100 pt-3 text-xs dark:border-dark-700">
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.stats.paidAmount') }}</dt>
          <dd class="font-medium tabular-nums text-gray-700 dark:text-gray-200">
            {{ displayAmount(stats?.redeemed_paid_amount) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.stats.bonusAmount') }}</dt>
          <dd class="font-medium tabular-nums text-green-600 dark:text-green-400">
            {{ displayAmount(stats?.redeemed_bonus_amount) }}
          </dd>
        </div>
      </dl>
    </section>

    <section class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm dark:border-dark-700 dark:bg-dark-800">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.redeem.stats.availableAmount') }}
          </p>
          <p
            class="mt-1 text-2xl font-semibold tabular-nums text-gray-900 dark:text-white"
            data-test="stat-available"
          >
            {{ displayAmount(stats?.available_amount) }}
          </p>
        </div>
        <div class="rounded-lg bg-amber-100 p-2 text-amber-600 dark:bg-amber-900/30 dark:text-amber-400">
          <Icon name="creditCard" size="md" />
        </div>
      </div>
      <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
        {{ t('admin.redeem.stats.availableHint') }}
      </p>
      <dl class="mt-3 space-y-2 border-t border-gray-100 pt-3 text-xs dark:border-dark-700">
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.stats.paidAmount') }}</dt>
          <dd class="font-medium tabular-nums text-gray-700 dark:text-gray-200">
            {{ displayAmount(stats?.available_paid_amount) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.stats.bonusAmount') }}</dt>
          <dd class="font-medium tabular-nums text-green-600 dark:text-green-400">
            {{ displayAmount(stats?.available_bonus_amount) }}
          </dd>
        </div>
      </dl>
    </section>

    <section class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm dark:border-dark-700 dark:bg-dark-800">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">
            {{ t('admin.redeem.stats.redemptionRate') }}
          </p>
          <p
            class="mt-1 text-2xl font-semibold tabular-nums text-gray-900 dark:text-white"
            data-test="stat-rate"
          >
            {{ displayRate }}
          </p>
        </div>
        <div class="rounded-lg bg-purple-100 p-2 text-purple-600 dark:bg-purple-900/30 dark:text-purple-400">
          <Icon name="trendingUp" size="md" />
        </div>
      </div>
      <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
        {{ t('admin.redeem.stats.redeemedRateDetail', { used: stats?.used ?? 0, total: stats?.total ?? 0 }) }}
      </p>
      <dl class="mt-3 space-y-2 border-t border-gray-100 pt-3 text-xs dark:border-dark-700">
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.stats.issuedAmount') }}</dt>
          <dd class="font-medium tabular-nums text-gray-700 dark:text-gray-200">
            {{ displayAmount(stats?.issued_amount) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.stats.expiredAmount') }}</dt>
          <dd class="font-medium tabular-nums text-red-600 dark:text-red-400">
            {{ displayAmount(stats?.expired_amount) }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-2">
          <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.redeem.stats.disabledAmount') }}</dt>
          <dd class="font-medium tabular-nums text-amber-600 dark:text-amber-400">
            {{ displayAmount(stats?.disabled_amount) }}
          </dd>
        </div>
      </dl>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RedeemCodeStats } from '@/types'
import { formatBalanceAmount } from '@/utils/balance'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{
  stats: RedeemCodeStats | null
  loading: boolean
}>()

const { t } = useI18n()

const hasStats = computed(() => props.stats !== null)

const displayCount = (value?: number) => {
  if (!hasStats.value) return props.loading ? '—' : '-'
  return (value ?? 0).toLocaleString()
}

const displayAmount = (value?: number) => {
  if (!hasStats.value) return props.loading ? '—' : '-'
  return formatBalanceAmount(value ?? 0)
}

const displayRate = computed(() => {
  if (!hasStats.value) return props.loading ? '—' : '-'
  const total = props.stats?.total ?? 0
  if (total === 0) return '0%'
  return `${Math.round(((props.stats?.used ?? 0) / total) * 100)}%`
})
</script>
