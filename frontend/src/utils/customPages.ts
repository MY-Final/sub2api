import { isAllowedSiteIconName, type SiteCustomMenuItem } from '@/types/site'

export const CUSTOM_PAGE_MAX_ITEMS_DEFAULT = 20
export const CUSTOM_PAGE_MAX_ITEMS_MIN = 1
export const CUSTOM_PAGE_MAX_ITEMS_MAX = 100
export const CUSTOM_PAGE_ID_MAX_LENGTH = 32
export const CUSTOM_PAGE_LABEL_MAX_LENGTH = 50
export const CUSTOM_PAGE_URL_MAX_LENGTH = 2048
export const CUSTOM_PAGE_SLUG_MAX_LENGTH = 128
export const CUSTOM_PAGE_ICON_SVG_MAX_BYTES = 10 * 1024

export type CustomPageValidationCode =
  | 'maxItems'
  | 'limit'
  | 'id'
  | 'label'
  | 'url'
  | 'urlDuplicate'
  | 'slug'
  | 'slugDuplicate'
  | 'icon'
  | 'iconSvg'
  | 'visibility'

export interface CustomPageValidationError {
  code: CustomPageValidationCode
  index?: number
  messageKey: string
  params?: Record<string, string | number>
}

export interface CustomPageValidationSuccess {
  valid: true
  items: SiteCustomMenuItem[]
}

export interface CustomPageValidationFailure {
  valid: false
  error: CustomPageValidationError
}

export type CustomPageValidationResult =
  | CustomPageValidationSuccess
  | CustomPageValidationFailure

export interface SiteHttpUrlResult {
  ok: true
  url: string
  duplicateKey: string
}

export interface SiteHttpUrlFailure {
  ok: false
}

export type SiteHttpUrlParseResult = SiteHttpUrlResult | SiteHttpUrlFailure

export interface CustomPageUrlResult {
  ok: true
  url: string
  duplicateKey: string
}

export interface CustomPageUrlFailure {
  ok: false
}

export type CustomPageUrlParseResult = CustomPageUrlResult | CustomPageUrlFailure

const CUSTOM_PAGE_ID_PATTERN = /^[A-Za-z0-9_-]+$/

export function hasControlCharacters(value: string): boolean {
  for (let index = 0; index < value.length; index += 1) {
    const code = value.charCodeAt(index)
    if (code <= 0x1f || (code >= 0x7f && code <= 0x9f)) {
      return true
    }
  }
  return false
}

export function textLength(value: string): number {
  return Array.from(value).length
}

export function byteLength(value: string): number {
  if (typeof TextEncoder !== 'undefined') {
    return new TextEncoder().encode(value).length
  }
  return value.length
}

export function isValidCustomPageMaxItems(value: unknown): value is number {
  return (
    typeof value === 'number' &&
    Number.isInteger(value) &&
    value >= CUSTOM_PAGE_MAX_ITEMS_MIN &&
    value <= CUSTOM_PAGE_MAX_ITEMS_MAX
  )
}

export function normalizeCustomPageMaxItems(value: unknown): number {
  if (typeof value === 'string' && /^\d+$/.test(value.trim())) {
    const parsed = Number(value.trim())
    return isValidCustomPageMaxItems(parsed) ? parsed : CUSTOM_PAGE_MAX_ITEMS_DEFAULT
  }
  return isValidCustomPageMaxItems(value) ? value : CUSTOM_PAGE_MAX_ITEMS_DEFAULT
}

export function parseSiteHttpUrl(raw: string): SiteHttpUrlParseResult {
  if (typeof raw !== 'string' || !raw || hasControlCharacters(raw)) {
    return { ok: false }
  }
  const trimmed = raw.trim()
  if (!trimmed) {
    return { ok: false }
  }
  try {
    const parsed = new URL(trimmed)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
      return { ok: false }
    }
    if (!parsed.hostname) {
      return { ok: false }
    }
    if (parsed.username || parsed.password) {
      return { ok: false }
    }
    return {
      ok: true,
      url: trimmed,
      duplicateKey: parsed.href,
    }
  } catch {
    return { ok: false }
  }
}

export function parseCustomPageUrl(raw: string): CustomPageUrlParseResult {
  if (typeof raw !== 'string' || hasControlCharacters(raw)) {
    return { ok: false }
  }
  const trimmed = raw.trim()
  if (!trimmed || textLength(trimmed) > CUSTOM_PAGE_URL_MAX_LENGTH) {
    return { ok: false }
  }
  if (trimmed.startsWith('md:')) {
    const slug = trimmed.slice(3).trim()
    if (!slug || hasControlCharacters(slug)) {
      return { ok: false }
    }
    return {
      ok: true,
      url: `md:${slug}`,
      duplicateKey: `md:${slug.toLowerCase()}`,
    }
  }
  const parsed = parseSiteHttpUrl(trimmed)
  if (!parsed.ok) {
    return { ok: false }
  }
  return parsed
}

export function getCustomPageUrlDuplicateKey(raw: string): string | null {
  const parsed = parseCustomPageUrl(raw)
  return parsed.ok ? parsed.duplicateKey : null
}

function failure(
  code: CustomPageValidationCode,
  messageKey: string,
  index?: number,
  params?: Record<string, string | number>,
): CustomPageValidationFailure {
  return {
    valid: false,
    error: {
      code,
      index,
      messageKey,
      ...(params ? { params } : {}),
    },
  }
}

export function validateCustomPageItems(
  items: SiteCustomMenuItem[],
  maxItems: unknown,
): CustomPageValidationResult {
  if (!isValidCustomPageMaxItems(maxItems)) {
    return failure('maxItems', 'siteCustomization.errors.customPageMaxItemsInvalid')
  }
  if (items.length > maxItems) {
    return failure('limit', 'siteCustomization.errors.customPageLimitExceeded', undefined, {
      max: maxItems,
    })
  }

  const normalizedItems: SiteCustomMenuItem[] = []
  const seenIds = new Set<string>()
  const seenUrls = new Set<string>()
  const seenSlugs = new Set<string>()

  for (let index = 0; index < items.length; index += 1) {
    const item = items[index]
    const n = index + 1
    if (hasControlCharacters(item.id ?? '')) {
      return failure('id', 'siteCustomization.errors.customPageIdInvalid', index, { n })
    }
    const id = (item.id ?? '').trim()
    if (id) {
      if (textLength(id) > CUSTOM_PAGE_ID_MAX_LENGTH || !CUSTOM_PAGE_ID_PATTERN.test(id)) {
        return failure('id', 'siteCustomization.errors.customPageIdInvalid', index, { n })
      }
      if (seenIds.has(id)) {
        return failure('id', 'siteCustomization.errors.customPageIdInvalid', index, { n })
      }
      seenIds.add(id)
    }

    if (hasControlCharacters(item.label ?? '')) {
      return failure('label', 'siteCustomization.errors.customPageLabelInvalid', index, { n })
    }
    const label = (item.label ?? '').trim()
    if (textLength(label) < 1 || textLength(label) > CUSTOM_PAGE_LABEL_MAX_LENGTH) {
      return failure('label', 'siteCustomization.errors.customPageLabelInvalid', index, { n })
    }

    const iconSvg = item.icon_svg ?? ''
    if (byteLength(iconSvg) > CUSTOM_PAGE_ICON_SVG_MAX_BYTES) {
      return failure('iconSvg', 'siteCustomization.errors.customPageIconSvgTooLarge', index, { n })
    }

    const iconName = (item.icon_name ?? '').trim()
    if (hasControlCharacters(item.icon_name ?? '') || (iconName && !isAllowedSiteIconName(iconName))) {
      return failure('icon', 'siteCustomization.errors.customPageIconInvalid', index, { n })
    }

    if (item.visibility !== 'user' && item.visibility !== 'admin') {
      return failure('visibility', 'siteCustomization.errors.customPageVisibilityInvalid', index, { n })
    }

    if (hasControlCharacters(item.url ?? '')) {
      return failure('url', 'siteCustomization.errors.customPageUrlInvalid', index, { n })
    }
    const parsedUrl = parseCustomPageUrl(item.url ?? '')
    if (!parsedUrl.ok) {
      return failure('url', 'siteCustomization.errors.customPageUrlInvalid', index, { n })
    }
    if (seenUrls.has(parsedUrl.duplicateKey)) {
      return failure('urlDuplicate', 'siteCustomization.errors.customPageUrlDuplicate', index, { n })
    }
    seenUrls.add(parsedUrl.duplicateKey)

    const pageSlug = item.page_slug === undefined ? undefined : (item.page_slug ?? '').trim()
    if (pageSlug !== undefined) {
      if (
        hasControlCharacters(item.page_slug ?? '') ||
        textLength(pageSlug) > CUSTOM_PAGE_SLUG_MAX_LENGTH
      ) {
        return failure('slug', 'siteCustomization.errors.customPageConfigInvalid', index, { n })
      }
      if (pageSlug) {
        const slugKey = pageSlug.toLowerCase()
        if (seenSlugs.has(slugKey)) {
          return failure('slugDuplicate', 'siteCustomization.errors.customPageSlugDuplicate', index, { n })
        }
        seenSlugs.add(slugKey)
      }
    }

    const normalized: SiteCustomMenuItem = {
      ...item,
      id,
      label,
      icon_svg: iconSvg,
      url: parsedUrl.url,
      visibility: item.visibility,
      sort_order: index,
    }
    if (item.icon_name !== undefined) {
      normalized.icon_name = iconName
    }
    if (item.page_slug !== undefined) {
      normalized.page_slug = pageSlug
    }
    if (item.hide_open_button !== undefined) {
      normalized.hide_open_button = Boolean(item.hide_open_button)
    }
    if (item.external_embed !== undefined) {
      normalized.external_embed = Boolean(item.external_embed)
    }
    normalizedItems.push(normalized)
  }

  return { valid: true, items: normalizedItems }
}
