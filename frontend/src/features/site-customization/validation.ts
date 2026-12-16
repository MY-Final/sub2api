import {
  SITE_CONTACT_ENTRY_ID_MAX_LENGTH,
  SITE_CONTACT_ENTRY_LABEL_MAX_LENGTH,
  SITE_CONTACT_ENTRY_MAX_ITEMS,
  SITE_CONTACT_ENTRY_VALUE_MAX_LENGTH,
  SITE_FOOTER_BRAND_MAX_LENGTH,
  SITE_FOOTER_COPYRIGHT_MAX_LENGTH,
  SITE_FOOTER_NOTICE_MAX_LENGTH,
  SITE_HEADER_NAV_LINK_MAX_ITEMS,
  SITE_HEADER_NAV_LINK_TITLE_MAX_LENGTH,
  SITE_HEADER_NAV_LINK_URL_MAX_LENGTH,
  SITE_SEO_DESCRIPTION_EN_MAX_LENGTH,
  SITE_SEO_DESCRIPTION_MAX_LENGTH,
  SITE_SEO_KEYWORDS_MAX_LENGTH,
  SITE_SEO_TITLE_EN_MAX_LENGTH,
  SITE_SEO_TITLE_MAX_LENGTH,
  isAllowedSiteIconName,
  type SiteContactEntry,
  type SiteFooterConfigInput,
  type SiteHeaderNavLink,
  type SiteSEOConfigInput,
} from '@/types/site'
import {
  hasControlCharacters,
  parseSiteHttpUrl,
  textLength,
} from '@/utils/customPages'

export interface SiteValidationError {
  field: string
  index?: number
  messageKey: string
  params?: Record<string, string | number>
}

export type SiteValidationResult =
  | { valid: true }
  | { valid: false; error: SiteValidationError }

function failure(
  field: string,
  messageKey: string,
  index?: number,
  params?: Record<string, string | number>,
): SiteValidationResult {
  return {
    valid: false,
    error: {
      field,
      index,
      messageKey,
      ...(params ? { params } : {}),
    },
  }
}

function validateSingleLineLength(
  value: string,
  min: number,
  max: number,
): boolean {
  if (hasControlCharacters(value)) {
    return false
  }
  const length = textLength(value.trim())
  return length >= min && length <= max
}

export function validateContactEntries(entries: SiteContactEntry[]): SiteValidationResult {
  if (entries.length > SITE_CONTACT_ENTRY_MAX_ITEMS) {
    return failure('items', 'siteCustomization.errors.contactLimitExceeded', undefined, {
      max: SITE_CONTACT_ENTRY_MAX_ITEMS,
    })
  }
  const seenIds = new Set<string>()
  for (let index = 0; index < entries.length; index += 1) {
    const entry = entries[index]
    const n = index + 1
    if (hasControlCharacters(entry.id ?? '')) {
      return failure('id', 'siteCustomization.errors.contactIdInvalid', index, { n })
    }
    const id = (entry.id ?? '').trim()
    if (
      !id ||
      textLength(id) > SITE_CONTACT_ENTRY_ID_MAX_LENGTH ||
      seenIds.has(id)
    ) {
      return failure('id', 'siteCustomization.errors.contactIdInvalid', index, { n })
    }
    seenIds.add(id)

    if (entry.type !== 'link' && entry.type !== 'text') {
      return failure('type', 'siteCustomization.errors.contactValueInvalid', index, { n })
    }
    if (!validateSingleLineLength(entry.label ?? '', 1, SITE_CONTACT_ENTRY_LABEL_MAX_LENGTH)) {
      return failure('label', 'siteCustomization.errors.contactLabelInvalid', index, { n })
    }
    if (
      hasControlCharacters(entry.value ?? '') ||
      !validateSingleLineLength(entry.value ?? '', 1, SITE_CONTACT_ENTRY_VALUE_MAX_LENGTH)
    ) {
      return failure('value', 'siteCustomization.errors.contactValueInvalid', index, { n })
    }
    if (entry.type === 'link') {
      if (textLength(entry.value.trim()) > SITE_CONTACT_ENTRY_VALUE_MAX_LENGTH) {
        return failure('value', 'siteCustomization.errors.contactValueInvalid', index, { n })
      }
      const parsed = parseSiteHttpUrl(entry.value)
      if (!parsed.ok) {
        return failure('value', 'siteCustomization.errors.contactLinkInvalid', index, { n })
      }
    }
    if (entry.qr_image_id !== null && entry.qr_image_id !== undefined) {
      if (!Number.isInteger(entry.qr_image_id) || entry.qr_image_id < 0) {
        return failure('qr_image_id', 'siteCustomization.errors.contactValueInvalid', index, { n })
      }
    }
  }
  return { valid: true }
}

export function validateHeaderNavLinks(links: SiteHeaderNavLink[]): SiteValidationResult {
  if (links.length > SITE_HEADER_NAV_LINK_MAX_ITEMS) {
    return failure('items', 'siteCustomization.errors.headerLinkLimitExceeded', undefined, {
      max: SITE_HEADER_NAV_LINK_MAX_ITEMS,
    })
  }
  const seenIds = new Set<string>()
  const seenUrls = new Set<string>()
  for (let index = 0; index < links.length; index += 1) {
    const link = links[index]
    const n = index + 1
    if (hasControlCharacters(link.id ?? '')) {
      return failure('id', 'siteCustomization.errors.headerLinkIdInvalid', index, { n })
    }
    const id = (link.id ?? '').trim()
    if (!id || textLength(id) > SITE_CONTACT_ENTRY_ID_MAX_LENGTH || seenIds.has(id)) {
      return failure('id', 'siteCustomization.errors.headerLinkIdInvalid', index, { n })
    }
    seenIds.add(id)

    if (!validateSingleLineLength(link.title ?? '', 1, SITE_HEADER_NAV_LINK_TITLE_MAX_LENGTH)) {
      return failure('title', 'siteCustomization.errors.headerLinkTitleInvalid', index, { n })
    }
    if (
      hasControlCharacters(link.url ?? '') ||
      textLength((link.url ?? '').trim()) > SITE_HEADER_NAV_LINK_URL_MAX_LENGTH
    ) {
      return failure('url', 'siteCustomization.errors.headerLinkUrlInvalid', index, { n })
    }
    const parsed = parseSiteHttpUrl(link.url ?? '')
    if (!parsed.ok) {
      return failure('url', 'siteCustomization.errors.headerLinkUrlInvalid', index, { n })
    }
    if (seenUrls.has(parsed.duplicateKey)) {
      return failure('url', 'siteCustomization.errors.headerLinkUrlDuplicate', index, { n })
    }
    seenUrls.add(parsed.duplicateKey)

    const icon = (link.icon ?? '').trim()
    if (hasControlCharacters(link.icon ?? '') || (icon && !isAllowedSiteIconName(icon))) {
      return failure('icon', 'siteCustomization.errors.headerLinkIconInvalid', index, { n })
    }
  }
  return { valid: true }
}

export function validateFooterConfig(config: SiteFooterConfigInput): SiteValidationResult {
  if (hasControlCharacters(config.brand_line ?? '')) {
    return failure('brand_line', 'siteCustomization.errors.singleLineRequired')
  }
  if (hasControlCharacters(config.copyright_line ?? '')) {
    return failure('copyright_line', 'siteCustomization.errors.singleLineRequired')
  }
  if (hasControlCharacters(config.notice_line ?? '')) {
    return failure('notice_line', 'siteCustomization.errors.singleLineRequired')
  }
  if (textLength((config.brand_line ?? '').trim()) > SITE_FOOTER_BRAND_MAX_LENGTH) {
    return failure('brand_line', 'siteCustomization.errors.footerBrandTooLong', undefined, {
      max: SITE_FOOTER_BRAND_MAX_LENGTH,
    })
  }
  if (textLength((config.copyright_line ?? '').trim()) > SITE_FOOTER_COPYRIGHT_MAX_LENGTH) {
    return failure('copyright_line', 'siteCustomization.errors.footerCopyrightTooLong', undefined, {
      max: SITE_FOOTER_COPYRIGHT_MAX_LENGTH,
    })
  }
  if (textLength((config.notice_line ?? '').trim()) > SITE_FOOTER_NOTICE_MAX_LENGTH) {
    return failure('notice_line', 'siteCustomization.errors.footerNoticeTooLong', undefined, {
      max: SITE_FOOTER_NOTICE_MAX_LENGTH,
    })
  }
  return { valid: true }
}

export function validateSEOConfig(config: SiteSEOConfigInput): SiteValidationResult {
  const fields: Array<{
    key: keyof SiteSEOConfigInput
    max: number
    messageKey: string
  }> = [
    { key: 'title', max: SITE_SEO_TITLE_MAX_LENGTH, messageKey: 'siteCustomization.errors.seoTitleTooLong' },
    { key: 'description', max: SITE_SEO_DESCRIPTION_MAX_LENGTH, messageKey: 'siteCustomization.errors.seoDescriptionTooLong' },
    { key: 'keywords', max: SITE_SEO_KEYWORDS_MAX_LENGTH, messageKey: 'siteCustomization.errors.seoKeywordsTooLong' },
    { key: 'title_en', max: SITE_SEO_TITLE_EN_MAX_LENGTH, messageKey: 'siteCustomization.errors.seoTitleEnTooLong' },
    { key: 'description_en', max: SITE_SEO_DESCRIPTION_EN_MAX_LENGTH, messageKey: 'siteCustomization.errors.seoDescriptionEnTooLong' },
  ]
  for (const field of fields) {
    const value = config[field.key]
    if (typeof value !== 'string') {
      return failure(field.key, 'siteCustomization.errors.singleLineRequired')
    }
    if (hasControlCharacters(value)) {
      return failure(field.key, 'siteCustomization.errors.singleLineRequired')
    }
    if (textLength(value.trim()) > field.max) {
      return failure(field.key, field.messageKey, undefined, { max: field.max })
    }
  }
  if (!Number.isInteger(config.og_image_id) || config.og_image_id < 0) {
    return failure('og_image_id', 'siteCustomization.errors.seoImageInvalid')
  }
  return { valid: true }
}
