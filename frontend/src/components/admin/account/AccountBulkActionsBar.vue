<template>
  <BulkActionsBar
    :count="selectedIds.length"
    :label="barLabel"
    :clear-label="t('admin.accounts.bulkActions.clear')"
    :visible="true"
    @clear="$emit('clear')"
  >
    <button
      v-if="selectedIds.length > 0"
      type="button"
      class="text-xs font-medium text-primary-700 hover:text-primary-800 dark:text-primary-300 dark:hover:text-primary-200"
      @click="$emit('select-page')"
    >
      {{ t('admin.accounts.bulkActions.selectCurrentPage') }}
    </button>
    <button
      v-if="!allResultsSelected && totalResults > selectedIds.length"
      type="button"
      :disabled="selectingAll"
      class="text-xs font-medium text-primary-700 hover:text-primary-800 disabled:cursor-not-allowed disabled:opacity-60 dark:text-primary-300 dark:hover:text-primary-200"
      @click="$emit('select-all-results')"
    >
      {{
        selectingAll
          ? t('admin.accounts.bulkActions.selectingAll')
          : t('admin.accounts.bulkActions.selectAllResults', { count: totalResults })
      }}
    </button>
    <template v-if="selectedIds.length > 0">
      <button type="button" @click="$emit('delete')" class="btn btn-danger btn-sm">{{ t('admin.accounts.bulkActions.delete') }}</button>
      <button type="button" @click="$emit('reset-status')" class="btn btn-secondary btn-sm">{{ t('admin.accounts.bulkActions.resetStatus') }}</button>
      <button type="button" @click="$emit('refresh-token')" class="btn btn-secondary btn-sm">{{ t('admin.accounts.bulkActions.refreshToken') }}</button>
      <button type="button" @click="$emit('probe-upstream-billing')" class="btn btn-secondary btn-sm">{{ t('admin.accounts.bulkActions.probeUpstreamBilling') }}</button>
      <button type="button" @click="$emit('toggle-schedulable', true)" class="btn btn-success btn-sm">{{ t('admin.accounts.bulkActions.enableScheduling') }}</button>
      <button type="button" @click="$emit('toggle-schedulable', false)" class="btn btn-warning btn-sm">{{ t('admin.accounts.bulkActions.disableScheduling') }}</button>
      <button type="button" @click="$emit('edit-selected')" class="btn btn-primary btn-sm">{{ t('admin.accounts.bulkActions.edit') }}</button>
    </template>
    <button type="button" @click="$emit('edit-filtered')" class="btn btn-primary btn-sm">
      {{ t('admin.accounts.bulkEdit.submit') }}
    </button>
  </BulkActionsBar>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import BulkActionsBar from '@/components/common/BulkActionsBar.vue'

const props = defineProps<{
  selectedIds: number[]
  totalResults: number
  selectingAll: boolean
  allResultsSelected: boolean
}>()

defineEmits([
  'delete',
  'edit-selected',
  'edit-filtered',
  'clear',
  'select-page',
  'select-all-results',
  'toggle-schedulable',
  'reset-status',
  'refresh-token',
  'probe-upstream-billing'
])

const { t } = useI18n()

const barLabel = computed(() => {
  if (props.allResultsSelected) return t('admin.accounts.bulkActions.selectedAllUnit')
  if (props.selectedIds.length > 0) return t('admin.accounts.bulkActions.selectedUnit')
  return t('admin.accounts.bulkEdit.title')
})
</script>
