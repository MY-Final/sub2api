import { SITE_ICON_NAMES, type SiteIconName } from '@/types/site'

export type TranslateFn = (key: string) => string

export interface SiteIconOption {
  name: SiteIconName
  labelKey: string
}

export const SITE_ICON_OPTIONS: SiteIconOption[] = SITE_ICON_NAMES.map((name) => ({
  name,
  labelKey: `siteCustomization.icons.labels.${name}`,
}))

export function resolveSiteIconLabel(
  name: string,
  translate: TranslateFn,
): string {
  if (!name) {
    return ''
  }
  const labelKey = `siteCustomization.icons.labels.${name}`
  const translated = translate(labelKey)
  if (!translated || translated === labelKey) {
    return name
  }
  return translated
}

export function filterSiteIcons(query: string, translate: TranslateFn): SiteIconOption[] {
  const normalizedQuery = query.trim().toLowerCase()
  if (!normalizedQuery) {
    return SITE_ICON_OPTIONS
  }
  return SITE_ICON_OPTIONS.filter((option) => {
    if (option.name.toLowerCase().includes(normalizedQuery)) {
      return true
    }
    return resolveSiteIconLabel(option.name, translate).toLowerCase().includes(normalizedQuery)
  })
}
