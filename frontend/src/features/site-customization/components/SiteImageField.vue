<template>
  <div class="space-y-2" data-testid="site-image-field">
    <div class="flex items-start gap-4">
      <div
        class="flex h-20 w-20 flex-shrink-0 items-center justify-center overflow-hidden rounded-xl border-2 border-dashed border-gray-300 bg-gray-50 dark:border-dark-600 dark:bg-dark-800"
        :class="{ 'border-solid': Boolean(modelValue) }"
      >
        <img
          v-if="previewUrl"
          :src="previewUrl"
          alt=""
          class="h-full w-full object-contain"
          data-testid="site-image-preview"
        />
        <Icon v-else-if="loadingPreview" name="refresh" size="md" class="animate-spin text-gray-400" />
        <Icon v-else name="upload" size="lg" class="text-gray-400 dark:text-dark-500" />
      </div>

      <div class="flex-1 space-y-2">
        <div class="flex flex-wrap items-center gap-2">
          <label
            class="btn btn-secondary btn-sm cursor-pointer"
            :class="{ 'cursor-not-allowed opacity-50': disabled || uploading }"
          >
            <input
              type="file"
              accept="image/png,image/jpeg"
              class="hidden"
              :disabled="disabled || uploading"
              data-testid="site-image-input"
              @change="handleFileChange"
            />
            <Icon name="upload" size="sm" class="mr-1.5" :stroke-width="2" />
            {{
              uploading
                ? t('siteCustomization.image.uploading')
                : modelValue
                  ? t('siteCustomization.image.replace')
                  : t('siteCustomization.image.upload')
            }}
          </label>
          <button
            v-if="modelValue"
            type="button"
            class="btn btn-secondary btn-sm text-red-600 hover:text-red-700 dark:text-red-400"
            :disabled="disabled || uploading"
            data-testid="site-image-remove"
            @click="removeImage"
          >
            <Icon name="trash" size="sm" class="mr-1.5" :stroke-width="2" />
            {{ t('siteCustomization.image.remove') }}
          </button>
        </div>
        <p v-if="hint" class="text-xs text-gray-500 dark:text-gray-400">{{ hint }}</p>
        <p v-if="error" class="text-xs text-red-500">{{ error }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { getAdminSiteImageBlob, uploadSiteImage } from '@/api/site'
import {
  SITE_IMAGE_MAX_SIZE_BYTES,
  type SiteImagePurpose,
} from '@/types/site'
import { extractI18nErrorMessage } from '@/utils/apiError'

const props = withDefaults(
  defineProps<{
    modelValue: number | null
    purpose: SiteImagePurpose
    hint?: string
    disabled?: boolean
  }>(),
  {
    hint: '',
    disabled: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const { t } = useI18n()

const uploading = ref(false)
const loadingPreview = ref(false)
const previewUrl = ref('')
const error = ref('')
let previewVersion = 0

function revokePreviewUrl() {
  if (previewUrl.value && typeof URL !== 'undefined' && typeof URL.revokeObjectURL === 'function') {
    URL.revokeObjectURL(previewUrl.value)
  }
  previewUrl.value = ''
}

function createPreviewUrl(blob: Blob): string {
  if (typeof URL !== 'undefined' && typeof URL.createObjectURL === 'function') {
    return URL.createObjectURL(blob)
  }
  return ''
}

watch(
  () => props.modelValue,
  async (imageId) => {
    const version = ++previewVersion
    revokePreviewUrl()
    if (!imageId || imageId <= 0) {
      loadingPreview.value = false
      return
    }
    loadingPreview.value = true
    try {
      const blob = await getAdminSiteImageBlob(imageId)
      if (version !== previewVersion) {
        return
      }
      previewUrl.value = createPreviewUrl(blob)
    } catch {
      if (version === previewVersion) {
        previewUrl.value = ''
      }
    } finally {
      if (version === previewVersion) {
        loadingPreview.value = false
      }
    }
  },
  { immediate: true },
)

function isSupportedImage(file: File): boolean {
  if (file.type === 'image/png' || file.type === 'image/jpeg') {
    return true
  }
  if (file.type) {
    return false
  }
  return /\.(png|jpe?g)$/i.test(file.name)
}

async function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  error.value = ''
  if (!file) {
    return
  }
  if (!isSupportedImage(file)) {
    error.value = t('siteCustomization.image.invalidType')
    input.value = ''
    return
  }
  if (file.size > SITE_IMAGE_MAX_SIZE_BYTES) {
    error.value = t('siteCustomization.image.tooLarge')
    input.value = ''
    return
  }

  uploading.value = true
  try {
    const uploaded = await uploadSiteImage(file, props.purpose)
    emit('update:modelValue', uploaded?.id ?? null)
  } catch (err: unknown) {
    error.value = extractI18nErrorMessage(
      err,
      t,
      'siteCustomization.errors',
      t('siteCustomization.image.uploadFailed'),
    )
  } finally {
    uploading.value = false
    input.value = ''
  }
}

function removeImage() {
  error.value = ''
  emit('update:modelValue', null)
}

onBeforeUnmount(() => {
  previewVersion += 1
  revokePreviewUrl()
})
</script>
