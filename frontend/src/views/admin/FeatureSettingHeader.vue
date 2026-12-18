<template>
  <header class="flex items-start justify-between gap-4 px-5 py-4">
    <div class="min-w-0">
      <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
        <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t(prefix + '.title') }}</h2>
        <router-link v-if="to" :to="to" class="text-xs text-primary-600 hover:underline dark:text-primary-400">
          {{ t(prefix + '.configureLink') }} →
        </router-link>
      </div>
      <p class="mt-1 text-sm leading-6 text-gray-500 dark:text-dark-300">{{ t(prefix + '.description') }}</p>
    </div>
    <Toggle v-model="enabled" :aria-label="t(prefix + '.enabled')" :title="t(prefix + '.enabledHint')" />
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'

const { t } = useI18n()
const enabled = defineModel<boolean>({ required: true })
const props = defineProps<{
  feature: 'channelMonitor' | 'availableChannels' | 'modelPlaza' | 'pluginManagement' | 'riskControl' | 'affiliate'
  to?: string
}>()
const prefix = computed(() => 'admin.settings.features.' + props.feature)
</script>
