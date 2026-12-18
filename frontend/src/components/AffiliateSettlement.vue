<template>
  <div v-if="record.thawed_at || record.frozen_amount" class="mt-1 whitespace-nowrap text-xs leading-5 text-gray-500 dark:text-gray-400">
    <div v-if="record.frozen_amount" class="font-medium tabular-nums text-amber-700 dark:text-amber-400">
      {{ t('affiliate.stats.frozen') }} {{ formatCurrency(record.frozen_amount) }}
    </div>
    <div v-if="record.scheduled_thaw_at">{{ t('affiliate.stats.scheduled') }} · {{ formatDateTime(record.scheduled_thaw_at) }}</div>
    <div v-if="record.thawed_at">{{ t('affiliate.stats.thawed') }} · {{ formatDateTime(record.thawed_at) }}</div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { formatCurrency, formatDateTime } from '@/utils/format'
import type { AffiliateRebateRecord } from '@/types'

defineProps<{ record: Pick<AffiliateRebateRecord, 'scheduled_thaw_at' | 'thawed_at' | 'frozen_amount'> }>()
const { t } = useI18n()
</script>
