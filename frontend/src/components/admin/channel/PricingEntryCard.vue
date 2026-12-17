<template>
  <div
    class="overflow-hidden rounded-lg border border-gray-200 bg-gray-50 dark:border-dark-600 dark:bg-dark-800"
    data-testid="pricing-entry-card"
  >
    <div class="flex items-start gap-2 p-3">
      <button
        type="button"
        class="flex min-w-0 flex-1 items-start gap-2 rounded text-left focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/40"
        :aria-expanded="!collapsed"
        data-testid="pricing-entry-toggle"
        @click="collapsed = !collapsed"
      >
        <Icon
          :name="collapsed ? 'chevronRight' : 'chevronDown'"
          size="sm"
          :stroke-width="2"
          class="mt-0.5 flex-shrink-0 text-gray-400"
        />

        <div class="min-w-0 flex-1">
          <div class="flex min-w-0 flex-wrap items-center gap-1.5">
            <template v-if="entry.models.length > 0">
              <span
                v-for="model in entry.models.slice(0, 2)"
                :key="model"
                class="inline-flex max-w-[13rem] truncate rounded px-1.5 py-0.5 text-xs"
                :class="getPlatformTagClass(props.platform || '')"
                :title="model"
              >
                {{ model }}
              </span>
              <span
                v-if="entry.models.length > 2"
                class="whitespace-nowrap rounded bg-gray-200 px-1.5 py-0.5 text-xs text-gray-600 dark:bg-dark-700 dark:text-gray-300"
              >
                +{{ entry.models.length - 2 }}
              </span>
            </template>
            <span v-else class="text-xs italic text-gray-400">
              {{ t('admin.channels.form.noModels') }}
            </span>

            <span
              class="flex-shrink-0 rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
            >
              {{ billingModeLabel }}
            </span>
          </div>

          <div class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-gray-500 dark:text-gray-400">
            <span
              v-for="(item, index) in summaryPriceItems"
              :key="index"
              class="whitespace-nowrap"
            >
              <span v-if="item.label" class="text-gray-400">{{ item.label }}</span>
              <span
                class="font-medium text-gray-700 dark:text-gray-200"
                :class="{ 'ml-1': item.label }"
              >
                {{ item.value }}
              </span>
            </span>
            <span v-if="summaryPriceUnit" class="text-gray-400">{{ summaryPriceUnit }}</span>
          </div>

          <div v-if="ruleBadges.length > 0" class="mt-1.5 flex flex-wrap gap-1">
            <span
              v-for="badge in ruleBadges"
              :key="badge"
              class="rounded border border-gray-200 bg-white px-1.5 py-0.5 text-[11px] text-gray-500 dark:border-dark-500 dark:bg-dark-700 dark:text-gray-300"
            >
              {{ badge }}
            </span>
          </div>
        </div>
      </button>

      <button
        type="button"
        class="flex-shrink-0 rounded p-1 text-gray-400 hover:text-red-500"
        :aria-label="t('common.delete')"
        data-testid="remove-pricing-entry"
        @click="emit('remove')"
      >
        <Icon name="trash" size="sm" />
      </button>
    </div>

    <div
      class="collapsible-content"
      :class="{ 'collapsible-content--collapsed': collapsed }"
      :aria-hidden="collapsed"
      :inert="collapsed"
    >
      <div class="collapsible-inner">
        <div class="border-t border-gray-200 px-3 pb-3 pt-3 dark:border-dark-600">
          <div class="flex flex-col gap-3 sm:flex-row sm:items-start">
            <div class="min-w-0 flex-1">
              <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
                {{ t('admin.channels.form.models') }} <span class="text-red-500">*</span>
              </label>
              <ModelTagInput
                :models="entry.models"
                :platform="props.platform"
                :placeholder="t('admin.channels.form.modelsPlaceholder')"
                class="mt-1"
                @update:models="onModelsUpdate($event)"
              />
            </div>
            <div class="w-full sm:w-40">
              <label class="text-xs font-medium text-gray-500 dark:text-gray-400">
                {{ t('admin.channels.form.billingMode') }}
              </label>
              <Select
                :modelValue="entry.billing_mode"
                :options="billingModeOptions"
                class="mt-1"
                @update:modelValue="emit('update', {
                  ...entry,
                  billing_mode: $event as BillingMode,
                  intervals: [],
                  time_pricing: { ...entry.time_pricing, periods: [] },
                })"
              />
            </div>
          </div>

          <div
            v-if="pricingHint || canFillModelDefaultPrice"
            class="mt-2 flex flex-wrap items-center justify-between gap-2"
          >
            <p v-if="pricingHint" class="min-w-0 flex-1 text-xs text-gray-400">
              {{ pricingHint }}
            </p>
            <button
              v-if="canFillModelDefaultPrice"
              type="button"
              class="rounded-md border border-primary-200 px-2.5 py-1 text-xs font-medium text-primary-600 transition-colors hover:bg-primary-50 disabled:cursor-not-allowed disabled:opacity-50 dark:border-primary-700 dark:text-primary-300 dark:hover:bg-primary-900/20"
              :disabled="defaultPricingLoading"
              data-testid="apply-model-default-pricing"
              @click="applyModelDefaultPricing"
            >
              {{
                defaultPricingLoading
                  ? t('admin.channels.form.defaultPricingLoading')
                  : hasTokenPriceOverride
                    ? t('admin.channels.form.restoreModelDefaultPrice')
                    : t('admin.channels.form.fillModelDefaultPrice')
              }}
            </button>
          </div>
          <p
            v-if="defaultPricingFeedbackText"
            :role="defaultPricingFeedback === 'error' ? 'alert' : 'status'"
            class="mt-1 text-xs"
            :class="defaultPricingFeedback === 'applied' ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-500'"
          >
            {{ defaultPricingFeedbackText }}
          </p>

          <div class="mt-3 rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-600 dark:bg-dark-800/60">
            <div class="flex items-center justify-between gap-2">
              <h4 class="text-xs font-semibold text-gray-700 dark:text-gray-200">
                {{ t('admin.channels.form.basePrices') }}
              </h4>
              <span v-if="entry.billing_mode === 'token'" class="text-xs text-gray-400">$/MTok</span>
            </div>

            <div
              v-if="entry.billing_mode === 'token'"
              class="mt-2 grid grid-cols-1 gap-3 sm:grid-cols-3"
            >
              <label
                v-for="field in basicPriceFields"
                :key="field.key"
                class="block min-w-0"
              >
                <span class="text-xs text-gray-400">{{ field.label }}</span>
                <input
                  :value="entry[field.key]"
                  type="number"
                  step="any"
                  min="0"
                  class="input mt-1 text-sm"
                  :placeholder="t('admin.channels.form.pricePlaceholder')"
                  :data-price-field="field.key"
                  @input="emitField(field.key, ($event.target as HTMLInputElement).value)"
                />
              </label>
            </div>

            <div v-else class="mt-2 max-w-xs">
              <label class="block">
                <span class="text-xs text-gray-400">{{ defaultPriceLabel }}</span>
                <input
                  :value="entry.per_request_price"
                  type="number"
                  step="any"
                  min="0"
                  class="input mt-1 text-sm"
                  :placeholder="t('admin.channels.form.pricePlaceholder')"
                  data-price-field="per_request_price"
                  @input="emitField('per_request_price', ($event.target as HTMLInputElement).value)"
                />
              </label>
            </div>
          </div>

          <div
            v-if="entry.billing_mode === 'token'"
            class="mt-2 rounded-lg border border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-800/60"
          >
            <button
              type="button"
              class="flex w-full items-center gap-2 px-3 py-2 text-left"
              :aria-expanded="sectionOpen.morePrices"
              data-testid="pricing-more-prices-toggle"
              @click="toggleSection('morePrices')"
            >
              <Icon
                :name="sectionOpen.morePrices ? 'chevronDown' : 'chevronRight'"
                size="sm"
                class="flex-shrink-0 text-gray-400"
              />
              <span class="flex-1 text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('admin.channels.form.morePrices') }}
              </span>
              <span class="text-[11px] text-gray-400">
                {{
                  configuredMorePriceCount > 0
                    ? t('admin.channels.form.configuredCount', { count: configuredMorePriceCount })
                    : t('admin.channels.form.notConfigured')
                }}
              </span>
            </button>
            <div
              v-if="sectionOpen.morePrices"
              class="border-t border-gray-200 p-3 dark:border-dark-600"
              data-testid="pricing-more-prices"
            >
              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <label
                  v-for="field in extraPriceFields"
                  :key="field.key"
                  class="block min-w-0"
                >
                  <span class="text-xs text-gray-400" :title="field.title">{{ field.label }}</span>
                  <input
                    :value="entry[field.key]"
                    type="number"
                    step="any"
                    min="0"
                    class="input mt-1 text-sm"
                    :placeholder="t('admin.channels.form.pricePlaceholder')"
                    :data-price-field="field.key"
                    @input="emitField(field.key, ($event.target as HTMLInputElement).value)"
                  />
                </label>
              </div>
            </div>
          </div>

          <div class="mt-4">
            <div class="flex items-center justify-between gap-2">
              <h4 class="text-xs font-semibold text-gray-700 dark:text-gray-200">
                {{ t('admin.channels.form.advancedPricing') }}
              </h4>
              <span class="text-[11px] text-gray-400">{{ t('admin.channels.form.advancedPricingHint') }}</span>
            </div>

            <div class="mt-2 space-y-2">
              <div
                v-if="showMultipliers"
                class="rounded-lg border border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-800/60"
              >
                <button
                  type="button"
                  class="flex w-full items-center gap-2 px-3 py-2 text-left"
                  :aria-expanded="sectionOpen.multipliers"
                  data-testid="pricing-multipliers-toggle"
                  @click="toggleSection('multipliers')"
                >
                  <Icon
                    :name="sectionOpen.multipliers ? 'chevronDown' : 'chevronRight'"
                    size="sm"
                    class="flex-shrink-0 text-gray-400"
                  />
                  <span class="flex-1 text-xs font-medium text-gray-600 dark:text-gray-300">
                    {{ t('admin.channels.form.requestMultipliers') }}
                  </span>
                  <span class="text-[11px] text-gray-400">
                    {{
                      multiplierCount > 0
                        ? t('admin.channels.form.configuredCount', { count: multiplierCount })
                        : t('admin.channels.form.notConfigured')
                    }}
                  </span>
                </button>
                <div
                  v-if="sectionOpen.multipliers"
                  class="border-t border-gray-200 p-3 dark:border-dark-600"
                  data-testid="pricing-multipliers-section"
                >
                  <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    <label class="block min-w-0">
                      <span class="text-xs text-gray-400">{{ t('admin.channels.form.fastMultiplier') }}</span>
                      <input
                        :value="entry.fast_multiplier"
                        type="number"
                        step="any"
                        min="0.000001"
                        class="input mt-1 text-sm"
                        :placeholder="t('admin.channels.form.multiplierPlaceholder')"
                        data-price-field="fast_multiplier"
                        @input="emitField('fast_multiplier', ($event.target as HTMLInputElement).value)"
                      />
                    </label>
                    <label class="block min-w-0">
                      <span class="text-xs text-gray-400">{{ t('admin.channels.form.flexMultiplier') }}</span>
                      <input
                        :value="entry.flex_multiplier"
                        type="number"
                        step="any"
                        min="0.000001"
                        class="input mt-1 text-sm"
                        :placeholder="t('admin.channels.form.multiplierPlaceholder')"
                        data-price-field="flex_multiplier"
                        @input="emitField('flex_multiplier', ($event.target as HTMLInputElement).value)"
                      />
                    </label>
                    <label v-if="props.platform === 'openai'" class="block min-w-0">
                      <span class="text-xs text-gray-400">{{ t('admin.channels.form.ultrafastMultiplier') }}</span>
                      <input
                        :value="entry.ultrafast_multiplier"
                        type="number"
                        step="any"
                        min="0.000001"
                        class="input mt-1 text-sm"
                        :placeholder="t('admin.channels.form.multiplierPlaceholder')"
                        data-price-field="ultrafast_multiplier"
                        @input="emitField('ultrafast_multiplier', ($event.target as HTMLInputElement).value)"
                      />
                    </label>
                  </div>
                </div>
              </div>

              <div
                v-if="showIntervals"
                class="rounded-lg border border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-800/60"
              >
                <button
                  type="button"
                  class="flex w-full items-center gap-2 px-3 py-2 text-left"
                  :aria-expanded="sectionOpen.intervals"
                  data-testid="pricing-intervals-toggle"
                  @click="toggleSection('intervals')"
                >
                  <Icon
                    :name="sectionOpen.intervals ? 'chevronDown' : 'chevronRight'"
                    size="sm"
                    class="flex-shrink-0 text-gray-400"
                  />
                  <span class="flex-1 text-xs font-medium text-gray-600 dark:text-gray-300">
                    {{ intervalSectionLabel }}
                    <span
                      v-if="entry.billing_mode === 'token'"
                      class="ml-1 font-normal text-gray-400"
                    >
                      (min, max]
                    </span>
                  </span>
                  <span class="text-[11px] text-gray-400">
                    {{
                      intervalsCount > 0
                        ? t('admin.channels.form.configuredCount', { count: intervalsCount })
                        : t('admin.channels.form.notConfigured')
                    }}
                  </span>
                </button>
                <div
                  v-if="sectionOpen.intervals"
                  class="border-t border-gray-200 p-3 dark:border-dark-600"
                  data-testid="pricing-intervals-section"
                >
                  <div class="mb-2 flex justify-end">
                    <button
                      type="button"
                      class="text-xs text-primary-600 hover:text-primary-700"
                      @click="addInterval"
                    >
                      + {{ addIntervalLabel }}
                    </button>
                  </div>
                  <div v-if="entry.intervals && entry.intervals.length > 0" class="space-y-2">
                    <IntervalRow
                      v-for="(iv, idx) in entry.intervals"
                      :key="idx"
                      :interval="iv"
                      :platform="props.platform"
                      :mode="entry.billing_mode"
                      :enable-multipliers="showMultipliers"
                      @update="updateInterval(idx, $event)"
                      @remove="removeInterval(idx)"
                    />
                  </div>
                  <div
                    v-else
                    class="rounded border border-dashed border-gray-300 p-3 text-center text-xs text-gray-400 dark:border-dark-500"
                  >
                    {{ t('admin.channels.form.noTiersConfigured') }}
                  </div>
                </div>
              </div>

              <div
                v-if="showTimePricing"
                class="rounded-lg border border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-800/60"
              >
                <button
                  type="button"
                  class="flex w-full items-center gap-2 px-3 py-2 text-left"
                  :aria-expanded="sectionOpen.timePricing"
                  data-testid="pricing-time-toggle"
                  @click="toggleSection('timePricing')"
                >
                  <Icon
                    :name="sectionOpen.timePricing ? 'chevronDown' : 'chevronRight'"
                    size="sm"
                    class="flex-shrink-0 text-gray-400"
                  />
                  <span class="flex-1 text-xs font-medium text-gray-600 dark:text-gray-300">
                    {{ t('admin.channels.form.timePricing') }}
                  </span>
                  <span class="text-[11px] text-gray-400">
                    {{
                      timePeriodCount > 0
                        ? t('admin.channels.form.configuredCount', { count: timePeriodCount })
                        : t('admin.channels.form.notConfigured')
                    }}
                  </span>
                </button>
                <div
                  v-if="sectionOpen.timePricing"
                  class="border-t border-gray-200 p-3 dark:border-dark-600"
                  data-testid="pricing-time-section"
                >
                  <TimePricingSection
                    :model-value="entry.time_pricing"
                    embedded
                    @update:model-value="emit('update', { ...entry, time_pricing: $event })"
                  />
                </div>
              </div>

              <div class="rounded-lg border border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-800/60">
                <button
                  type="button"
                  class="flex w-full items-center gap-2 px-3 py-2 text-left"
                  :aria-expanded="sectionOpen.reasoning"
                  data-testid="pricing-reasoning-toggle"
                  @click="toggleSection('reasoning')"
                >
                  <Icon
                    :name="sectionOpen.reasoning ? 'chevronDown' : 'chevronRight'"
                    size="sm"
                    class="flex-shrink-0 text-gray-400"
                  />
                  <span class="flex-1 text-xs font-medium text-gray-600 dark:text-gray-300">
                    {{ t('admin.channels.form.reasoningEffortSection') }}
                  </span>
                  <span class="text-[11px] text-gray-400">
                    {{
                      reasoningCount > 0
                        ? t('admin.channels.form.configuredCount', { count: reasoningCount })
                        : t('admin.channels.form.notConfigured')
                    }}
                  </span>
                </button>
                <div
                  v-if="sectionOpen.reasoning"
                  class="border-t border-gray-200 p-3 dark:border-dark-600"
                  data-testid="reasoning-effort-multipliers"
                >
                  <div class="flex items-center justify-between gap-2">
                    <p class="text-xs text-gray-400">{{ t('admin.channels.form.reasoningEffortMultipliersHint') }}</p>
                    <button
                      v-if="reasoningCount"
                      type="button"
                      class="flex-shrink-0 text-xs text-gray-500 hover:text-red-500"
                      @click="emit('update', { ...entry, reasoning_effort_multipliers: null })"
                    >
                      {{ t('admin.channels.form.clearReasoningEffortMultipliers') }}
                    </button>
                  </div>
                  <div class="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-4 lg:grid-cols-7">
                    <label
                      v-for="effort in REASONING_EFFORT_LEVELS"
                      :key="effort"
                      class="text-xs text-gray-500 dark:text-gray-400"
                    >
                      {{ effort }}
                      <input
                        :value="entry.reasoning_effort_multipliers?.[effort]"
                        :aria-label="t('admin.channels.form.reasoningEffortMultiplierLabel', { effort })"
                        :aria-invalid="!isValidPositiveMultiplier(entry.reasoning_effort_multipliers?.[effort])"
                        :data-reasoning-effort="effort"
                        type="number"
                        step="any"
                        min="0"
                        class="input mt-0.5 text-sm"
                        :placeholder="t('admin.channels.form.reasoningEffortMultiplierDefault')"
                        @input="updateReasoningEffortMultiplier(effort, ($event.target as HTMLInputElement).value)"
                      />
                    </label>
                  </div>
                  <p
                    v-if="reasoningEffortMultiplierError"
                    role="alert"
                    class="mt-1 text-xs text-red-500"
                  >
                    {{ reasoningEffortMultiplierError }}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import IntervalRow from './IntervalRow.vue'
import ModelTagInput from './ModelTagInput.vue'
import TimePricingSection from './TimePricingSection.vue'
import type { PricingFormEntry, IntervalFormEntry } from './types'
import {
  perTokenToMTok,
  getPlatformTagClass,
  isValidPositiveMultiplier,
  validateReasoningEffortMultipliers,
} from './types'
import { REASONING_EFFORT_LEVELS, type ReasoningEffortLevel } from '@/constants/channel'
import type { BillingMode } from '@/api/admin/channels'
import channelsAPI, { type ModelDefaultPricing } from '@/api/admin/channels'

type PricingSection = 'morePrices' | 'multipliers' | 'intervals' | 'timePricing' | 'reasoning'
type PricingPriceField =
  | 'input_price'
  | 'output_price'
  | 'cache_read_price'
  | 'cache_write_price'
  | 'cache_write_1h_price'
  | 'cache_write_12h_price'
  | 'image_input_price'
  | 'image_output_price'
  | 'per_request_price'
type DefaultPricingFeedback = 'applied' | 'notFound' | 'error' | null

interface PriceFieldDefinition {
  key: PricingPriceField
  label: string
  title?: string
}

const TOKEN_PRICE_FIELDS: PricingPriceField[] = [
  'input_price',
  'output_price',
  'cache_read_price',
  'cache_write_price',
  'cache_write_1h_price',
  'cache_write_12h_price',
  'image_input_price',
  'image_output_price',
]

const { t } = useI18n()

const props = withDefaults(defineProps<{
  entry: PricingFormEntry
  platform?: string
  hideTokenIntervals?: boolean
  enableTimePricing?: boolean
  enableTierMultipliers?: boolean
}>(), {
  hideTokenIntervals: false,
  enableTimePricing: false,
  enableTierMultipliers: false,
})

const emit = defineEmits<{
  update: [entry: PricingFormEntry]
  remove: []
}>()

const collapsed = ref(props.entry.models.length > 0)
const sectionOpen = ref<Record<PricingSection, boolean>>({
  morePrices: false,
  multipliers: false,
  intervals: false,
  timePricing: false,
  reasoning: false,
})
const defaultPricingLoading = ref(false)
const defaultPricingFeedback = ref<DefaultPricingFeedback>(null)
let defaultPricingRequestId = 0

const billingModeOptions = computed(() => [
  { value: 'token', label: t('admin.channels.billingMode.token') },
  { value: 'per_request', label: t('admin.channels.billingMode.perRequest') },
  { value: 'image', label: t('admin.channels.billingMode.image') },
  { value: 'video', label: t('admin.channels.billingMode.video') },
])

const billingModeLabel = computed(() => {
  const option = billingModeOptions.value.find(item => item.value === props.entry.billing_mode)
  return option ? option.label : props.entry.billing_mode
})

const basicPriceFields = computed<PriceFieldDefinition[]>(() => [
  { key: 'input_price', label: t('admin.channels.form.inputPrice') },
  { key: 'output_price', label: t('admin.channels.form.outputPrice') },
  { key: 'cache_read_price', label: t('admin.channels.form.cacheReadPrice') },
])

const extraPriceFields = computed<PriceFieldDefinition[]>(() => {
  if (props.platform === 'openai') {
    return [
      { key: 'cache_write_price', label: t('admin.channels.form.cacheWrite30mPrice') },
      {
        key: 'cache_write_12h_price',
        label: t('admin.channels.form.cacheWrite12hPrice'),
        title: t('admin.channels.form.cacheWrite12hHint'),
      },
      { key: 'image_input_price', label: t('admin.channels.form.imageInputPrice') },
      { key: 'image_output_price', label: t('admin.channels.form.imageTokenPrice') },
    ]
  }
  return [
    { key: 'cache_write_price', label: t('admin.channels.form.cacheWrite5mPrice') },
    { key: 'cache_write_1h_price', label: t('admin.channels.form.cacheWrite1hPrice') },
    { key: 'image_input_price', label: t('admin.channels.form.imageInputPrice') },
    { key: 'image_output_price', label: t('admin.channels.form.imageTokenPrice') },
  ]
})

const configuredMorePriceCount = computed(() =>
  extraPriceFields.value.filter(field => hasValue(props.entry[field.key])).length
)

const summaryPriceItems = computed<{ label: string; value: string }[]>(() => {
  const entry = props.entry
  if (entry.billing_mode === 'token') {
    const hasAnyBasePrice = hasValue(entry.input_price) ||
      hasValue(entry.output_price) ||
      hasValue(entry.cache_read_price)
    if (!hasAnyBasePrice) {
      return [{ label: '', value: t('admin.channels.form.usingModelDefaultPrice') }]
    }
    const items = [
      {
        label: t('admin.channels.form.inputPrice'),
        value: hasValue(entry.input_price)
          ? formatPrice(entry.input_price)
          : t('admin.channels.form.defaultPriceShort'),
      },
      {
        label: t('admin.channels.form.outputPrice'),
        value: hasValue(entry.output_price)
          ? formatPrice(entry.output_price)
          : t('admin.channels.form.defaultPriceShort'),
      },
    ]
    if (hasValue(entry.cache_read_price)) {
      items.push({
        label: t('admin.channels.form.cacheReadPrice'),
        value: formatPrice(entry.cache_read_price),
      })
    }
    return items
  }
  if (entry.billing_mode === 'per_request') {
    return [{
      label: t('admin.channels.form.perRequestPrice'),
      value: formatUnitPrice(
        entry.per_request_price,
        t('admin.channels.form.perRequestUnit')
      ),
    }]
  }
  if (entry.billing_mode === 'image') {
    return [{
      label: t('admin.channels.form.imagePrice'),
      value: formatUnitPrice(
        entry.per_request_price,
        t('admin.channels.form.imageUnit')
      ),
    }]
  }
  if (entry.billing_mode === 'video') {
    return [{
      label: t('admin.channels.form.videoPrice'),
      value: formatUnitPrice(
        entry.per_request_price,
        t('admin.channels.form.videoUnit')
      ),
    }]
  }
  return []
})

const summaryPriceUnit = computed(() => {
  const entry = props.entry
  return entry.billing_mode === 'token' &&
    (
      hasValue(entry.input_price) ||
      hasValue(entry.output_price) ||
      hasValue(entry.cache_read_price)
    )
    ? '$/MTok'
    : ''
})

const defaultPriceLabel = computed(() => {
  if (props.entry.billing_mode === 'video') return t('admin.channels.form.defaultVideoPrice')
  if (props.entry.billing_mode === 'image') return t('admin.channels.form.defaultImagePrice')
  return t('admin.channels.form.defaultPerRequestPrice')
})

const showMultipliers = computed(() =>
  props.entry.billing_mode === 'token' && props.enableTierMultipliers
)

const showIntervals = computed(() =>
  props.entry.billing_mode === 'token' ? !props.hideTokenIntervals : true
)

const showTimePricing = computed(() =>
  props.entry.billing_mode === 'token' && props.enableTimePricing
)

const multiplierCount = computed(() => {
  if (!showMultipliers.value) return 0
  const values = [props.entry.fast_multiplier, props.entry.flex_multiplier]
  if (props.platform === 'openai') values.push(props.entry.ultrafast_multiplier)
  return values.filter(hasValue).length
})

const intervalsCount = computed(() => props.entry.intervals?.length ?? 0)
const timePeriodCount = computed(() => props.entry.time_pricing?.periods?.length ?? 0)
const reasoningCount = computed(() =>
  Object.values(props.entry.reasoning_effort_multipliers || {})
    .filter(hasValue)
    .length
)

const intervalSectionLabel = computed(() => {
  if (props.entry.billing_mode === 'per_request') return t('admin.channels.form.requestTiers')
  if (props.entry.billing_mode === 'image') return t('admin.channels.form.imageTiers')
  if (props.entry.billing_mode === 'video') return t('admin.channels.form.videoTiers')
  return t('admin.channels.form.intervals')
})

const addIntervalLabel = computed(() =>
  props.entry.billing_mode === 'token'
    ? t('admin.channels.form.addInterval')
    : t('admin.channels.form.addTier')
)

const ruleBadges = computed(() => {
  const badges: string[] = []
  if (props.entry.billing_mode === 'token' && configuredMorePriceCount.value > 0) {
    badges.push(t('admin.channels.form.summaryMorePrices', { count: configuredMorePriceCount.value }))
  }
  if (multiplierCount.value > 0) {
    badges.push(t('admin.channels.form.summaryMultipliers', { count: multiplierCount.value }))
  }
  if (showIntervals.value && intervalsCount.value > 0) {
    badges.push(t(
      props.entry.billing_mode === 'token'
        ? 'admin.channels.form.summaryIntervals'
        : 'admin.channels.form.summaryTiers',
      { count: intervalsCount.value }
    ))
  }
  if (showTimePricing.value && timePeriodCount.value > 0) {
    badges.push(t('admin.channels.form.summaryTimePricing', { count: timePeriodCount.value }))
  }
  if (reasoningCount.value > 0) {
    badges.push(t('admin.channels.form.summaryReasoning', { count: reasoningCount.value }))
  }
  return badges
})

const pricingHint = computed(() => {
  if (props.entry.models.length === 0) return ''
  if (props.entry.models.length > 1) {
    return t('admin.channels.form.sharedModelsHint', { count: props.entry.models.length })
  }
  if (props.entry.billing_mode === 'token') {
    return t('admin.channels.form.modelDefaultPricingHint')
  }
  return ''
})

const canFillModelDefaultPrice = computed(() =>
  props.entry.billing_mode === 'token' && props.entry.models.length === 1
)

const hasTokenPriceOverride = computed(() => hasTokenPrice(props.entry))

const defaultPricingFeedbackText = computed(() => {
  if (defaultPricingFeedback.value === 'applied') return t('admin.channels.form.defaultPricingApplied')
  if (defaultPricingFeedback.value === 'notFound') return t('admin.channels.form.defaultPricingNotFound')
  if (defaultPricingFeedback.value === 'error') return t('admin.channels.form.defaultPricingLoadFailed')
  return ''
})

const reasoningEffortMultiplierError = computed(() =>
  validateReasoningEffortMultipliers(props.entry.reasoning_effort_multipliers, t)
)

watch(
  () => [props.entry.models.join('\n'), props.entry.billing_mode],
  () => {
    defaultPricingRequestId += 1
    defaultPricingLoading.value = false
    defaultPricingFeedback.value = null
  }
)

function hasValue(value: number | string | null | undefined): boolean {
  return value !== null && value !== undefined && String(value).trim() !== ''
}

function formatPrice(value: number | string | null | undefined): string {
  if (!hasValue(value)) return ''
  const numeric = Number(value)
  if (!Number.isFinite(numeric)) return String(value)
  return `$${numeric.toLocaleString('en-US', {
    maximumFractionDigits: 8,
    useGrouping: false,
  })}`
}

function formatUnitPrice(value: number | string | null | undefined, unit: string): string {
  if (!hasValue(value)) return t('admin.channels.form.notConfigured')
  return `${formatPrice(value)} / ${unit}`
}

function hasTokenPrice(entry: PricingFormEntry): boolean {
  return TOKEN_PRICE_FIELDS.some(field => hasValue(entry[field]))
}

function withDefaultPricing(
  entry: PricingFormEntry,
  result: ModelDefaultPricing
): PricingFormEntry {
  return {
    ...entry,
    input_price: perTokenToMTok(result.input_price ?? null),
    output_price: perTokenToMTok(result.output_price ?? null),
    cache_write_price: perTokenToMTok(result.cache_write_price ?? null),
    cache_write_1h_price: perTokenToMTok(result.cache_write_1h_price ?? null),
    cache_write_12h_price: perTokenToMTok(result.cache_write_12h_price ?? null),
    cache_read_price: perTokenToMTok(result.cache_read_price ?? null),
    image_input_price: perTokenToMTok(result.image_input_price ?? null),
    image_output_price: perTokenToMTok(result.image_output_price ?? null),
    reasoning_effort_multipliers: entry.reasoning_effort_multipliers ??
      result.reasoning_effort_multipliers ??
      null,
  }
}

async function applyModelDefaultPricing() {
  if (!canFillModelDefaultPrice.value) return
  const model = props.entry.models[0]
  const requestId = ++defaultPricingRequestId
  defaultPricingLoading.value = true
  defaultPricingFeedback.value = null
  try {
    const result = await channelsAPI.getModelDefaultPricing(model)
    if (requestId !== defaultPricingRequestId) return
    if (!result.found) {
      defaultPricingFeedback.value = 'notFound'
      return
    }
    emit('update', withDefaultPricing(props.entry, result))
    defaultPricingFeedback.value = 'applied'
  } catch {
    if (requestId === defaultPricingRequestId) {
      defaultPricingFeedback.value = 'error'
    }
  } finally {
    if (requestId === defaultPricingRequestId) {
      defaultPricingLoading.value = false
    }
  }
}

function toggleSection(section: PricingSection) {
  sectionOpen.value[section] = !sectionOpen.value[section]
}

function updateReasoningEffortMultiplier(effort: ReasoningEffortLevel, value: string) {
  const multipliers = { ...props.entry.reasoning_effort_multipliers }
  if (value === '') delete multipliers[effort]
  else multipliers[effort] = value
  emit('update', {
    ...props.entry,
    reasoning_effort_multipliers: Object.keys(multipliers).length ? multipliers : null,
  })
}

function emitField(field: keyof PricingFormEntry, value: string) {
  emit('update', { ...props.entry, [field]: value === '' ? null : value })
}

function addInterval() {
  const intervals = [...(props.entry.intervals || [])]
  intervals.push({
    min_tokens: 0, max_tokens: null, tier_label: '',
    input_price: null, output_price: null, cache_write_price: null,
    cache_write_1h_price: null,
    cache_write_12h_price: null,
    cache_read_price: null, per_request_price: null,
    input_multiplier: null, output_multiplier: null,
    cache_write_multiplier: null, cache_read_multiplier: null,
    sort_order: intervals.length,
  })
  emit('update', { ...props.entry, intervals })
}

function updateInterval(idx: number, updated: IntervalFormEntry) {
  const intervals = [...(props.entry.intervals || [])]
  intervals[idx] = updated
  emit('update', { ...props.entry, intervals })
}

function removeInterval(idx: number) {
  const intervals = [...(props.entry.intervals || [])]
  intervals.splice(idx, 1)
  emit('update', { ...props.entry, intervals })
}

async function onModelsUpdate(newModels: string[]) {
  const oldModels = props.entry.models
  emit('update', { ...props.entry, models: newModels })

  const addedModels = newModels.filter(model => !oldModels.includes(model))
  if (oldModels.length !== 0 || addedModels.length !== 1) return
  if (hasTokenPrice(props.entry)) return

  try {
    const result = await channelsAPI.getModelDefaultPricing(addedModels[0])
    if (!result.found) return
    if (hasTokenPrice(props.entry)) return
    emit('update', withDefaultPricing({ ...props.entry, models: newModels }, result))
  } catch {
    // 查询失败不影响用户继续编辑
  }
}
</script>

<style scoped>
.collapsible-content {
  display: grid;
  grid-template-rows: 1fr;
  transition: grid-template-rows 0.25s ease;
}

.collapsible-content--collapsed {
  grid-template-rows: 0fr;
}

.collapsible-inner {
  overflow: hidden;
}
</style>
