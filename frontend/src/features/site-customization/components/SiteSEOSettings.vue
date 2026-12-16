<template>
  <div class="card" data-testid="site-seo-settings">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
        {{ t('siteCustomization.seo.title') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ t('siteCustomization.seo.description') }}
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
          data-testid="site-seo-unconfigured"
        >
          {{ t('siteCustomization.seo.unconfiguredHint') }}
        </div>

        <div
          v-if="errorMessage"
          class="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300"
          data-testid="site-seo-error"
        >
          {{ errorMessage }}
        </div>

        <div class="grid grid-cols-1 gap-5 md:grid-cols-2">
          <div class="md:col-span-2">
            <div class="mb-1 flex items-center justify-between gap-2">
              <label class="text-sm font-medium text-gray-700 dark:text-dark-200">
                {{ t('siteCustomization.seo.titleLabel') }}
              </label>
              <span class="text-xs text-gray-400 dark:text-dark-500">
                {{ textLength(form.title) }} / {{ SITE_SEO_TITLE_MAX_LENGTH }}
              </span>
            </div>
            <input
              v-model="form.title"
              type="text"
              class="input text-sm"
              :maxlength="SITE_SEO_TITLE_MAX_LENGTH"
              :placeholder="t('siteCustomization.seo.titlePlaceholder')"
              data-testid="site-seo-title"
            />
          </div>

          <div class="md:col-span-2">
            <div class="mb-1 flex items-center justify-between gap-2">
              <label class="text-sm font-medium text-gray-700 dark:text-dark-200">
                {{ t('siteCustomization.seo.descriptionLabel') }}
              </label>
              <span class="text-xs text-gray-400 dark:text-dark-500">
                {{ textLength(form.description) }} / {{ SITE_SEO_DESCRIPTION_MAX_LENGTH }}
              </span>
            </div>
            <input
              v-model="form.description"
              type="text"
              class="input text-sm"
              :maxlength="SITE_SEO_DESCRIPTION_MAX_LENGTH"
              :placeholder="t('siteCustomization.seo.descriptionPlaceholder')"
              data-testid="site-seo-description"
            />
          </div>

          <div class="md:col-span-2">
            <div class="mb-1 flex items-center justify-between gap-2">
              <label class="text-sm font-medium text-gray-700 dark:text-dark-200">
                {{ t('siteCustomization.seo.keywordsLabel') }}
              </label>
              <span class="text-xs text-gray-400 dark:text-dark-500">
                {{ textLength(form.keywords) }} / {{ SITE_SEO_KEYWORDS_MAX_LENGTH }}
              </span>
            </div>
            <input
              v-model="form.keywords"
              type="text"
              class="input text-sm"
              :maxlength="SITE_SEO_KEYWORDS_MAX_LENGTH"
              :placeholder="t('siteCustomization.seo.keywordsPlaceholder')"
              data-testid="site-seo-keywords"
            />
          </div>

          <div>
            <div class="mb-1 flex items-center justify-between gap-2">
              <label class="text-sm font-medium text-gray-700 dark:text-dark-200">
                {{ t('siteCustomization.seo.titleEnLabel') }}
              </label>
              <span class="text-xs text-gray-400 dark:text-dark-500">
                {{ textLength(form.title_en) }} / {{ SITE_SEO_TITLE_EN_MAX_LENGTH }}
              </span>
            </div>
            <input
              v-model="form.title_en"
              type="text"
              class="input text-sm"
              :maxlength="SITE_SEO_TITLE_EN_MAX_LENGTH"
              :placeholder="t('siteCustomization.seo.titleEnPlaceholder')"
              data-testid="site-seo-title-en"
            />
          </div>

          <div>
            <div class="mb-1 flex items-center justify-between gap-2">
              <label class="text-sm font-medium text-gray-700 dark:text-dark-200">
                {{ t('siteCustomization.seo.descriptionEnLabel') }}
              </label>
              <span class="text-xs text-gray-400 dark:text-dark-500">
                {{ textLength(form.description_en) }} / {{ SITE_SEO_DESCRIPTION_EN_MAX_LENGTH }}
              </span>
            </div>
            <input
              v-model="form.description_en"
              type="text"
              class="input text-sm"
              :maxlength="SITE_SEO_DESCRIPTION_EN_MAX_LENGTH"
              :placeholder="t('siteCustomization.seo.descriptionEnPlaceholder')"
              data-testid="site-seo-description-en"
            />
          </div>

          <div class="md:col-span-2">
            <label class="mb-2 block text-sm font-medium text-gray-700 dark:text-dark-200">
              {{ t('siteCustomization.seo.ogImage') }}
            </label>
            <SiteImageField
              :model-value="form.og_image_id"
              purpose="seo_og"
              :hint="t('siteCustomization.seo.ogImageHint')"
              @update:model-value="form.og_image_id = $event"
            />
          </div>
        </div>

        <div class="flex justify-end">
          <button
            type="button"
            class="btn btn-primary"
            :disabled="saving"
            data-testid="site-seo-save"
            @click="saveSEO"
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
import SiteImageField from '@/features/site-customization/components/SiteImageField.vue'
import { getAdminSEO, saveAdminSEO } from '@/api/site'
import {
  SITE_SEO_DESCRIPTION_EN_MAX_LENGTH,
  SITE_SEO_DESCRIPTION_MAX_LENGTH,
  SITE_SEO_KEYWORDS_MAX_LENGTH,
  SITE_SEO_TITLE_EN_MAX_LENGTH,
  SITE_SEO_TITLE_MAX_LENGTH,
} from '@/types/site'
import { validateSEOConfig } from '@/features/site-customization/validation'
import { textLength } from '@/utils/customPages'
import { useAppStore } from '@/stores/app'
import { extractI18nErrorMessage } from '@/utils/apiError'

const emit = defineEmits<{
  saved: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const form = reactive({
  title: '',
  description: '',
  keywords: '',
  title_en: '',
  description_en: '',
  og_image_id: null as number | null,
})
const configured = ref(false)
const loading = ref(true)
const saving = ref(false)
const loadError = ref('')
const errorMessage = ref('')

async function loadSEO() {
  loading.value = true
  loadError.value = ''
  try {
    const response = await getAdminSEO()
    form.title = response?.title ?? ''
    form.description = response?.description ?? ''
    form.keywords = response?.keywords ?? ''
    form.title_en = response?.title_en ?? ''
    form.description_en = response?.description_en ?? ''
    form.og_image_id =
      typeof response?.og_image_id === 'number' && response.og_image_id > 0
        ? response.og_image_id
        : null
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

async function saveSEO() {
  errorMessage.value = ''
  const payload = {
    title: form.title.trim(),
    description: form.description.trim(),
    keywords: form.keywords.trim(),
    title_en: form.title_en.trim(),
    description_en: form.description_en.trim(),
    og_image_id: form.og_image_id ?? 0,
  }
  const result = validateSEOConfig(payload)
  if (!result.valid) {
    errorMessage.value = t(result.error.messageKey, result.error.params ?? {})
    appStore.showError(errorMessage.value)
    return
  }

  saving.value = true
  try {
    const response = await saveAdminSEO(payload)
    form.title = response?.title ?? payload.title
    form.description = response?.description ?? payload.description
    form.keywords = response?.keywords ?? payload.keywords
    form.title_en = response?.title_en ?? payload.title_en
    form.description_en = response?.description_en ?? payload.description_en
    form.og_image_id =
      typeof response?.og_image_id === 'number' && response.og_image_id > 0
        ? response.og_image_id
        : null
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
  void loadSEO()
})
</script>
