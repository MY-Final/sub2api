<template>
  <section class="overflow-hidden rounded-2xl border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-800">
    <header class="flex flex-wrap items-start justify-between gap-3 px-5 py-4">
      <div class="flex min-w-0 items-start gap-2.5">
        <PlatformIcon :platform="group.platform as GroupPlatform" size="lg" :style="{ color: platformAccentColor(group.platform) }" />

        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-x-2 gap-y-1.5">
            <h2 class="text-[15px] font-semibold leading-6 text-gray-950 dark:text-white sm:text-base">
              {{ group.name }}
            </h2>
            <span class="rounded-md bg-teal-50 px-2 py-0.5 text-sm font-semibold tabular-nums text-teal-700 dark:bg-teal-500/10 dark:text-teal-300">
              {{ group.user_rate_multiplier ?? group.rate_multiplier }}×
            </span>

            <span class="text-sm text-gray-500 dark:text-dark-400">
              {{ t('modelPlaza.modelCount', group.models.length) }}
            </span>
            <span
              v-if="group.is_exclusive"
              class="inline-flex items-center gap-1 rounded-md bg-purple-50 px-1.5 py-0.5 text-[11px] font-medium leading-4 text-purple-600 ring-1 ring-inset ring-purple-500/15 dark:bg-purple-500/10 dark:text-purple-300"
            >
              <Icon name="shield" size="xs" class="h-3 w-3" />
              {{ t('modelPlaza.badges.exclusive') }}
            </span>
            <span
              v-if="group.subscription_type === 'subscription'"
              class="inline-flex items-center rounded-md bg-violet-50 px-1.5 py-0.5 text-[11px] font-medium leading-4 text-violet-600 ring-1 ring-inset ring-violet-500/15 dark:bg-violet-500/10 dark:text-violet-300"
            >
              {{ t('modelPlaza.badges.subscription') }}
            </span>
          </div>

          <p
            v-if="group.description"
            class="mt-1.5 max-w-3xl text-sm leading-relaxed text-gray-500 dark:text-dark-300"
          >
            {{ group.description }}
          </p>

          <div v-if="peakNote || longContextNote" class="mt-2.5 space-y-1.5">
            <p
              v-if="peakNote"
              class="flex items-start gap-1.5 text-xs leading-5 text-amber-600 dark:text-amber-400"
            >
              <Icon name="clock" size="xs" class="mt-0.5 h-3.5 w-3.5 shrink-0" />
              <span>{{ peakNote }}</span>
            </p>
            <p
              v-if="longContextNote"
              class="flex items-start gap-1.5 text-xs leading-5 text-gray-500 dark:text-dark-400"
            >
              <Icon name="infoCircle" size="xs" class="mt-0.5 h-3.5 w-3.5 shrink-0" />
              <span>{{ longContextNote }}</span>
            </p>
          </div>
        </div>
      </div>
      <span class="shrink-0 text-xs leading-6 text-gray-500 dark:text-dark-400">
        {{ t('modelPlaza.table.unitPerMillion') }}
      </span>
    </header>

    <div class="border-t border-gray-100 dark:border-dark-700">
      <PlazaModelPricingTable
        v-if="group.models.length > 0"
        :models="group.models"
        :platform="group.platform"
        :rate-multiplier="group.rate_multiplier"
        :user-rate-multiplier="group.user_rate_multiplier ?? null"
        :image-rate-independent="group.image_rate_independent"
        :image-rate-multiplier="group.image_rate_multiplier"
        :video-rate-independent="group.video_rate_independent"
        :video-rate-multiplier="group.video_rate_multiplier"
        :peak-window="peakWindow"
        :peak-rate-multiplier="group.peak_rate_multiplier"
      />
      <p v-else class="px-5 py-10 text-center text-sm text-gray-400 dark:text-dark-500">
        {{ t('modelPlaza.detail.noModels') }}
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import PlazaModelPricingTable from './PlazaModelPricingTable.vue'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import type { GroupPlatform } from '@/types'
import { platformAccentColor } from '@/utils/platformColors'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { useAppStore } from '@/stores/app'

const props = defineProps<{
  group: ModelPlazaGroup
}>()

const { t } = useI18n()
const appStore = useAppStore()

/** 高峰窗口描述(含倍率与服务器时区标注);分组未启用高峰为空串。 */
const peakWindow = computed(() => {
  if (!hasPeakRate(props.group)) return ''
  return formatPeakRateWindow(
    props.group,
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
})

const peakNote = computed(() => {
  if (!peakWindow.value) return ''
  return t('modelPlaza.detail.peakNote', {
    window: peakWindow.value,
    multiplier: props.group.peak_rate_multiplier
  })
})

/**
 * 分组关闭了长上下文阶梯、但组内有模型官方带阶梯时提示:实付列只展示基础档,
 * 官方阶梯仅供参考。字段缺失(旧后端)不提示。
 */
const longContextNote = computed(() => {
  if (props.group.long_context_pricing_enabled !== false) return ''
  const hasOfficialLadder = props.group.models.some(
    (m) => (m.official_pricing?.intervals?.length ?? 0) > 1
  )
  return hasOfficialLadder ? t('modelPlaza.detail.longContextDisabledNote') : ''
})
</script>
