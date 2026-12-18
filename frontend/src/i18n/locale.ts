export const LOCALE_CODES = ['en', 'zh', 'zh-TW', 'ja', 'fr', 'ru', 'vi'] as const

export type LocaleCode = (typeof LOCALE_CODES)[number]

const INTL_LOCALE_MAP: Record<LocaleCode, string> = {
  en: 'en-US',
  zh: 'zh-CN',
  'zh-TW': 'zh-TW',
  ja: 'ja-JP',
  fr: 'fr-FR',
  ru: 'ru-RU',
  vi: 'vi-VN'
}

export function isLocaleCode(value: string): value is LocaleCode {
  return (LOCALE_CODES as readonly string[]).includes(value)
}

export function resolveLocaleCode(raw: string): LocaleCode | null {
  const normalized = raw.trim().replace(/_/g, '-').toLowerCase()
  if (!normalized) {
    return null
  }

  const parts = normalized.split('-')
  if (parts[0] === 'zh') {
    const isTraditional = parts.includes('hant')
      || parts.includes('tw')
      || parts.includes('hk')
      || parts.includes('mo')
    return isTraditional ? 'zh-TW' : 'zh'
  }

  const base = parts[0]
  if (base === 'en' || base === 'ja' || base === 'fr' || base === 'ru' || base === 'vi') {
    return base
  }

  return null
}

export function toIntlLocale(locale: string): string {
  return isLocaleCode(locale) ? INTL_LOCALE_MAP[locale] : locale
}

export const availableLocales = [
  { code: 'en', name: 'English', flag: '🇺🇸' },
  { code: 'zh', name: '简体中文', flag: '🇨🇳' },
  { code: 'zh-TW', name: '繁體中文', flag: '🇹🇼' },
  { code: 'ja', name: '日本語', flag: '🇯🇵' },
  { code: 'fr', name: 'Français', flag: '🇫🇷' },
  { code: 'ru', name: 'Русский', flag: '🇷🇺' },
  { code: 'vi', name: 'Tiếng Việt', flag: '🇻🇳' }
] as const satisfies readonly { code: LocaleCode; name: string; flag: string }[]
