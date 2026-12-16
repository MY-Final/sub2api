<template>
  <div class="card" data-testid="site-contact-editor">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
            {{ t('siteCustomization.contact.title') }}
          </h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            {{ t('siteCustomization.contact.description') }}
          </p>
        </div>
        <span class="text-xs text-gray-500 dark:text-dark-400">
          {{ entries.length }} / {{ SITE_CONTACT_ENTRY_MAX_ITEMS }}
        </span>
      </div>
    </div>

    <div class="space-y-4 p-6">
      <div v-if="loading" class="flex items-center gap-2 text-sm text-gray-500 dark:text-dark-400">
        <div class="h-4 w-4 animate-spin rounded-full border-b-2 border-primary-600"></div>
        {{ t('common.loading') }}
      </div>

      <div
        v-else-if="loadError"
        class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300"
      >
        {{ loadError }}
      </div>

      <template v-else>
        <div
          v-if="errorMessage"
          class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300"
          data-testid="site-contact-error"
        >
          {{ errorMessage }}
        </div>

        <p v-if="entries.length === 0" class="py-4 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('siteCustomization.contact.empty') }}
        </p>

        <div
          v-for="(entry, index) in entries"
          :key="entry.id"
          class="rounded-lg border border-gray-200 p-4 dark:border-dark-600"
          :data-testid="`site-contact-item-${index}`"
        >
          <div class="mb-3 flex items-center justify-between gap-3">
            <span class="text-sm font-medium text-gray-700 dark:text-dark-200">
              {{ t('siteCustomization.contact.itemLabel', { n: index + 1 }) }}
            </span>
            <div class="flex items-center gap-1">
              <button
                v-if="index > 0"
                type="button"
                class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700"
                :title="t('siteCustomization.contact.moveUp')"
                @click="moveEntry(index, -1)"
              >
                <Icon name="arrowUp" size="sm" />
              </button>
              <button
                v-if="index < entries.length - 1"
                type="button"
                class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700"
                :title="t('siteCustomization.contact.moveDown')"
                @click="moveEntry(index, 1)"
              >
                <Icon name="arrowDown" size="sm" />
              </button>
              <button
                type="button"
                class="rounded p-1 text-red-400 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/20"
                :title="t('siteCustomization.contact.remove')"
                :data-testid="`site-contact-remove-${index}`"
                @click="requestRemove(index)"
              >
                <Icon name="trash" size="sm" />
              </button>
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">
                {{ t('siteCustomization.contact.label') }}
              </label>
              <input
                v-model="entry.label"
                type="text"
                class="input text-sm"
                :maxlength="SITE_CONTACT_ENTRY_LABEL_MAX_LENGTH"
                :placeholder="t('siteCustomization.contact.labelPlaceholder')"
                :data-testid="`site-contact-label-${index}`"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">
                {{ t('siteCustomization.contact.type') }}
              </label>
              <select v-model="entry.type" class="input text-sm">
                <option value="link">{{ t('siteCustomization.contact.typeLink') }}</option>
                <option value="text">{{ t('siteCustomization.contact.typeText') }}</option>
              </select>
            </div>
            <div class="sm:col-span-2">
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">
                {{ t('siteCustomization.contact.value') }}
              </label>
              <input
                v-model="entry.value"
                type="text"
                class="input font-mono text-sm"
                :maxlength="SITE_CONTACT_ENTRY_VALUE_MAX_LENGTH"
                :placeholder="
                  entry.type === 'link'
                    ? t('siteCustomization.contact.valueLinkPlaceholder')
                    : t('siteCustomization.contact.valuePlaceholder')
                "
                :data-testid="`site-contact-value-${index}`"
              />
            </div>
            <div class="sm:col-span-2">
              <label class="mb-2 block text-xs font-medium text-gray-600 dark:text-gray-400">
                {{ t('siteCustomization.contact.qr') }}
              </label>
              <SiteImageField
                :model-value="entry.qr_image_id"
                purpose="contact_qr"
                :hint="t('siteCustomization.contact.qrHint')"
                @update:model-value="entry.qr_image_id = $event"
              />
            </div>
            <label class="flex items-center gap-3 sm:col-span-2">
              <Toggle
                :model-value="entry.enabled"
                @update:model-value="entry.enabled = $event"
              />
              <span class="text-sm text-gray-700 dark:text-dark-200">
                {{ t('siteCustomization.contact.enabled') }}
              </span>
            </label>
          </div>
        </div>

        <button
          type="button"
          class="flex w-full items-center justify-center gap-2 rounded-lg border-2 border-dashed border-gray-300 py-3 text-sm text-gray-500 transition-colors hover:border-primary-400 hover:text-primary-600 disabled:cursor-not-allowed disabled:opacity-50 dark:border-dark-600 dark:text-gray-400 dark:hover:border-primary-500 dark:hover:text-primary-400"
          :disabled="entries.length >= SITE_CONTACT_ENTRY_MAX_ITEMS"
          data-testid="site-contact-add"
          @click="addEntry"
        >
          <Icon name="plus" size="sm" />
          {{ t('siteCustomization.contact.add') }}
        </button>

        <div class="flex justify-end">
          <button
            type="button"
            class="btn btn-primary"
            :disabled="saving"
            data-testid="site-contact-save"
            @click="saveEntries"
          >
            {{ saving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </template>
    </div>

    <ConfirmDialog
      :show="pendingDeleteIndex !== null"
      :title="t('siteCustomization.contact.deleteTitle')"
      :message="deleteMessage"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @cancel="pendingDeleteIndex = null"
      @confirm="confirmRemove"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import SiteImageField from '@/features/site-customization/components/SiteImageField.vue'
import { getAdminContactEntries, saveAdminContactEntries } from '@/api/site'
import {
  SITE_CONTACT_ENTRY_LABEL_MAX_LENGTH,
  SITE_CONTACT_ENTRY_MAX_ITEMS,
  SITE_CONTACT_ENTRY_VALUE_MAX_LENGTH,
  type SiteContactEntry,
} from '@/types/site'
import { validateContactEntries } from '@/features/site-customization/validation'
import { useAppStore } from '@/stores/app'
import { extractI18nErrorMessage } from '@/utils/apiError'

const emit = defineEmits<{
  saved: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const entries = ref<SiteContactEntry[]>([])
const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const errorMessage = ref('')
const pendingDeleteIndex = ref<number | null>(null)
let idCounter = 0

const deleteMessage = computed(() => {
  const index = pendingDeleteIndex.value
  const entry = index === null ? null : entries.value[index]
  return t('siteCustomization.contact.deleteMessage', {
    label: entry?.label?.trim() || t('siteCustomization.contact.unnamed'),
  })
})

function normalizeEntry(entry: SiteContactEntry): SiteContactEntry {
  return {
    id: String(entry.id ?? ''),
    type: entry.type === 'link' ? 'link' : 'text',
    label: String(entry.label ?? ''),
    value: String(entry.value ?? ''),
    qr_image_id:
      typeof entry.qr_image_id === 'number' && entry.qr_image_id > 0
        ? entry.qr_image_id
        : null,
    sort_order: Number.isFinite(entry.sort_order) ? entry.sort_order : 0,
    enabled: entry.enabled !== false,
  }
}

function generateEntryId(): string {
  let id = ''
  do {
    idCounter += 1
    id = `contact-${Date.now().toString(36)}-${idCounter}`.slice(0, 64)
  } while (entries.value.some((entry) => entry.id === id))
  return id
}

function reindexEntries() {
  entries.value.forEach((entry, index) => {
    entry.sort_order = index
  })
}

function addEntry() {
  errorMessage.value = ''
  if (entries.value.length >= SITE_CONTACT_ENTRY_MAX_ITEMS) {
    errorMessage.value = t('siteCustomization.errors.contactLimitExceeded', {
      max: SITE_CONTACT_ENTRY_MAX_ITEMS,
    })
    return
  }
  entries.value.push({
    id: generateEntryId(),
    type: 'text',
    label: '',
    value: '',
    qr_image_id: null,
    sort_order: entries.value.length,
    enabled: true,
  })
}

function moveEntry(index: number, direction: -1 | 1) {
  const target = index + direction
  if (target < 0 || target >= entries.value.length) {
    return
  }
  const list = entries.value
  const current = list[index]
  list[index] = list[target]
  list[target] = current
  reindexEntries()
}

function requestRemove(index: number) {
  pendingDeleteIndex.value = index
}

function confirmRemove() {
  if (pendingDeleteIndex.value !== null) {
    entries.value.splice(pendingDeleteIndex.value, 1)
    reindexEntries()
  }
  pendingDeleteIndex.value = null
}

async function loadEntries() {
  loading.value = true
  loadError.value = ''
  try {
    const response = await getAdminContactEntries()
    entries.value = Array.isArray(response?.items)
      ? response.items.map(normalizeEntry)
      : []
    reindexEntries()
  } catch (error: unknown) {
    loadError.value = extractI18nErrorMessage(
      error,
      t,
      'siteCustomization.errors',
      t('siteCustomization.errors.loadFailed'),
    )
  } finally {
    loading.value = false
  }
}

async function saveEntries() {
  errorMessage.value = ''
  const result = validateContactEntries(entries.value)
  if (!result.valid) {
    errorMessage.value = t(result.error.messageKey, result.error.params ?? {})
    appStore.showError(errorMessage.value)
    return
  }

  saving.value = true
  try {
    const payload = entries.value.map((entry, index) => ({
      ...entry,
      label: entry.label.trim(),
      value: entry.value.trim(),
      sort_order: index,
    }))
    const response = await saveAdminContactEntries(payload)
    entries.value = Array.isArray(response?.items)
      ? response.items.map(normalizeEntry)
      : payload
    reindexEntries()
    appStore.showSuccess(t('common.saved'))
    emit('saved')
  } catch (error: unknown) {
    errorMessage.value = extractI18nErrorMessage(
      error,
      t,
      'siteCustomization.errors',
      t('siteCustomization.errors.saveFailed'),
    )
    appStore.showError(errorMessage.value)
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void loadEntries()
})
</script>
