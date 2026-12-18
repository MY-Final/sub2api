<template>
  <nav
    class="sticky top-[4.75rem] z-20 flex items-center gap-2 rounded-xl border border-gray-200 bg-white p-2 shadow-sm dark:border-dark-700 dark:bg-dark-900 xl:max-h-[calc(100dvh-6rem)] xl:flex-col xl:items-stretch"
    :aria-label="t('admin.settings.title')"
  >
    <select
      class="input min-w-0 flex-1 xl:hidden"
      :value="active"
      :aria-label="t('admin.settings.title')"
      @change="selectSettingsTab(($event.target as HTMLSelectElement).value as SettingsTab)"
    >
      <option v-for="tab in settingsTabs" :key="tab.key" :value="tab.key">
        {{ t('admin.settings.tabs.' + tab.key) }}
      </option>
    </select>
    <div class="hidden min-h-0 space-y-1 overflow-y-auto xl:block">
      <button
        v-for="tab in settingsTabs"
        :id="'settings-tab-' + tab.key"
        :key="tab.key"
        type="button"
        class="flex w-full items-center gap-3 rounded-lg px-3 py-3 text-left text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-500"
        :class="active === tab.key
          ? 'bg-teal-50 text-teal-800 dark:bg-teal-400/10 dark:text-teal-300'
          : 'text-gray-600 hover:bg-gray-100 dark:text-dark-200 dark:hover:bg-dark-800'"
        :aria-current="active === tab.key ? 'page' : undefined"
        @click="selectSettingsTab(tab.key)"
        @keydown="handleSettingsTabKeydown($event, tab.key)"
      >
        <Icon :name="tab.icon" size="md" class="shrink-0" />
        <span class="[overflow-wrap:anywhere]">{{ t('admin.settings.tabs.' + tab.key) }}</span>
      </button>
    </div>
  </nav>
</template>

<script lang="ts">
const settingsTabs = [
  { key: "general", icon: "home" },
  { key: "site", icon: "globe" },
  { key: "customMenu", icon: "menu" },
  { key: "agreement", icon: "document" },
  { key: "features", icon: "bolt" },
  { key: "affiliate", icon: "gift" },
  { key: "security", icon: "shield" },
  { key: "users", icon: "user" },
  { key: "gateway", icon: "server" },
  { key: "payment", icon: "creditCard" },
  { key: "email", icon: "mail" },
  { key: "backup", icon: "database" },
] as const;
export type SettingsTab = (typeof settingsTabs)[number]['key']
</script>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ active: SettingsTab }>()
const emit = defineEmits<{ select: [tab: SettingsTab] }>()
const { t } = useI18n()

function selectSettingsTab(tab: SettingsTab) {
  emit('select', tab)
}

const settingsTabKeyboardActions = {
  ArrowLeft: -1,
  ArrowUp: -1,
  ArrowRight: 1,
  ArrowDown: 1,
  Home: "first",
  End: "last",
} as const;

function focusSettingsTab(tab: SettingsTab): void {
  window.requestAnimationFrame(() => {
    document.getElementById(`settings-tab-${tab}`)?.focus();
  });
}

function handleSettingsTabKeydown(event: KeyboardEvent, tab: SettingsTab): void {
  const action =
    settingsTabKeyboardActions[
      event.key as keyof typeof settingsTabKeyboardActions
    ];
  if (action === undefined) {
    return;
  }

  event.preventDefault();
  const currentIndex = settingsTabs.findIndex((item) => item.key === tab);
  let nextIndex = currentIndex < 0 ? 0 : currentIndex;

  if (action === "first") {
    nextIndex = 0;
  } else if (action === "last") {
    nextIndex = settingsTabs.length - 1;
  } else {
    nextIndex =
      (nextIndex + action + settingsTabs.length) % settingsTabs.length;
  }

  const nextTab = settingsTabs[nextIndex]?.key;
  if (!nextTab) {
    return;
  }

  selectSettingsTab(nextTab);
  focusSettingsTab(nextTab);
}
</script>
