<template>
  <div class="space-y-2">
    <div class="flex items-center justify-between gap-2">
      <label class="input-label">{{ imageLabel }}</label>
      <span class="text-xs text-gray-500 dark:text-dark-400">
        {{ modelValue.length }}/{{ ANNOUNCEMENT_IMAGE_MAX_COUNT }}
      </span>
    </div>

    <AnnouncementImages
      :images="modelValue"
      source="admin"
      :removable="!disabled && !uploading"
      @remove="removeImage"
    />

    <div class="flex flex-wrap items-center gap-3">
      <button
        type="button"
        class="btn btn-secondary"
        :disabled="disabled || uploading || modelValue.length >= ANNOUNCEMENT_IMAGE_MAX_COUNT"
        @click="chooseFiles"
      >
        <Icon name="plus" size="sm" class="mr-1" />
        {{ uploading ? t('common.submitting') : t('common.upload') }}
      </button>
      <input
        ref="fileInput"
        type="file"
        class="hidden"
        :accept="ANNOUNCEMENT_IMAGE_ACCEPT"
        multiple
        :disabled="disabled || uploading || modelValue.length >= ANNOUNCEMENT_IMAGE_MAX_COUNT"
        @change="handleFilesSelected"
      />
      <span class="text-xs text-gray-500 dark:text-dark-400">
        PNG / JPEG · ≤ 5 MB · {{ modelValue.length }}/{{ ANNOUNCEMENT_IMAGE_MAX_COUNT }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import Icon from '@/components/icons/Icon.vue'
import AnnouncementImages from '@/components/announcements/AnnouncementImages.vue'
import {
  ANNOUNCEMENT_IMAGE_ACCEPT,
  ANNOUNCEMENT_IMAGE_MAX_BYTES,
  ANNOUNCEMENT_IMAGE_MAX_COUNT,
  type AnnouncementImage
} from '@/types/announcementImages'

const props = withDefaults(
  defineProps<{
    modelValue: AnnouncementImage[]
    disabled?: boolean
  }>(),
  {
    disabled: false
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: AnnouncementImage[]]
  'uploading-change': [value: boolean]
}>()

const { t, locale } = useI18n()
const appStore = useAppStore()

const fileInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)
const isChinese = computed(() =>
  String(locale?.value ?? '').toLowerCase().startsWith('zh')
)
const imageLabel = computed(() => (isChinese.value ? '公告图片' : 'Announcement images'))

function chooseFiles() {
  if (props.disabled || uploading.value) return
  fileInput.value?.click()
}

function removeImage(id: number) {
  if (props.disabled || uploading.value) return
  emit(
    'update:modelValue',
    props.modelValue.filter((image) => image.id !== id)
  )
}

function isAllowedImageType(file: File): boolean {
  const contentType = (file.type || '').toLowerCase()
  if (contentType) {
    return contentType === 'image/png' || contentType === 'image/jpeg'
  }
  return /\.(png|jpe?g)$/i.test(file.name)
}

function readFileAsBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.addEventListener(
      'load',
      () => {
        const result = typeof reader.result === 'string' ? reader.result : ''
        const encoded = result.includes(',') ? result.slice(result.indexOf(',') + 1) : result
        if (!encoded) {
          reject(new Error(t('common.fileReadFailed')))
          return
        }
        resolve(encoded)
      },
      { once: true }
    )
    reader.addEventListener('error', () => reject(new Error(t('common.fileReadFailed'))), {
      once: true
    })
    reader.readAsDataURL(file)
  })
}

function showUploadError(error: unknown, fallback?: string) {
  const value = error as {
    message?: string
    response?: { data?: { detail?: string; message?: string } }
  }
  appStore.showError(
    value?.response?.data?.detail ||
      value?.response?.data?.message ||
      value?.message ||
      fallback ||
      t('common.unknownError')
  )
}

async function handleFilesSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  input.value = ''
  await uploadFiles(files)
}

async function uploadFiles(files: File[]) {
  if (files.length === 0 || props.disabled || uploading.value) return
  const remaining = ANNOUNCEMENT_IMAGE_MAX_COUNT - props.modelValue.length
  if (files.length > remaining) {
    showUploadError(
      new Error(
        isChinese.value
          ? `每条公告最多上传 ${ANNOUNCEMENT_IMAGE_MAX_COUNT} 张图片`
          : `An announcement can contain at most ${ANNOUNCEMENT_IMAGE_MAX_COUNT} images`
      )
    )
    return
  }

  uploading.value = true
  emit('uploading-change', true)
  try {
    let current = [...props.modelValue]
    for (const file of files) {
      if (!isAllowedImageType(file)) {
        showUploadError(new Error(t('common.selectImageFile')))
        continue
      }
      if (file.size < 1 || file.size > ANNOUNCEMENT_IMAGE_MAX_BYTES) {
        showUploadError(
          new Error(
            t('common.fileTooLargeKb', {
              size: Math.max(1, Math.ceil(file.size / 1024)),
              max: ANNOUNCEMENT_IMAGE_MAX_BYTES / 1024
            })
          )
        )
        continue
      }
      try {
        const encoded = await readFileAsBase64(file)
        const { adminAPI } = await import('@/api/admin')
        const uploaded = await adminAPI.announcements.uploadImage(encoded)
        current = [...current, uploaded]
        emit('update:modelValue', current)
      } catch (error) {
        showUploadError(error)
      }
    }
  } finally {
    uploading.value = false
    emit('uploading-change', false)
  }
}
</script>
