import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import * as siteAPI from '@/api/site'
import { useAppStore } from '@/stores/app'
import {
  createDefaultSiteFooterConfig,
  createDefaultSiteSEOConfig,
  type SiteContactEntry,
  type SiteFooterConfig,
  type SiteHeaderNavLink,
  type SitePublicSettings,
  type SiteSEOConfig,
} from '@/types/site'
import { normalizeCustomPageMaxItems } from '@/utils/customPages'

function normalizeContactEntries(value: unknown): SiteContactEntry[] {
  if (!Array.isArray(value)) {
    return []
  }
  return value
    .filter((item): item is SiteContactEntry => Boolean(item) && typeof item === 'object')
    .map((item) => ({
      id: String(item.id ?? ''),
      type: item.type === 'link' ? 'link' : 'text',
      label: String(item.label ?? ''),
      value: String(item.value ?? ''),
      qr_image_id:
        typeof item.qr_image_id === 'number' && Number.isFinite(item.qr_image_id)
          ? item.qr_image_id
          : null,
      sort_order: Number.isFinite(item.sort_order) ? item.sort_order : 0,
      enabled: item.enabled !== false,
    }))
}

function normalizeHeaderLinks(value: unknown): SiteHeaderNavLink[] {
  if (!Array.isArray(value)) {
    return []
  }
  return value
    .filter((item): item is SiteHeaderNavLink => Boolean(item) && typeof item === 'object')
    .map((item) => ({
      id: String(item.id ?? ''),
      title: String(item.title ?? ''),
      url: String(item.url ?? ''),
      icon: String(item.icon ?? ''),
      open_in_new_tab: Boolean(item.open_in_new_tab),
      public_visible: item.public_visible !== false,
      sort_order: Number.isFinite(item.sort_order) ? item.sort_order : 0,
      enabled: item.enabled !== false,
    }))
}

function normalizeFooter(value: SiteFooterConfig | null | undefined): SiteFooterConfig {
  if (!value || typeof value !== 'object') {
    return createDefaultSiteFooterConfig()
  }
  const brandLine = String(value.brand_line ?? '')
  const copyrightLine = String(value.copyright_line ?? '')
  const noticeLine = String(value.notice_line ?? '')
  return {
    configured:
      Boolean(value.configured) ||
      brandLine.trim().length > 0 ||
      copyrightLine.trim().length > 0 ||
      noticeLine.trim().length > 0,
    brand_line: brandLine,
    copyright_line: copyrightLine,
    notice_line: noticeLine,
  }
}

function normalizeSEO(value: SiteSEOConfig | null | undefined): SiteSEOConfig {
  if (!value || typeof value !== 'object') {
    return createDefaultSiteSEOConfig()
  }
  const ogImageId = Number.isFinite(value.og_image_id) ? value.og_image_id : 0
  return {
    configured:
      Boolean(value.configured) ||
      Boolean(value.title?.trim()) ||
      Boolean(value.description?.trim()) ||
      Boolean(value.keywords?.trim()) ||
      Boolean(value.title_en?.trim()) ||
      Boolean(value.description_en?.trim()) ||
      ogImageId > 0,
    title: String(value.title ?? ''),
    description: String(value.description ?? ''),
    keywords: String(value.keywords ?? ''),
    title_en: String(value.title_en ?? ''),
    description_en: String(value.description_en ?? ''),
    og_image_id: ogImageId,
    og_image_url: String(value.og_image_url ?? ''),
  }
}

export const useSiteCustomizationStore = defineStore('siteCustomization', () => {
  const contactEntries = ref<SiteContactEntry[]>([])
  const headerLinks = ref<SiteHeaderNavLink[]>([])
  const footer = ref<SiteFooterConfig>(createDefaultSiteFooterConfig())
  const seo = ref<SiteSEOConfig>(createDefaultSiteSEOConfig())
  const loaded = ref(false)
  const loading = ref(false)

  let inFlightRequest: Promise<void> | null = null

  const appStore = useAppStore()

  const enabledContactEntries = computed(() =>
    contactEntries.value
      .filter((entry) => entry.enabled !== false)
      .slice()
      .sort((a, b) => a.sort_order - b.sort_order),
  )

  const publicHeaderLinks = computed(() =>
    headerLinks.value
      .filter((link) => link.enabled !== false && link.public_visible !== false)
      .slice()
      .sort((a, b) => a.sort_order - b.sort_order),
  )

  const customPageMaxItems = computed(() => {
    const settings = appStore.cachedPublicSettings as SitePublicSettings | null
    return normalizeCustomPageMaxItems(settings?.custom_page_max_items)
  })

  async function loadPublicContactEntries(): Promise<void> {
    try {
      const response = await siteAPI.getPublicContactEntries()
      contactEntries.value = normalizeContactEntries(response?.items)
    } catch {
      // Public customization is optional; keep current state on failure.
    }
  }

  async function loadPublicHeaderLinks(): Promise<void> {
    try {
      const response = await siteAPI.getPublicHeaderLinks()
      headerLinks.value = normalizeHeaderLinks(response?.items)
    } catch {
      // Public customization is optional; keep current state on failure.
    }
  }

  async function loadPublicFooter(): Promise<void> {
    try {
      const response = await siteAPI.getPublicFooter()
      footer.value = normalizeFooter(response)
    } catch {
      // Public customization is optional; keep current state on failure.
    }
  }

  async function loadPublicSEO(): Promise<void> {
    try {
      const response = await siteAPI.getPublicSEO()
      seo.value = normalizeSEO(response)
    } catch {
      // Public customization is optional; keep current state on failure.
    }
  }

  function fetchPublicSiteCustomization(force = false): Promise<void> {
    if (inFlightRequest) {
      return inFlightRequest
    }
    if (loaded.value && !force) {
      return Promise.resolve()
    }
    loading.value = true
    const request = Promise.all([
      loadPublicContactEntries(),
      loadPublicHeaderLinks(),
      loadPublicFooter(),
      loadPublicSEO(),
    ])
      .then(() => {
        loaded.value = true
      })
      .finally(() => {
        if (inFlightRequest === request) {
          inFlightRequest = null
          loading.value = false
        }
      })
    inFlightRequest = request
    return request
  }

  function refreshPublicSiteCustomization(): Promise<void> {
    return fetchPublicSiteCustomization(true)
  }

  function reset(): void {
    contactEntries.value = []
    headerLinks.value = []
    footer.value = createDefaultSiteFooterConfig()
    seo.value = createDefaultSiteSEOConfig()
    loaded.value = false
    loading.value = false
    inFlightRequest = null
  }

  return {
    contactEntries,
    headerLinks,
    footer,
    seo,
    loaded,
    loading,
    enabledContactEntries,
    publicHeaderLinks,
    customPageMaxItems,
    fetchPublicSiteCustomization,
    refreshPublicSiteCustomization,
    reset,
  }
})
