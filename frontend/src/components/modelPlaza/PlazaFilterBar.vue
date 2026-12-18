<template>
  <section class="grid items-start gap-x-6 gap-y-3 lg:grid-cols-[1fr_auto]">
    <div class="flex items-center gap-3 lg:col-start-2 lg:row-start-1">
      <div class="relative flex-1 lg:w-72">
        <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
        <input
          v-model="search"
          type="search"
          :aria-label="t('modelPlaza.filters.modelLabel')"
          :placeholder="t('modelPlaza.filters.searchPlaceholder')"
          class="h-9 w-full rounded-lg border border-gray-200 bg-white pl-9 pr-3 text-sm focus:border-teal-500 focus:outline-none dark:border-dark-600 dark:bg-dark-800 dark:text-white"
        />
      </div>
      <button
        v-if="search || platform !== 'all' || groupId !== 'all' || rate !== 'all'"
        type="button"
        class="text-sm text-teal-700 hover:underline dark:text-teal-300"
        @click="reset"
      >
        {{ t('common.reset') }}
      </button>
    </div>
    <div class="filter-row lg:col-start-1 lg:row-start-1" role="group" :aria-label="t('modelPlaza.filters.platformLabel')">
      <span>{{ t('modelPlaza.filters.platformLabel') }}</span>
      <div class="options">
        <button type="button" :aria-pressed="platform === 'all'" @click="platform = 'all'">
          {{ t('modelPlaza.filters.all') }}
        </button>
        <button
          v-for="name in platforms"
          :key="name"
          type="button"
          :aria-pressed="platform === name"
          :disabled="!platformEnabled(name)"
          @click="platform = name"
        >
          <PlatformIcon :platform="name as GroupPlatform" size="xs" :style="{ color: platformAccentColor(name) }" />
          {{ platformLabel(name) }}
        </button>
      </div>
    </div>
    <div class="filter-row lg:col-span-2" role="group" :aria-label="t('modelPlaza.filters.rateLabel')">
      <span>{{ t('modelPlaza.filters.rateLabel') }}</span>
      <div class="options">
        <button type="button" :aria-pressed="rate === 'all'" @click="rate = 'all'">
          {{ t('modelPlaza.filters.all') }}
        </button>
        <button
          v-for="multiplier in rates"
          :key="multiplier"
          type="button"
          :aria-pressed="rate === multiplier"
          :disabled="!rateEnabled(multiplier)"
          @click="rate = multiplier"
        >
          {{ multiplier }}×
        </button>
      </div>
    </div>
    <div class="filter-row lg:col-span-2" role="group" :aria-label="t('modelPlaza.filters.groupLabel')">
      <span>{{ t('modelPlaza.filters.groupLabel') }}</span>
      <div class="options">
        <button type="button" :aria-pressed="groupId === 'all'" @click="groupId = 'all'">
          {{ t('modelPlaza.filters.all') }}
        </button>
        <button
          v-for="group in groups"
          :key="group.id"
          type="button"
          :aria-pressed="groupId === group.id"
          :disabled="!groupEnabled(group)"
          @click="groupId = group.id"
        >
          <span class="[overflow-wrap:anywhere]">{{ group.name }}</span>
          <span class="rounded bg-teal-500/10 px-1.5 text-xs font-semibold text-teal-700 dark:text-teal-300">{{ group.rate }}×</span>
        </button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import type { GroupPlatform } from '@/types'
import { platformAccentColor, platformLabel } from '@/utils/platformColors'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{
  /** 数据中出现的平台(去重排序后)。 */
  platforms: string[]
  /** 全量分组(含平台与生效倍率),三个维度的置灰联动由此推导。 */
  groups: Array<{ id: number; name: string; platform: string; rate: number }>
  /** 全量生效倍率去重升序。 */
  rates: number[]
}>()

const platform = defineModel<string>('platform', { required: true })
const groupId = defineModel<number | 'all'>('groupId', { required: true })
const rate = defineModel<number | 'all'>('rate', { required: true })
const search = defineModel<string>('search', { required: true })
const { t } = useI18n()

function reset() {
  platform.value = 'all'
  groupId.value = 'all'
  rate.value = 'all'
  search.value = ''
}

function platformEnabled(p: string): boolean {
  return props.groups.some(
    (g) =>
      g.platform === p &&
      (groupId.value === 'all' || g.id === groupId.value) &&
      (rate.value === 'all' || g.rate === rate.value)
  )
}

function groupEnabled(g: { platform: string; rate: number }): boolean {
  return (
    (platform.value === 'all' || g.platform === platform.value) &&
    (rate.value === 'all' || g.rate === rate.value)
  )
}

function rateEnabled(r: number): boolean {
  return props.groups.some(
    (g) =>
      g.rate === r &&
      (platform.value === 'all' || g.platform === platform.value) &&
      (groupId.value === 'all' || g.id === groupId.value)
  )
}
</script>

<style scoped>
.filter-row {
  @apply grid grid-cols-[4rem_minmax(0,1fr)] items-start gap-2 text-sm text-gray-500 dark:text-dark-300;
}

.filter-row > span {
  @apply break-words py-1.5;
}

.options {
  @apply flex flex-wrap gap-2;
}

.options button {
  @apply inline-flex min-h-8 max-w-full items-center gap-2 rounded-lg border border-gray-200 bg-white px-3 py-1 text-left font-medium tabular-nums text-gray-700 transition-colors enabled:hover:border-teal-500 disabled:cursor-not-allowed disabled:opacity-40 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200;
}

.options button[aria-pressed='true'] {
  @apply border-teal-600 bg-teal-50 text-teal-800 dark:border-teal-400 dark:bg-teal-500/10 dark:text-teal-200;
}
</style>
