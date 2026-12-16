<template>
  <BaseDialog
    :show="show"
    :title="t('siteCustomization.contact.dialogTitle')"
    width="normal"
    @close="emit('close')"
  >
    <div v-if="entries.length > 0" class="space-y-4" data-testid="contact-entries-dialog-list">
      <div
        v-for="entry in entries"
        :key="entry.id"
        class="rounded-lg border border-gray-200 p-4 dark:border-dark-600"
        :data-testid="`contact-entry-${entry.id}`"
      >
        <div class="text-sm font-medium text-gray-900 dark:text-white">
          {{ entry.label }}
        </div>
        <div class="mt-2 flex flex-col gap-3 sm:flex-row sm:items-start">
          <div class="min-w-0 flex-1">
            <a
              v-if="entry.type === 'link' && safeHref(entry.value)"
              :href="safeHref(entry.value)"
              target="_blank"
              rel="noopener noreferrer"
              class="break-all text-sm text-primary-600 hover:text-primary-700 dark:text-primary-400 dark:hover:text-primary-300"
            >
              {{ entry.value }}
            </a>
            <p
              v-else
              class="whitespace-pre-wrap break-all text-sm text-gray-600 dark:text-dark-300"
            >
              {{ entry.value }}
            </p>
          </div>
          <img
            v-if="entry.qr_image_id && entry.qr_image_id > 0 && !qrFailed[entry.id]"
            :src="getPublicSiteImageUrl(entry.qr_image_id)"
            :alt="t('siteCustomization.contact.qrAlt', { label: entry.label })"
            class="h-28 w-28 flex-shrink-0 rounded-lg border border-gray-200 bg-white object-contain p-1 dark:border-dark-600"
            loading="lazy"
            data-testid="contact-entry-qr"
            @error="markQrFailed(entry.id)"
          />
        </div>
      </div>
    </div>
    <p v-else class="text-sm text-gray-500 dark:text-dark-400">
      {{ t('siteCustomization.contact.empty') }}
    </p>

    <template #footer>
      <div class="flex justify-end">
        <button type="button" class="btn btn-secondary" @click="emit('close')">
          {{ t('common.close') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { getPublicSiteImageUrl } from '@/api/site'
import type { SiteContactEntry } from '@/types/site'
import { sanitizeUrl } from '@/utils/url'

const props = defineProps<{
  show: boolean
  entries: SiteContactEntry[]
}>()

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const qrFailed = reactive<Record<string, boolean>>({})

function safeHref(value: string): string {
  return sanitizeUrl(value)
}

function markQrFailed(entryId: string) {
  qrFailed[entryId] = true
}

watch(
  () => props.show,
  (visible) => {
    if (!visible) {
      for (const key of Object.keys(qrFailed)) {
        delete qrFailed[key]
      }
    }
  },
)
</script>
