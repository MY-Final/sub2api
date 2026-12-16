<template>
  <Teleport to="body">
    <div
      v-if="isVisible"
      role="toolbar"
      :aria-label="label"
      :data-test="dataTest"
      class="fixed bottom-6 left-1/2 z-50 w-max max-w-[calc(100vw-2rem)] -translate-x-1/2 transition-all delay-100 duration-300 ease-out hover:scale-105"
      @keydown.escape="emit('clear')"
    >
      <div
        class="flex flex-wrap items-center justify-center gap-2 rounded-xl border border-gray-200 bg-white/95 p-2 shadow-xl backdrop-blur dark:border-dark-600 dark:bg-dark-800/95"
      >
        <button
          v-if="count > 0"
          type="button"
          class="rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-700 dark:hover:text-dark-200"
          :title="`${clearLabel} (Esc)`"
          :aria-label="clearLabel"
          :data-test="clearDataTest"
          @click="emit('clear')"
        >
          <Icon name="x" size="sm" />
        </button>
        <span
          v-if="count > 0"
          class="h-5 w-px bg-gray-200 dark:bg-dark-600"
          aria-hidden="true"
        />
        <div v-if="count > 0" class="flex items-center gap-x-1.5 text-sm text-gray-700 dark:text-dark-200">
          <span class="min-w-8 rounded-lg bg-primary-600 px-2 py-0.5 text-center text-xs font-semibold text-white">
            {{ count }}
          </span>
          <span>{{ label }}</span>
        </div>
        <span
          v-if="count > 0 && $slots.default"
          class="h-5 w-px bg-gray-200 dark:bg-dark-600"
          aria-hidden="true"
        />
        <slot />
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(defineProps<{
  count: number
  label: string
  clearLabel: string
  visible?: boolean
  dataTest?: string
  clearDataTest?: string
}>(), {
  visible: undefined,
  dataTest: undefined,
  clearDataTest: undefined
})

const emit = defineEmits<{ clear: [] }>()

const isVisible = computed(() => props.visible ?? props.count > 0)
</script>
