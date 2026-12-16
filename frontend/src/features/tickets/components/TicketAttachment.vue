<template>
  <div class="max-w-full">
    <button
      v-if="expired"
      type="button"
      class="flex h-auto w-40 max-w-full cursor-not-allowed flex-col overflow-hidden rounded-xl border border-gray-200 bg-gray-50 text-left opacity-70 dark:border-dark-600 dark:bg-dark-900"
      disabled
      data-testid="ticket-attachment-expired"
    >
      <span class="flex h-24 items-center justify-center px-3 text-center text-xs text-gray-500 dark:text-dark-400">
        截图已过期
      </span>
      <span class="w-full truncate border-t border-gray-200 px-2.5 py-1.5 text-xs text-gray-600 dark:border-dark-600 dark:text-dark-300">
        {{ attachment.name }}
      </span>
    </button>

    <button
      v-else
      type="button"
      class="flex h-auto w-40 max-w-full flex-col overflow-hidden rounded-xl border border-gray-200 bg-white text-left transition-colors hover:border-primary-300 hover:bg-primary-50/40 disabled:cursor-wait dark:border-dark-600 dark:bg-dark-900 dark:hover:border-primary-700 dark:hover:bg-primary-950/20"
      :disabled="loading"
      :aria-label="imageFailed ? `${attachment.name}，重新加载` : `预览 ${attachment.name}`"
      data-testid="ticket-attachment"
      @click="handlePreviewClick"
    >
      <span class="flex h-24 w-full items-center justify-center overflow-hidden bg-gray-50 dark:bg-dark-900">
        <img
          v-if="blobUrl && !imageFailed"
          :src="blobUrl"
          :alt="attachment.name"
          class="h-full w-full object-contain"
          @error="handleImageError"
        />
        <span v-else-if="loading" class="text-xs text-gray-500 dark:text-dark-400">加载中…</span>
        <span v-else-if="imageFailed" class="px-3 text-center text-xs text-gray-500 dark:text-dark-400">
          图片不可用，点击重试
        </span>
        <span v-else class="px-3 text-center text-xs text-gray-500 dark:text-dark-400">
          {{ attachment.name }}
        </span>
      </span>
      <span class="flex w-full items-center justify-between gap-2 border-t border-gray-100 px-2.5 py-1.5 dark:border-dark-700">
        <span class="min-w-0 truncate text-xs text-gray-700 dark:text-dark-200" :title="attachment.name">
          {{ attachment.name }}
        </span>
        <span class="shrink-0 text-[11px] text-gray-400 dark:text-dark-500">
          {{ formatTicketByteSize(attachment.size) }}
        </span>
      </span>
    </button>

    <BaseDialog
      :show="previewOpen"
      :title="attachment.name"
      width="wide"
      @close="previewOpen = false"
    >
      <div class="flex max-h-[72vh] items-center justify-center overflow-auto rounded-xl bg-gray-950/5 p-2 dark:bg-black/30">
        <img
          v-if="blobUrl"
          :src="blobUrl"
          :alt="attachment.name"
          class="max-h-[68vh] max-w-full object-contain"
        />
      </div>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { adminTicketsAPI, userTicketsAPI, type TicketAttachment } from '@/api/tickets'
import { formatTicketByteSize } from '../viewModel'

const props = defineProps<{
  ticketId: number
  attachment: TicketAttachment
  scope: 'user' | 'admin'
}>()

const loading = ref(false)
const blobUrl = ref('')
const imageFailed = ref(false)
const previewOpen = ref(false)
const expired = ref(false)
let disposed = false
let expiryTimer: ReturnType<typeof setTimeout> | null = null

const isExpiredByTime = computed(
  () => props.attachment.expires_at > 0 && props.attachment.expires_at * 1000 <= Date.now()
)

function revokeBlobUrl() {
  if (!blobUrl.value) return
  if (typeof URL.revokeObjectURL === 'function') URL.revokeObjectURL(blobUrl.value)
  blobUrl.value = ''
}

function errorStatus(error: unknown): number | undefined {
  if (!error || typeof error !== 'object') return undefined
  const candidate = error as { status?: number; response?: { status?: number } }
  return candidate.status ?? candidate.response?.status
}

function isExpiredError(error: unknown): boolean {
  if (errorStatus(error) === 410) return true
  if (!error || typeof error !== 'object') return false
  const candidate = error as { code?: unknown; reason?: unknown }
  return candidate.code === 'TICKET_IMAGE_EXPIRED' || candidate.reason === 'TICKET_IMAGE_EXPIRED'
}

async function loadAttachment() {
  if (expired.value) return
  loading.value = true
  imageFailed.value = false
  revokeBlobUrl()
  try {
    const blob =
      props.scope === 'admin'
        ? await adminTicketsAPI.getAttachment(props.ticketId, props.attachment.id)
        : await userTicketsAPI.getAttachment(props.ticketId, props.attachment.id)
    if (disposed || expired.value) return
    if (typeof URL.createObjectURL !== 'function') {
      imageFailed.value = true
      return
    }
    blobUrl.value = URL.createObjectURL(blob)
  } catch (error) {
    if (disposed) return
    if (isExpiredError(error)) {
      expired.value = true
      return
    }
    imageFailed.value = true
  } finally {
    loading.value = false
  }
}

function handlePreviewClick() {
  if (imageFailed.value || !blobUrl.value) {
    void loadAttachment()
    return
  }
  previewOpen.value = true
}

function handleImageError() {
  imageFailed.value = true
  previewOpen.value = false
  revokeBlobUrl()
}

function clearExpiryTimer() {
  if (expiryTimer !== null) {
    clearTimeout(expiryTimer)
    expiryTimer = null
  }
}

function scheduleExpiry() {
  clearExpiryTimer()
  if (props.attachment.expires_at <= 0) return
  const delay = props.attachment.expires_at * 1000 - Date.now()
  if (delay <= 0) {
    expired.value = true
    previewOpen.value = false
    revokeBlobUrl()
    return
  }
  expiryTimer = setTimeout(() => {
    expiryTimer = null
    if (props.attachment.expires_at * 1000 <= Date.now()) {
      expired.value = true
      previewOpen.value = false
      revokeBlobUrl()
      return
    }
    scheduleExpiry()
  }, Math.min(delay, 2147483647))
}

onMounted(() => {
  expired.value = isExpiredByTime.value
  scheduleExpiry()
  if (!expired.value) void loadAttachment()
})

watch(
  () => props.attachment.id,
  () => {
    expired.value = isExpiredByTime.value
    scheduleExpiry()
    if (!expired.value) void loadAttachment()
  }
)

onUnmounted(() => {
  disposed = true
  clearExpiryTimer()
  revokeBlobUrl()
})
</script>
