<template>
  <section ref="editor" class="card text-sm text-gray-700 dark:text-dark-200">
    <header class="flex flex-wrap items-center justify-between gap-4 px-5 py-5 sm:px-6">
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-3">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('admin.settings.customMenu.title') }}</h2>
          <span class="rounded-md bg-gray-100 px-2 py-1 text-xs tabular-nums dark:bg-dark-700" :title="limitHint">
            {{ items.length }} / {{ limit }}
          </span>
        </div>
        <p class="mt-1 leading-6 text-gray-500 dark:text-dark-300">{{ t('admin.settings.customMenu.description') }}</p>
      </div>
      <button type="button" class="btn btn-secondary shrink-0 gap-2" :disabled="items.length >= limit" :title="limitHint" @click="add">
        <Icon name="plus" size="sm" />{{ t('admin.settings.customMenu.add') }}
      </button>
    </header>

    <div v-if="!items.length" class="mx-5 mb-5 flex items-center gap-4 rounded-xl border border-dashed border-gray-300 bg-gray-50/70 p-5 dark:border-dark-600 dark:bg-dark-900/40 sm:mx-6">
      <PanelsTopLeft class="shrink-0 text-gray-400" :size="30" />
      <div>
        <p class="font-medium">{{ t('admin.settings.customMenu.empty') }}</p>
        <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-dark-300">{{ t('admin.settings.customMenu.namePlaceholder') }}</p>
      </div>
    </div>
    <VueDraggable
      v-else
      v-model="items"
      :animation="180"
      handle=".menu-grip"
      ghost-class="opacity-40"
      class="space-y-3 px-5 pb-5 sm:px-6"
      @end="reindex"
    >
      <article v-for="(item, index) in items" :key="item.id || index" class="rounded-xl border border-gray-200 bg-white dark:border-dark-600 dark:bg-dark-800">
        <div class="flex items-center gap-2 p-3">
          <span v-if="items.length > 1" class="menu-grip cursor-grab touch-none p-1 text-gray-400 active:cursor-grabbing" :title="t('admin.users.attributes.dragToReorder')">
            <GripVertical :size="18" />
          </span>
          <button type="button" class="flex min-w-0 flex-1 items-center gap-3 text-left" :aria-expanded="expanded === item" @click="expanded = expanded === item ? null : item">
            <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary-50 text-primary-600 dark:bg-primary-500/10 dark:text-primary-300">
              <Icon v-if="item.icon_name && isAllowedSiteIconName(item.icon_name)" :name="item.icon_name" size="md" />
              <span v-else-if="item.icon_svg" class="h-5 w-5 [&_svg]:h-full [&_svg]:w-full" v-html="sanitizeSvg(item.icon_svg)"></span>
              <Icon v-else name="globe" size="md" />
            </span>
            <span class="min-w-0">
              <span class="block truncate font-semibold text-gray-900 dark:text-white">{{ item.label.trim() || t('admin.settings.customMenu.itemLabel', { n: index + 1 }) }}</span>
              <span class="block truncate text-xs text-gray-500 dark:text-dark-300">{{ item.url || t('admin.settings.customMenu.urlPlaceholder') }}</span>
            </span>
            <Icon v-if="item.external_embed" name="externalLink" size="xs" class="shrink-0" data-testid="custom-menu-external-embed-badge" />
            <span class="ml-auto hidden shrink-0 rounded-md bg-gray-100 px-2 py-1 text-xs dark:bg-dark-700 sm:block">
              {{ t(item.visibility === 'admin' ? 'admin.settings.customMenu.visibilityAdmin' : 'admin.settings.customMenu.visibilityUser') }}
            </span>
            <Icon name="chevronDown" size="sm" class="shrink-0 transition-transform" :class="{ 'rotate-180': expanded === item }" />
          </button>
          <div class="flex shrink-0 items-center border-l border-gray-200 pl-1 dark:border-dark-600">
            <button v-if="index > 0" type="button" class="action" :title="t('admin.settings.customMenu.moveUp')" @click="move(index, -1)"><Icon name="arrowUp" size="sm" /></button>
            <button v-if="index < items.length - 1" type="button" class="action" :title="t('admin.settings.customMenu.moveDown')" @click="move(index, 1)"><Icon name="arrowDown" size="sm" /></button>
            <button type="button" class="action text-red-500" :title="t('admin.settings.customMenu.remove')" @click="remove(index)"><Icon name="trash" size="sm" /></button>
          </div>
        </div>
        <div v-show="expanded === item" class="grid gap-4 border-t border-gray-100 p-4 dark:border-dark-700 md:grid-cols-3">
          <label class="min-w-0">
            <span class="input-label">{{ t('admin.settings.customMenu.name') }}</span>
            <input v-model="item.label" data-menu-name class="input" maxlength="50" :placeholder="t('admin.settings.customMenu.namePlaceholder')" />
          </label>
          <label class="min-w-0 md:col-span-2">
            <span class="input-label">{{ t('admin.settings.customMenu.url') }}</span>
            <input v-model="item.url" type="url" class="input" :placeholder="t('admin.settings.customMenu.urlPlaceholder')" />
          </label>
          <div class="min-w-0">
            <span class="input-label">{{ t('admin.settings.customMenu.iconName') }}</span>
            <SiteIconSelector :model-value="item.icon_name ?? ''" @update:model-value="item.icon_name = $event" />
          </div>
          <label class="min-w-0">
            <span class="input-label">{{ t('admin.settings.customMenu.visibility') }}</span>
            <select v-model="item.visibility" class="input">
              <option value="user">{{ t('admin.settings.customMenu.visibilityUser') }}</option>
              <option value="admin">{{ t('admin.settings.customMenu.visibilityAdmin') }}</option>
            </select>
          </label>
          <div class="flex flex-col justify-center gap-3">
            <label class="flex cursor-pointer items-center justify-between gap-2" :title="t('admin.settings.customMenu.externalEmbedHint')">
              {{ t('admin.settings.customMenu.externalEmbed') }}
              <input v-model="item.external_embed" type="checkbox" role="switch" class="switch" data-testid="custom-menu-external-embed" />
            </label>
            <label class="flex cursor-pointer items-center justify-between gap-2">
              {{ t('admin.settings.customMenu.hideOpenButton') }}
              <input v-model="item.hide_open_button" type="checkbox" role="switch" class="switch" data-testid="custom-menu-hide-open-button" />
            </label>
          </div>
          <details class="md:col-span-3">
            <summary class="cursor-pointer text-gray-500 dark:text-dark-300">{{ t('admin.settings.customMenu.iconSvg') }}</summary>
            <p class="my-2 text-xs text-gray-500 dark:text-dark-300">{{ t('admin.settings.customMenu.iconNameHint') }}</p>
            <ImageUpload v-model="item.icon_svg" mode="svg" size="sm" :upload-label="t('admin.settings.customMenu.uploadSvg')" :remove-label="t('admin.settings.customMenu.removeSvg')" />
          </details>
        </div>
      </article>
    </VueDraggable>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { GripVertical, PanelsTopLeft } from '@lucide/vue'
import { VueDraggable } from 'vue-draggable-plus'
import Icon from '@/components/icons/Icon.vue'
import ImageUpload from '@/components/common/ImageUpload.vue'
import SiteIconSelector from './SiteIconSelector.vue'
import { isAllowedSiteIconName, type SiteCustomMenuItem } from '@/types/site'
import { sanitizeSvg } from '@/utils/sanitize'

const items = defineModel<SiteCustomMenuItem[]>({ required: true })
const props = defineProps<{ limit: number }>()
const emit = defineEmits<{ add: [] }>()
const { t } = useI18n()
const editor = shallowRef<HTMLElement | null>(null)
const expanded = shallowRef<SiteCustomMenuItem | null>(null)
const limitHint = computed(() => t('admin.settings.customMenu.maxItemsHint', {
  current: items.value.length,
  max: props.limit,
}))

async function add() {
  if (items.value.length >= props.limit) return
  emit('add')
  await nextTick()
  expanded.value = items.value[items.value.length - 1]
  await nextTick()
  editor.value?.querySelector<HTMLInputElement>('article:last-child [data-menu-name]')?.focus()
}

function reindex() {
  items.value.forEach((item, index) => { item.sort_order = index })
}

function move(index: number, direction: -1 | 1) {
  const [item] = items.value.splice(index, 1)
  items.value.splice(index + direction, 0, item)
  reindex()
}

function remove(index: number) {
  if (expanded.value === items.value[index]) expanded.value = null
  items.value.splice(index, 1)
  reindex()
}
</script>

<style scoped>
.action {
  @apply rounded-md p-2 hover:bg-gray-100 dark:hover:bg-dark-700;
}

.switch {
  @apply relative h-5 w-9 shrink-0 cursor-pointer appearance-none rounded-full bg-gray-200 transition-colors checked:bg-primary-600 dark:bg-dark-600 dark:checked:bg-primary-500;
}

.switch::after {
  content: '';
  @apply absolute left-0.5 top-0.5 h-4 w-4 rounded-full bg-white shadow-sm transition-transform;
}

.switch:checked::after {
  @apply translate-x-4;
}
</style>
