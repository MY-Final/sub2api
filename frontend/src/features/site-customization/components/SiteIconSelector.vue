<template>
  <div ref="rootRef" class="relative" data-testid="site-icon-selector">
    <div class="flex items-center gap-2">
      <button
        type="button"
        class="input flex min-w-0 flex-1 items-center justify-between gap-2 text-left text-sm"
        :disabled="disabled"
        :aria-expanded="open"
        data-testid="site-icon-selector-trigger"
        @click="toggleOpen"
      >
        <span class="flex min-w-0 items-center gap-2">
          <Icon
            v-if="selectedIconName"
            :name="selectedIconName"
            size="sm"
            class="flex-shrink-0 text-gray-500 dark:text-dark-300"
          />
          <span class="truncate">{{ selectedLabel }}</span>
        </span>
        <Icon name="chevronDown" size="sm" class="flex-shrink-0 text-gray-400" />
      </button>
      <button
        v-if="modelValue"
        type="button"
        class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700"
        :disabled="disabled"
        :title="t('siteCustomization.icons.clear')"
        data-testid="site-icon-clear"
        @click="clearSelection"
      >
        <Icon name="x" size="sm" />
      </button>
    </div>

    <div
      v-if="open"
      class="absolute left-0 right-0 z-30 mt-1 rounded-lg border border-gray-200 bg-white p-2 shadow-lg dark:border-dark-600 dark:bg-dark-800"
      data-testid="site-icon-panel"
    >
      <div class="relative mb-2">
        <Icon
          name="search"
          size="sm"
          class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-gray-400"
        />
        <input
          v-model="query"
          type="text"
          class="input py-1.5 pl-8 text-sm"
          :placeholder="t('siteCustomization.icons.searchPlaceholder')"
          data-testid="site-icon-search"
          @keydown.enter.prevent
        />
      </div>
      <div class="max-h-48 space-y-0.5 overflow-y-auto" role="listbox">
        <button
          v-for="option in filteredOptions"
          :key="option.name"
          type="button"
          class="flex w-full items-center justify-between gap-2 rounded-md px-2 py-1.5 text-left text-sm transition-colors"
          :class="
            option.name === modelValue
              ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300'
              : 'text-gray-700 hover:bg-gray-100 dark:text-dark-200 dark:hover:bg-dark-700'
          "
          role="option"
          :aria-selected="option.name === modelValue"
          :data-testid="`site-icon-option-${option.name}`"
          @click="selectOption(option.name)"
        >
          <span class="flex min-w-0 items-center gap-2">
            <Icon :name="option.name" size="sm" class="flex-shrink-0" />
            <span class="truncate">{{ resolveSiteIconLabel(option.name, t) }}</span>
          </span>
          <Icon
            v-if="option.name === modelValue"
            name="check"
            size="sm"
            class="flex-shrink-0 text-primary-500"
            :stroke-width="2"
          />
        </button>
        <p
          v-if="filteredOptions.length === 0"
          class="px-2 py-3 text-center text-xs text-gray-500 dark:text-dark-400"
        >
          {{ t('siteCustomization.icons.noResults') }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { isAllowedSiteIconName, type SiteIconName } from '@/types/site'
import {
  filterSiteIcons,
  resolveSiteIconLabel,
} from '@/features/site-customization/iconCatalog'

const props = withDefaults(
  defineProps<{
    modelValue: string
    disabled?: boolean
  }>(),
  {
    disabled: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useI18n()
const open = ref(false)
const query = ref('')
const rootRef = ref<HTMLElement | null>(null)

const filteredOptions = computed(() => filterSiteIcons(query.value, t))
const selectedIconName = computed<SiteIconName | null>(() =>
  isAllowedSiteIconName(props.modelValue) ? props.modelValue : null,
)
const selectedLabel = computed(() =>
  props.modelValue
    ? resolveSiteIconLabel(props.modelValue, t)
    : t('siteCustomization.icons.none'),
)

function toggleOpen() {
  if (props.disabled) {
    return
  }
  open.value = !open.value
  if (!open.value) {
    query.value = ''
  }
}

function selectOption(name: string) {
  emit('update:modelValue', name)
  open.value = false
  query.value = ''
}

function clearSelection() {
  emit('update:modelValue', '')
  query.value = ''
}

function handleDocumentClick(event: MouseEvent) {
  if (!open.value) {
    return
  }
  if (rootRef.value && !rootRef.value.contains(event.target as Node)) {
    open.value = false
    query.value = ''
  }
}

function handleDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && open.value) {
    open.value = false
    query.value = ''
  }
}

onMounted(() => {
  document.addEventListener('click', handleDocumentClick)
  document.addEventListener('keydown', handleDocumentKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocumentClick)
  document.removeEventListener('keydown', handleDocumentKeydown)
})
</script>
