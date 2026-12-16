<template>
  <div class="space-y-2">
    <div class="flex items-center justify-between gap-3">
      <label class="input-label" :for="inputId">截图</label>
      <span class="text-xs text-gray-500 dark:text-dark-400">
        {{ modelValue.length }} / {{ TICKET_LIMITS.maxScreenshots }}
      </span>
    </div>

    <div
      class="rounded-xl border border-dashed px-4 py-4 transition-colors"
      :class="[
        dragActive
          ? 'border-primary-500 bg-primary-50 dark:bg-primary-950/30'
          : 'border-gray-300 bg-gray-50/70 dark:border-dark-600 dark:bg-dark-900/40',
        disabled || modelValue.length >= TICKET_LIMITS.maxScreenshots
          ? 'cursor-not-allowed opacity-70'
          : 'cursor-pointer hover:border-primary-400 hover:bg-primary-50/50 dark:hover:bg-primary-950/20'
      ]"
      role="button"
      :tabindex="disabled ? -1 : 0"
      :aria-disabled="disabled"
      aria-label="添加或拖放截图"
      data-testid="ticket-screenshot-dropzone"
      @click="openPicker"
      @keydown.enter.prevent="openPicker"
      @keydown.space.prevent="openPicker"
      @dragenter.prevent="handleDragEnter"
      @dragover.prevent="handleDragEnter"
      @dragleave.prevent="dragActive = false"
      @drop.prevent.stop="handleDrop"
      @paste="handlePaste"
    >
      <input
        :id="inputId"
        ref="fileInputRef"
        class="hidden"
        type="file"
        accept="image/png,image/jpeg"
        multiple
        :disabled="disabled"
        @change="handleFileChange"
      />
      <div class="flex flex-wrap items-center justify-center gap-2 text-center text-sm text-gray-600 dark:text-dark-300">
        <span class="font-medium text-primary-600 dark:text-primary-400">选择截图</span>
        <span>，或拖放、粘贴 PNG/JPEG 图片</span>
      </div>
      <p class="mt-1.5 text-center text-xs text-gray-500 dark:text-dark-400">
        最多 {{ TICKET_LIMITS.maxScreenshots }} 张，单张不超过 5 MB
      </p>
    </div>

    <p v-if="errorMessage" class="text-xs text-red-600 dark:text-red-400" role="alert">
      {{ errorMessage }}
    </p>

    <div v-if="modelValue.length > 0" class="grid gap-2 sm:grid-cols-3">
      <div
        v-for="shot in modelValue"
        :key="shot.id"
        class="group relative overflow-hidden rounded-xl border border-gray-200 bg-gray-50 dark:border-dark-600 dark:bg-dark-900"
      >
        <img
          :src="shot.data"
          :alt="shot.name"
          class="h-24 w-full object-cover"
        />
        <div class="flex items-center justify-between gap-2 px-2 py-1.5">
          <span class="min-w-0 truncate text-xs text-gray-600 dark:text-dark-300" :title="shot.name">
            {{ shot.name }}
          </span>
          <button
            type="button"
            class="shrink-0 rounded-md p-1 text-gray-400 transition-colors hover:bg-red-50 hover:text-red-600 disabled:opacity-50 dark:hover:bg-red-950/40 dark:hover:text-red-400"
            :disabled="disabled"
            :aria-label="`移除 ${shot.name}`"
            @click.stop="removeScreenshot(shot.id)"
          >
            <svg viewBox="0 0 20 20" fill="currentColor" class="h-3.5 w-3.5" aria-hidden="true">
              <path d="M5.28 4.22a.75.75 0 0 0-1.06 1.06L8.94 10l-4.72 4.72a.75.75 0 1 0 1.06 1.06L10 11.06l4.72 4.72a.75.75 0 1 0 1.06-1.06L11.06 10l4.72-4.72a.75.75 0 0 0-1.06-1.06L10 8.94 5.28 4.22Z" />
            </svg>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import {
  extractClipboardImageFiles,
  extractDroppedFiles,
  prepareScreenshotFiles,
  type SelectedScreenshot
} from '../screenshotUtils'
import { TICKET_LIMITS } from '../constants'

const props = withDefaults(
  defineProps<{
    modelValue: SelectedScreenshot[]
    disabled?: boolean
    inputId?: string
  }>(),
  {
    disabled: false,
    inputId: 'ticket-screenshots'
  }
)

const emit = defineEmits<{
  (event: 'update:modelValue', value: SelectedScreenshot[]): void
}>()

const fileInputRef = ref<HTMLInputElement | null>(null)
const dragActive = ref(false)
const loading = ref(false)
const errorMessage = ref('')

function openPicker() {
  if (props.disabled || loading.value) return
  if (props.modelValue.length >= TICKET_LIMITS.maxScreenshots) {
    errorMessage.value = `最多上传 ${TICKET_LIMITS.maxScreenshots} 张截图。`
    return
  }
  fileInputRef.value?.click()
}

async function addFiles(files: File[]) {
  if (props.disabled || loading.value || files.length === 0) return
  errorMessage.value = ''
  loading.value = true
  try {
    const prepared = await prepareScreenshotFiles(files, props.modelValue.length)
    emit('update:modelValue', [...props.modelValue, ...prepared])
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : '添加截图失败。'
  } finally {
    loading.value = false
    dragActive.value = false
  }
}

async function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  input.value = ''
  await addFiles(files)
}

function handleDragEnter(event: DragEvent) {
  event.preventDefault()
  if (!props.disabled) dragActive.value = true
}

async function handleDrop(event: DragEvent) {
  await addFiles(extractDroppedFiles(event))
}

async function handlePaste(event: ClipboardEvent) {
  const files = extractClipboardImageFiles(event)
  if (files.length === 0) return
  event.preventDefault()
  event.stopPropagation()
  await addFiles(files)
}

function removeScreenshot(id: string) {
  if (props.disabled) return
  errorMessage.value = ''
  emit(
    'update:modelValue',
    props.modelValue.filter((item) => item.id !== id)
  )
}

defineExpose({ addFiles })
</script>
