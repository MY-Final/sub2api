<template>
  <VueDraggable
    v-model="links"
    handle=".link-handle"
    :animation="180"
    :disabled="saving || links.length < 2"
    ghost-class="opacity-40"
    class="space-y-4"
    @end="emit('reorder')"
  >
    <div
      v-for="(link, index) in links"
      :key="link.id"
      class="rounded-lg border border-gray-200 bg-white p-4 dark:border-dark-600 dark:bg-dark-800"
      :data-testid="`site-header-link-item-${index}`"
    >
      <div class="mb-3 flex items-center justify-between gap-3">
        <div class="flex min-w-0 items-center gap-2">
          <span
            v-if="links.length > 1"
            class="link-handle flex h-8 w-8 shrink-0 cursor-grab touch-none items-center justify-center rounded-md text-gray-400 hover:bg-gray-100 hover:text-gray-700 active:cursor-grabbing dark:hover:bg-dark-700 dark:hover:text-white"
            :title="t('admin.users.attributes.dragToReorder')"
          >
            <span aria-hidden="true" class="grid grid-cols-2 gap-1">
              <i v-for="dot in 6" :key="dot" class="h-1 w-1 rounded-full bg-current"></i>
            </span>
          </span>
          <span class="truncate text-sm font-medium text-gray-700 dark:text-dark-200">
            {{ t('siteCustomization.headerLinks.itemLabel', { n: index + 1 }) }}
            {{ link.title }}
          </span>
        </div>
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
            @click="emit('remove', index)"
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
  </VueDraggable>
</template>

<script setup lang="ts">
import { VueDraggable } from 'vue-draggable-plus'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import Toggle from '@/components/common/Toggle.vue'
import SiteIconSelector from './SiteIconSelector.vue'
import {
  SITE_HEADER_NAV_LINK_TITLE_MAX_LENGTH,
  SITE_HEADER_NAV_LINK_URL_MAX_LENGTH,
  type SiteHeaderNavLink,
} from '@/types/site'

const { t } = useI18n()
const links = defineModel<SiteHeaderNavLink[]>({ required: true })
defineProps<{ saving: boolean }>()
const emit = defineEmits<{ remove: [index: number]; reorder: [] }>()

function moveLink(index: number, direction: -1 | 1) {
  const target = index + direction
  if (target < 0 || target >= links.value.length) {
    return
  }
  const list = links.value
  const current = list[index]
  list[index] = list[target]
  list[target] = current
  emit('reorder')
}
</script>
