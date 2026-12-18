import { describe, expect, it } from 'vitest'

import { availableLocales, isLocaleCode, resolveLocaleCode, toIntlLocale } from '../locale'

describe('locale registry', () => {
  it('maps browser and stored locale tags to supported language codes', () => {
    expect(resolveLocaleCode('en-US')).toBe('en')
    expect(resolveLocaleCode('zh-CN')).toBe('zh')
    expect(resolveLocaleCode('zh_Hans_CN')).toBe('zh')
    expect(resolveLocaleCode('zh-TW')).toBe('zh-TW')
    expect(resolveLocaleCode('zh-Hant-HK')).toBe('zh-TW')
    expect(resolveLocaleCode('zh_HK')).toBe('zh-TW')
    expect(resolveLocaleCode('ja-JP')).toBe('ja')
    expect(resolveLocaleCode('fr-CA')).toBe('fr')
    expect(resolveLocaleCode('ru-RU')).toBe('ru')
    expect(resolveLocaleCode('vi-VN')).toBe('vi')
    expect(resolveLocaleCode('de-DE')).toBeNull()
    expect(resolveLocaleCode('')).toBeNull()
  })

  it('provides one switcher entry per supported locale', () => {
    expect(availableLocales.map((locale) => locale.code)).toEqual([
      'en', 'zh', 'zh-TW', 'ja', 'fr', 'ru', 'vi'
    ])
    for (const locale of availableLocales) {
      expect(isLocaleCode(locale.code)).toBe(true)
      expect(locale.name.trim()).not.toBe('')
      expect(locale.flag.trim()).not.toBe('')
    }
  })

  it('maps interface locale codes to Intl locale tags', () => {
    expect(toIntlLocale('zh')).toBe('zh-CN')
    expect(toIntlLocale('zh-TW')).toBe('zh-TW')
    expect(toIntlLocale('ja')).toBe('ja-JP')
    expect(toIntlLocale('fr')).toBe('fr-FR')
    expect(toIntlLocale('ru')).toBe('ru-RU')
    expect(toIntlLocale('vi')).toBe('vi-VN')
    expect(toIntlLocale('de-DE')).toBe('de-DE')
  })
})
