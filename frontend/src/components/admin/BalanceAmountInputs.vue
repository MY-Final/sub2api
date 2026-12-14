<template>
  <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
    <label>
      <span class="input-label">{{ t('common.paidAmount') }} ($)</span>
      <input v-model.number="paid" type="number" min="0" :step="step" required class="input" />
    </label>
    <label>
      <span class="input-label">{{ t('common.bonusAmount') }} ($)</span>
      <input v-model.number="bonus" type="number" min="0" :step="step" required class="input" />
    </label>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{ step: string }>()
const paid = defineModel<number>('paid', { required: true })
const bonus = defineModel<number>('bonus', { required: true })
const { t } = useI18n()
</script>
