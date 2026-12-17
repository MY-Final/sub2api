<template>
  <div class="space-y-2">
    <div class="flex flex-wrap items-center gap-2" role="group" :aria-label="t('keys.colorLabel')">
      <button
        type="button"
        class="flex h-8 w-8 items-center justify-center rounded-full border transition-colors"
        :class="
          modelValue === ''
            ? 'border-primary-500 bg-primary-50 text-primary-600 dark:bg-primary-500/10 dark:text-primary-400'
            : 'border-gray-200 text-gray-400 hover:border-gray-300 dark:border-dark-600 dark:hover:border-dark-500'
        "
        :aria-label="t('keys.colors.none')"
        :aria-pressed="modelValue === ''"
        :title="t('keys.colors.none')"
        data-test="key-color-none"
        @click="$emit('update:modelValue', '')"
      >
        <Icon name="x" size="sm" />
      </button>
      <button
        v-for="color in API_KEY_COLORS"
        :key="color.value"
        type="button"
        class="flex h-8 w-8 items-center justify-center rounded-full border transition-colors"
        :class="
          modelValue === color.value
            ? 'border-primary-500 bg-primary-50 dark:bg-primary-500/10'
            : 'border-gray-200 hover:border-gray-300 dark:border-dark-600 dark:hover:border-dark-500'
        "
        :aria-label="t(`keys.colors.${color.value}`)"
        :aria-pressed="modelValue === color.value"
        :title="t(`keys.colors.${color.value}`)"
        :data-test="`key-color-${color.value}`"
        @click="$emit('update:modelValue', color.value)"
      >
        <span class="h-4 w-4 rounded-full" :style="{ backgroundColor: color.hex }" aria-hidden="true" />
      </button>
      <label
        class="flex h-8 cursor-pointer items-center gap-2 rounded-lg border border-gray-200 px-2.5 text-xs text-gray-600 transition-colors hover:border-gray-300 dark:border-dark-600 dark:text-gray-300 dark:hover:border-dark-500"
        :title="t('keys.colors.custom')"
      >
        <input
          type="color"
          class="h-5 w-6 cursor-pointer border-0 bg-transparent p-0"
          :aria-label="t('keys.colors.custom')"
          :value="customColor"
          data-test="key-color-custom"
          @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value.toLowerCase())"
        />
        <span>{{ modelValue.startsWith('#') ? modelValue.toUpperCase() : t('keys.colors.custom') }}</span>
      </label>
    </div>
    <p class="input-hint">{{ t('keys.colorHint') }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { API_KEY_COLORS, apiKeyColorHex } from '@/utils/apiKeyColors'

const props = defineProps<{
  modelValue: string
}>()

defineEmits<{
  (event: 'update:modelValue', value: string): void
}>()

const { t } = useI18n()

const customColor = computed(() => apiKeyColorHex(props.modelValue) ?? '#3b82f6')
</script>
