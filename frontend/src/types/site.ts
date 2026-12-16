import type { CustomMenuItem, PublicSettings } from '@/types'

export type SiteContactEntryType = 'link' | 'text'

export interface SiteContactEntry {
  id: string
  type: SiteContactEntryType
  label: string
  value: string
  qr_image_id: number | null
  sort_order: number
  enabled: boolean
}

export interface SiteContactEntriesResponse {
  items: SiteContactEntry[]
}

export interface SiteHeaderNavLink {
  id: string
  title: string
  url: string
  icon: string
  open_in_new_tab: boolean
  public_visible: boolean
  sort_order: number
  enabled: boolean
}

export interface SiteHeaderNavLinksResponse {
  items: SiteHeaderNavLink[]
}

export interface SiteFooterConfig {
  configured: boolean
  brand_line: string
  copyright_line: string
  notice_line: string
}

export type SiteFooterConfigInput = Pick<
  SiteFooterConfig,
  'brand_line' | 'copyright_line' | 'notice_line'
>

export interface SiteSEOConfig {
  configured: boolean
  title: string
  description: string
  keywords: string
  title_en: string
  description_en: string
  og_image_id: number
  og_image_url: string
}

export type SiteSEOConfigInput = Pick<
  SiteSEOConfig,
  'title' | 'description' | 'keywords' | 'title_en' | 'description_en' | 'og_image_id'
>

export type SiteImagePurpose = 'contact_qr' | 'seo_og'

export interface SiteImage {
  id: number
  purpose: SiteImagePurpose
  content_type: string
  size: number
  width: number
  height: number
  created_at: string
}

export interface SiteCustomMenuItem extends CustomMenuItem {
  icon_name?: string
  external_embed?: boolean
}

export interface SitePublicSettings extends PublicSettings {
  custom_page_max_items?: number
}

export const SITE_CUSTOMIZATION_UPDATED_EVENT = 'site-customization:updated'

export const SITE_CONTACT_ENTRY_MAX_ITEMS = 20
export const SITE_CONTACT_ENTRY_ID_MAX_LENGTH = 64
export const SITE_CONTACT_ENTRY_LABEL_MAX_LENGTH = 50
export const SITE_CONTACT_ENTRY_VALUE_MAX_LENGTH = 2048

export const SITE_HEADER_NAV_LINK_MAX_ITEMS = 20
export const SITE_HEADER_NAV_LINK_TITLE_MAX_LENGTH = 50
export const SITE_HEADER_NAV_LINK_URL_MAX_LENGTH = 2048

export const SITE_FOOTER_BRAND_MAX_LENGTH = 100
export const SITE_FOOTER_COPYRIGHT_MAX_LENGTH = 200
export const SITE_FOOTER_NOTICE_MAX_LENGTH = 500

export const SITE_SEO_TITLE_MAX_LENGTH = 120
export const SITE_SEO_DESCRIPTION_MAX_LENGTH = 500
export const SITE_SEO_KEYWORDS_MAX_LENGTH = 500
export const SITE_SEO_TITLE_EN_MAX_LENGTH = 160
export const SITE_SEO_DESCRIPTION_EN_MAX_LENGTH = 500

export const SITE_IMAGE_MAX_SIZE_BYTES = 5 * 1024 * 1024

export const SITE_ICON_NAMES = [
  'play',
  'refresh',
  'edit',
  'trash',
  'plus',
  'search',
  'more',
  'chart',
  'clock',
  'link',
  'sync',
  'chevronDown',
  'chevronRight',
  'chevronLeft',
  'check',
  'x',
  'eye',
  'eyeOff',
  'cog',
  'grid',
  'chat',
  'lightbulb',
  'arrowRight',
  'arrowLeft',
  'arrowUp',
  'arrowDown',
  'arrowsUpDown',
  'chevronUp',
  'externalLink',
  'checkCircle',
  'xCircle',
  'exclamationCircle',
  'exclamationTriangle',
  'trophy',
  'infoCircle',
  'questionCircle',
  'user',
  'userCircle',
  'userPlus',
  'users',
  'document',
  'clipboard',
  'copy',
  'inbox',
  'download',
  'upload',
  'filter',
  'globe',
  'sort',
  'key',
  'lock',
  'shield',
  'menu',
  'calendar',
  'home',
  'terminal',
  'gift',
  'creditCard',
  'mail',
  'chartBar',
  'trendingUp',
  'database',
  'cube',
  'bell',
  'bolt',
  'sparkles',
  'cloud',
  'server',
  'sun',
  'moon',
  'book',
  'dollar',
  'ban',
  'login',
  'swap',
  'beaker',
  'cpu',
  'chatBubble',
  'calculator',
  'fire',
  'badge',
  'brain',
  'bird',
  'activity',
  'mcp',
] as const

export type SiteIconName = (typeof SITE_ICON_NAMES)[number]

export function isAllowedSiteIconName(value: string): value is SiteIconName {
  return (SITE_ICON_NAMES as readonly string[]).includes(value)
}

export function createDefaultSiteFooterConfig(): SiteFooterConfig {
  return {
    configured: false,
    brand_line: '',
    copyright_line: '',
    notice_line: '',
  }
}

export function createDefaultSiteSEOConfig(): SiteSEOConfig {
  return {
    configured: false,
    title: '',
    description: '',
    keywords: '',
    title_en: '',
    description_en: '',
    og_image_id: 0,
    og_image_url: '',
  }
}
