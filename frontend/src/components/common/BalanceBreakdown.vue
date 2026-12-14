<template>
  <div
    v-if="paid != null || bonus != null"
    class="flex flex-wrap gap-x-3 text-xs tabular-nums text-gray-500 dark:text-gray-400"
  >
    <span v-if="paid != null">{{ t('common.paid') }} {{ formatBalanceAmount(paid) }}</span>
    <span v-if="bonus != null">{{ t('common.bonus') }} {{ formatBalanceAmount(bonus) }}</span>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { formatBalanceAmount } from '@/utils/balance'

defineProps<{ paid?: number | null; bonus?: number | null }>()
const { t } = useI18n()
</script>
