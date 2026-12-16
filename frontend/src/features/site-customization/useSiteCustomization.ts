import { computed, getCurrentInstance } from 'vue'
import { getActivePinia, type Pinia } from 'pinia'
import { useSiteCustomizationStore } from '@/stores/siteCustomization'
import {
  createDefaultSiteFooterConfig,
  createDefaultSiteSEOConfig,
  type SiteContactEntry,
  type SiteFooterConfig,
  type SiteHeaderNavLink,
  type SiteSEOConfig,
} from '@/types/site'

function resolveActivePinia(): Pinia | null {
  const currentInstance = getCurrentInstance()
  if (currentInstance) {
    const installed = currentInstance.appContext.config.globalProperties.$pinia as
      | Pinia
      | undefined
    return installed ?? null
  }
  return getActivePinia() ?? null
}

export function useSiteCustomization() {
  const pinia = resolveActivePinia()
  const store = pinia ? useSiteCustomizationStore(pinia) : null

  return {
    contactEntries: computed<SiteContactEntry[]>(() => store?.enabledContactEntries ?? []),
    headerLinks: computed<SiteHeaderNavLink[]>(() => store?.publicHeaderLinks ?? []),
    footer: computed<SiteFooterConfig>(() => store?.footer ?? createDefaultSiteFooterConfig()),
    seo: computed<SiteSEOConfig>(() => store?.seo ?? createDefaultSiteSEOConfig()),
    loaded: computed(() => store?.loaded ?? false),
    fetchSiteCustomization: (force = false): Promise<void> => {
      if (!store) {
        return Promise.resolve()
      }
      return force
        ? store.refreshPublicSiteCustomization()
        : store.fetchPublicSiteCustomization()
    },
  }
}
