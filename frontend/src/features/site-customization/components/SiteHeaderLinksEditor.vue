<template>
  <div class="card" data-testid="site-header-links-editor">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
            {{ t('siteCustomization.headerLinks.title') }}
          </h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            {{ t('siteCustomization.headerLinks.description') }}
          </p>
        </div>
        <span class="text-xs text-gray-500 dark:text-dark-400">
          {{ links.length }} / {{ SITE_HEADER_NAV_LINK_MAX_ITEMS }}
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
          data-testid="site-header-links-error"
        >
          {{ errorMessage }}
        </div>

        <p v-if="links.length === 0" class="py-4 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('siteCustomization.headerLinks.empty') }}
        </p>

        <div
          v-for="(link, index) in links"
          :key="link.id"
          class="rounded-lg border border-gray-200 p-4 dark:border-dark-600"
          :data-testid="`site-header-link-item-${index}`"
        >
          <div class="mb-3 flex items-center justify-between gap-3">
            <span class="text-sm font-medium text-gray-700 dark:text-dark-200">
              {{ t('siteCustomization.headerLinks.itemLabel', { n: index + 1 }) }}
            </span>
            <div class="flex items-center gap-1">
              <button
                v-if="index > 0"
                type="button"
                class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700"
                :title="t('siteCustomization.headerLinks.moveUp')"
                @click="moveLink(index, -1)"
              >
                <Icon name="arrowUp" size="sm" />
              </button>
              <button
                v-if="index < links.length - 1"
                type="button"
                class="rounded p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700"
                :title="t('siteCustomization.headerLinks.moveDown')"
                @click="moveLink(index, 1)"
              >
                <Icon name="arrowDown" size="sm" />
              </button>
              <button
                type="button"
                class="rounded p-1 text-red-400 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/20"
                :title="t('siteCustomization.headerLinks.remove')"
                :data-testid="`site-header-link-remove-${index}`"
                @click="requestRemove(index)"
              >
                <Icon name="trash" size="sm" />
              </button>
            </div>
          </div>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">
                {{ t('siteCustomization.headerLinks.titleLabel') }}
              </label>
              <input
                v-model="link.title"
                type="text"
                class="input text-sm"
                :maxlength="SITE_HEADER_NAV_LINK_TITLE_MAX_LENGTH"
                :placeholder="t('siteCustomization.headerLinks.titlePlaceholder')"
                :data-testid="`site-header-link-title-${index}`"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">
                {{ t('siteCustomization.headerLinks.icon') }}
              </label>
              <SiteIconSelector v-model="link.icon" />
            </div>
            <div class="sm:col-span-2">
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-400">
                {{ t('siteCustomization.headerLinks.url') }}
              </label>
              <input
                v-model="link.url"
                type="text"
                class="input font-mono text-sm"
                :maxlength="SITE_HEADER_NAV_LINK_URL_MAX_LENGTH"
                :placeholder="t('siteCustomization.headerLinks.urlPlaceholder')"
                :data-testid="`site-header-link-url-${index}`"
              />
            </div>
            <label class="flex items-center gap-3">
              <Toggle
                :model-value="link.open_in_new_tab"
                @update:model-value="link.open_in_new_tab = $event"
              />
              <span class="text-sm text-gray-700 dark:text-dark-200">
                {{ t('siteCustomization.headerLinks.openInNewTab') }}
              </span>
            </label>
            <label class="flex items-center gap-3">
              <Toggle
                :model-value="link.public_visible"
                @update:model-value="link.public_visible = $event"
              />
              <span class="text-sm text-gray-700 dark:text-dark-200">
                {{ t('siteCustomization.headerLinks.publicVisible') }}
              </span>
            </label>
            <label class="flex items-center gap-3 sm:col-span-2">
              <Toggle
                :model-value="link.enabled"
                @update:model-value="link.enabled = $event"
              />
              <span class="text-sm text-gray-700 dark:text-dark-200">
                {{ t('siteCustomization.headerLinks.enabled') }}
              </span>
            </label>
          </div>
        </div>

        <button
          type="button"
          class="flex w-full items-center justify-center gap-2 rounded-lg border-2 border-dashed border-gray-300 py-3 text-sm text-gray-500 transition-colors hover:border-primary-400 hover:text-primary-600 disabled:cursor-not-allowed disabled:opacity-50 dark:border-dark-600 dark:text-gray-400 dark:hover:border-primary-500 dark:hover:text-primary-400"
          :disabled="links.length >= SITE_HEADER_NAV_LINK_MAX_ITEMS"
          data-testid="site-header-link-add"
          @click="addLink"
        >
          <Icon name="plus" size="sm" />
          {{ t('siteCustomization.headerLinks.add') }}
        </button>

        <div class="flex justify-end">
          <button
            type="button"
            class="btn btn-primary"
            :disabled="saving"
            data-testid="site-header-links-save"
            @click="saveLinks"
          >
            {{ saving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </template>
    </div>

    <ConfirmDialog
      :show="pendingDeleteIndex !== null"
      :title="t('siteCustomization.headerLinks.deleteTitle')"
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
import SiteIconSelector from '@/features/site-customization/components/SiteIconSelector.vue'
import { getAdminHeaderLinks, saveAdminHeaderLinks } from '@/api/site'
import {
  SITE_HEADER_NAV_LINK_MAX_ITEMS,
  SITE_HEADER_NAV_LINK_TITLE_MAX_LENGTH,
  SITE_HEADER_NAV_LINK_URL_MAX_LENGTH,
  type SiteHeaderNavLink,
} from '@/types/site'
import { validateHeaderNavLinks } from '@/features/site-customization/validation'
import { useAppStore } from '@/stores/app'
import { extractI18nErrorMessage } from '@/utils/apiError'

const emit = defineEmits<{
  saved: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const links = ref<SiteHeaderNavLink[]>([])
const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const errorMessage = ref('')
const pendingDeleteIndex = ref<number | null>(null)
let idCounter = 0

const deleteMessage = computed(() => {
  const index = pendingDeleteIndex.value
  const link = index === null ? null : links.value[index]
  return t('siteCustomization.headerLinks.deleteMessage', {
    title: link?.title?.trim() || t('siteCustomization.headerLinks.unnamed'),
  })
})

function normalizeLink(link: SiteHeaderNavLink): SiteHeaderNavLink {
  return {
    id: String(link.id ?? ''),
    title: String(link.title ?? ''),
    url: String(link.url ?? ''),
    icon: String(link.icon ?? ''),
    open_in_new_tab: Boolean(link.open_in_new_tab),
    public_visible: link.public_visible !== false,
    sort_order: Number.isFinite(link.sort_order) ? link.sort_order : 0,
    enabled: link.enabled !== false,
  }
}

function generateLinkId(): string {
  let id = ''
  do {
    idCounter += 1
    id = `link-${Date.now().toString(36)}-${idCounter}`.slice(0, 64)
  } while (links.value.some((link) => link.id === id))
  return id
}

function reindexLinks() {
  links.value.forEach((link, index) => {
    link.sort_order = index
  })
}

function addLink() {
  errorMessage.value = ''
  if (links.value.length >= SITE_HEADER_NAV_LINK_MAX_ITEMS) {
    errorMessage.value = t('siteCustomization.errors.headerLinkLimitExceeded', {
      max: SITE_HEADER_NAV_LINK_MAX_ITEMS,
    })
    return
  }
  links.value.push({
    id: generateLinkId(),
    title: '',
    url: '',
    icon: 'link',
    open_in_new_tab: true,
    public_visible: true,
    sort_order: links.value.length,
    enabled: true,
  })
}

function moveLink(index: number, direction: -1 | 1) {
  const target = index + direction
  if (target < 0 || target >= links.value.length) {
    return
  }
  const list = links.value
  const current = list[index]
  list[index] = list[target]
  list[target] = current
  reindexLinks()
}

function requestRemove(index: number) {
  pendingDeleteIndex.value = index
}

function confirmRemove() {
  if (pendingDeleteIndex.value !== null) {
    links.value.splice(pendingDeleteIndex.value, 1)
    reindexLinks()
  }
  pendingDeleteIndex.value = null
}

async function loadLinks() {
  loading.value = true
  loadError.value = ''
  try {
    const response = await getAdminHeaderLinks()
    links.value = Array.isArray(response?.items)
      ? response.items.map(normalizeLink)
      : []
    reindexLinks()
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

async function saveLinks() {
  errorMessage.value = ''
  const result = validateHeaderNavLinks(links.value)
  if (!result.valid) {
    errorMessage.value = t(result.error.messageKey, result.error.params ?? {})
    appStore.showError(errorMessage.value)
    return
  }

  saving.value = true
  try {
    const payload = links.value.map((link, index) => ({
      ...link,
      title: link.title.trim(),
      url: link.url.trim(),
      icon: link.icon.trim(),
      sort_order: index,
    }))
    const response = await saveAdminHeaderLinks(payload)
    links.value = Array.isArray(response?.items)
      ? response.items.map(normalizeLink)
      : payload
    reindexLinks()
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
  void loadLinks()
})
</script>
