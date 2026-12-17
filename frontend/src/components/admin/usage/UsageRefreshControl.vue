<template>
  <div class="flex items-center gap-2" :title="statusTitle" data-testid="usage-refresh-control">
    <div class="w-36">
      <Select
        :model-value="mode"
        :options="options"
        :aria-label="t('usage.refreshMode.label')"
        @update:model-value="onModeChange"
      >
        <template #selected>
          <span class="inline-flex min-w-0 items-center gap-2">
            <span
              class="h-2 w-2 shrink-0 rounded-full"
              :class="statusDotClass"
              aria-hidden="true"
            />
            <span class="truncate">{{ selectedLabel }}</span>
          </span>
        </template>
      </Select>
    </div>
    <span class="sr-only" role="status">{{ statusTitle }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import {
  isUsageRefreshMode,
  type UsageRefreshMode,
  type UsageRefreshStatus,
} from '@/composables/useUsageLiveRefresh'

const props = defineProps<{
  mode: UsageRefreshMode
  status: UsageRefreshStatus
}>()

const emit = defineEmits<{
  (e: 'update:mode', value: UsageRefreshMode): void
}>()

const { t } = useI18n()

const options = computed<SelectOption[]>(() => [
  { value: 'live', label: t('usage.refreshMode.live') },
  { value: 'off', label: t('usage.refreshMode.off') },
  { value: '5', label: t('usage.refreshMode.interval', { seconds: 5 }) },
  { value: '10', label: t('usage.refreshMode.interval', { seconds: 10 }) },
  { value: '30', label: t('usage.refreshMode.interval', { seconds: 30 }) },
])

const selectedLabel = computed(() => (
  options.value.find((option) => option.value === props.mode)?.label ?? props.mode
))

const activeIntervalSeconds = computed(() => (
  props.mode === 'live' || props.mode === 'off' ? null : Number(props.mode)
))

const statusDotClass = computed(() => {
  if (props.mode === 'off') return 'bg-gray-300 dark:bg-dark-500'
  if (props.mode !== 'live') return 'bg-primary-500'
  if (props.status === 'connected') return 'bg-emerald-500'
  if (props.status === 'connecting' || props.status === 'reconnecting') return 'bg-amber-500 animate-pulse'
  return 'bg-gray-300 dark:bg-dark-500'
})

const statusTitle = computed(() => {
  if (props.mode === 'off') return t('usage.refreshMode.off')
  if (activeIntervalSeconds.value !== null) {
    return t('usage.refreshMode.auto', { seconds: activeIntervalSeconds.value })
  }
  if (props.status === 'connected') return t('usage.refreshMode.connected')
  if (props.status === 'reconnecting') return t('usage.refreshMode.reconnecting')
  if (props.status === 'connecting') return t('usage.refreshMode.connecting')
  return t('usage.refreshMode.paused')
})

const onModeChange = (value: string | number | boolean | null) => {
  if (typeof value === 'string' && isUsageRefreshMode(value)) {
    emit('update:mode', value)
  }
}
</script>
