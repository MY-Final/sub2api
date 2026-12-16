<template>
  <section class="card" data-testid="daily-usage-report-card">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-medium text-gray-900 dark:text-white">{{ copy.title }}</h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ copy.description }}</p>
    </div>
    <div class="space-y-4 px-6 py-6">
      <p v-if="error" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-900/20 dark:text-red-400">
        {{ error }}
      </p>
      <div class="flex items-center justify-between gap-4">
        <div>
          <p class="text-sm font-medium text-gray-900 dark:text-white">{{ copy.switchLabel }}</p>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ copy.switchHint }}</p>
        </div>
        <label class="relative inline-flex cursor-pointer items-center">
          <input
            data-testid="daily-usage-report-toggle"
            type="checkbox"
            class="peer sr-only"
            :checked="enabled"
            :disabled="loading || saving || !preferences"
            @change="handleToggle"
          />
          <span
            class="h-6 w-11 rounded-full bg-gray-200 peer-checked:bg-primary-600 peer-disabled:cursor-not-allowed peer-disabled:opacity-60 dark:bg-dark-700"
          />
          <span
            class="pointer-events-none absolute left-0.5 top-0.5 h-5 w-5 rounded-full bg-white transition-transform peer-checked:translate-x-5"
          />
        </label>
      </div>

      <div class="rounded-lg bg-gray-50 px-4 py-3 text-sm text-gray-600 dark:bg-dark-800/60 dark:text-gray-300">
        <p>{{ copy.windowNote }}</p>
        <div class="mt-2">
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ copy.recipientsLabel }}</p>
          <p v-if="recipients.length" class="mt-1 break-all text-sm">
            {{ recipients.join(', ') }}
          </p>
          <p v-else class="mt-1 text-xs text-amber-600 dark:text-amber-400">
            {{ copy.noRecipient }}
          </p>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDailyUsageReportPreference } from '@/features/usage-report/useDailyUsageReportPreference'

const { t } = useI18n()
const { preferences, loading, saving, error, load, setEnabled } = useDailyUsageReportPreference()

const copy = computed(() => ({
  title: t('profile.dailyUsageReport.title'),
  description: t('profile.dailyUsageReport.description'),
  switchLabel: t('profile.dailyUsageReport.switchLabel'),
  switchHint: t('profile.dailyUsageReport.switchHint'),
  windowNote: t('profile.dailyUsageReport.windowNote'),
  recipientsLabel: t('profile.dailyUsageReport.recipientsLabel'),
  noRecipient: t('profile.dailyUsageReport.noRecipient'),
}))

const enabled = computed(() => preferences.value?.usage_report_enabled ?? false)
const recipients = computed(() => preferences.value?.email_binding_prompt.verified_emails ?? [])

async function handleToggle(event: Event) {
  const input = event.target as HTMLInputElement
  const ok = await setEnabled(input.checked)
  if (!ok) {
    input.checked = enabled.value
  }
}

onMounted(load)
</script>
