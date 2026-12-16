<template>
  <div class="card" data-testid="site-footer-settings">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
        {{ t('siteCustomization.footer.title') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ t('siteCustomization.footer.description') }}
      </p>
    </div>

    <div class="space-y-5 p-6">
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
          v-if="!configured"
          class="rounded-lg border border-blue-200 bg-blue-50 px-4 py-3 text-sm text-blue-700 dark:border-blue-900/50 dark:bg-blue-900/20 dark:text-blue-300"
          data-testid="site-footer-unconfigured"
        >
          {{ t('siteCustomization.footer.unconfiguredHint') }}
        </div>

        <div
          v-if="errorMessage"
          class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300"
          data-testid="site-footer-error"
        >
          {{ errorMessage }}
        </div>

        <div>
          <div class="mb-1 flex items-center justify-between gap-2">
            <label class="text-sm font-medium text-gray-700 dark:text-dark-200">
              {{ t('siteCustomization.footer.brandLine') }}
            </label>
            <span class="text-xs text-gray-400 dark:text-dark-500">
              {{ textLength(form.brand_line) }} / {{ SITE_FOOTER_BRAND_MAX_LENGTH }}
            </span>
          </div>
          <input
            v-model="form.brand_line"
            type="text"
            class="input text-sm"
            :maxlength="SITE_FOOTER_BRAND_MAX_LENGTH"
            :placeholder="t('siteCustomization.footer.brandLinePlaceholder')"
            data-testid="site-footer-brand-line"
          />
        </div>

        <div>
          <div class="mb-1 flex items-center justify-between gap-2">
            <label class="text-sm font-medium text-gray-700 dark:text-dark-200">
              {{ t('siteCustomization.footer.copyrightLine') }}
            </label>
            <span class="text-xs text-gray-400 dark:text-dark-500">
              {{ textLength(form.copyright_line) }} / {{ SITE_FOOTER_COPYRIGHT_MAX_LENGTH }}
            </span>
          </div>
          <input
            v-model="form.copyright_line"
            type="text"
            class="input text-sm"
            :maxlength="SITE_FOOTER_COPYRIGHT_MAX_LENGTH"
            :placeholder="t('siteCustomization.footer.copyrightLinePlaceholder')"
            data-testid="site-footer-copyright-line"
          />
        </div>

        <div>
          <div class="mb-1 flex items-center justify-between gap-2">
            <label class="text-sm font-medium text-gray-700 dark:text-dark-200">
              {{ t('siteCustomization.footer.noticeLine') }}
            </label>
            <span class="text-xs text-gray-400 dark:text-dark-500">
              {{ textLength(form.notice_line) }} / {{ SITE_FOOTER_NOTICE_MAX_LENGTH }}
            </span>
          </div>
          <input
            v-model="form.notice_line"
            type="text"
            class="input text-sm"
            :maxlength="SITE_FOOTER_NOTICE_MAX_LENGTH"
            :placeholder="t('siteCustomization.footer.noticeLinePlaceholder')"
            data-testid="site-footer-notice-line"
          />
        </div>

        <div class="flex justify-end">
          <button
            type="button"
            class="btn btn-primary"
            :disabled="saving"
            data-testid="site-footer-save"
            @click="saveFooter"
          >
            {{ saving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getAdminFooter, saveAdminFooter } from '@/api/site'
import {
  SITE_FOOTER_BRAND_MAX_LENGTH,
  SITE_FOOTER_COPYRIGHT_MAX_LENGTH,
  SITE_FOOTER_NOTICE_MAX_LENGTH,
} from '@/types/site'
import { validateFooterConfig } from '@/features/site-customization/validation'
import { textLength } from '@/utils/customPages'
import { useAppStore } from '@/stores/app'
import { extractI18nErrorMessage } from '@/utils/apiError'

const emit = defineEmits<{
  saved: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const form = reactive({
  brand_line: '',
  copyright_line: '',
  notice_line: '',
})
const configured = ref(false)
const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const errorMessage = ref('')

async function loadFooter() {
  loading.value = true
  loadError.value = ''
  try {
    const response = await getAdminFooter()
    form.brand_line = response?.brand_line ?? ''
    form.copyright_line = response?.copyright_line ?? ''
    form.notice_line = response?.notice_line ?? ''
    configured.value = Boolean(response?.configured)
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

async function saveFooter() {
  errorMessage.value = ''
  const payload = {
    brand_line: form.brand_line.trim(),
    copyright_line: form.copyright_line.trim(),
    notice_line: form.notice_line.trim(),
  }
  const result = validateFooterConfig(payload)
  if (!result.valid) {
    errorMessage.value = t(result.error.messageKey, result.error.params ?? {})
    appStore.showError(errorMessage.value)
    return
  }

  saving.value = true
  try {
    const response = await saveAdminFooter(payload)
    form.brand_line = response?.brand_line ?? payload.brand_line
    form.copyright_line = response?.copyright_line ?? payload.copyright_line
    form.notice_line = response?.notice_line ?? payload.notice_line
    configured.value = Boolean(response?.configured)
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
  void loadFooter()
})
</script>
