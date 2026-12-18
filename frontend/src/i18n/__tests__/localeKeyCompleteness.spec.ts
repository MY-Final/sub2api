import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import fr from '../locales/fr'
import ja from '../locales/ja'
import ru from '../locales/ru'
import vi from '../locales/vi'
import zh from '../locales/zh'
import zhTW from '../locales/zh-TW'

type LocaleValue = Record<string, unknown>

const localeMessages = {
  en,
  zh,
  'zh-TW': zhTW,
  ja,
  fr,
  ru,
  vi
}

type LocaleName = keyof typeof localeMessages

const translationSources: Record<LocaleName, LocaleName> = {
  en: 'en',
  zh: 'zh',
  'zh-TW': 'zh',
  ja: 'en',
  fr: 'en',
  ru: 'en',
  vi: 'en'
}

function flattenLeafKeys(value: unknown, prefix = ''): string[] {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    return prefix ? [prefix] : []
  }

  return Object.entries(value as LocaleValue).flatMap(([key, child]) => {
    const path = prefix ? `${prefix}.${key}` : key
    return flattenLeafKeys(child, path)
  })
}

function collectStaticSourceKeys(source: string): string[] {
  const keys = new Set<string>()

  // Covers useI18n().t(), the global $t(), and direct i18n.t() calls in both
  // TypeScript and Vue script/template source. Dynamic suffixes are checked by
  // the runtime type of the value and cannot be proven from source text alone.
  const translationCalls = /(?:\bi18n\.t|\$t|\bt)\s*\(\s*(['"])([^'"\r\n]+)\1/g
  for (const match of source.matchAll(translationCalls)) {
    const key = match[2]
    if (!key.endsWith('.')) {
      keys.add(key)
    }
  }

  // Router metadata and i18n-t are key references without a t() call.
  const keyReferences = /(?:keypath|titleKey|descriptionKey)\s*[:=]\s*(['"])([^'"\r\n]+)\1/g
  for (const match of source.matchAll(keyReferences)) {
    keys.add(match[2])
  }

  const i18nTKeypaths = /<i18n-t\b[^>]*\bkeypath\s*=\s*(['"])([^'"\r\n]+)\1/gi
  for (const match of source.matchAll(i18nTKeypaths)) {
    keys.add(match[2])
  }

  return [...keys]
}

function getLeafValue(value: unknown, key: string): unknown {
  let current: unknown = value
  for (const segment of key.split('.')) {
    current = (current as LocaleValue)[segment]
  }
  return current
}

function messageSyntax(value: string): string {
  return JSON.stringify({
    placeholders: [...(value.match(/\{[A-Za-z0-9_]+\}/g) ?? [])].sort(),
    links: [...(value.match(/@:[A-Za-z0-9_.-]+/g) ?? [])].sort(),
    tags: [...(value.match(/<\/?[A-Za-z][^>]*>/g) ?? [])].sort(),
    pipes: (value.match(/\|/g) ?? []).length
  })
}

function sourceKeys(): string[] {
  const sourceFiles = import.meta.glob('../../**/*.{ts,vue}', {
    query: '?raw',
    import: 'default',
    eager: true
  }) as Record<string, string>

  return Object.entries(sourceFiles)
    .filter(([path]) => !path.includes('/__tests__/') && !/\.(spec|test)\.ts$/.test(path))
    .flatMap(([, source]) => collectStaticSourceKeys(source))
}

function missingKeys(usedKeys: string[], availableKeys: Set<string>): string[] {
  return usedKeys.filter((key) => !availableKeys.has(key)).sort()
}

describe('locale key completeness', () => {
  const enKeys = new Set(flattenLeafKeys(en))
  const usedKeys = [...new Set(sourceKeys())].sort()

  it('keeps every locale schema identical to English', () => {
    for (const [locale, messages] of Object.entries(localeMessages)) {
      const keys = new Set(flattenLeafKeys(messages))
      expect([...enKeys].filter((key) => !keys.has(key)).sort(), `${locale} is missing keys`).toEqual([])
      expect([...keys].filter((key) => !enKeys.has(key)).sort(), `${locale} has extra keys`).toEqual([])
    }
  })

  it('contains a non-empty message for every locale leaf', () => {
    for (const [locale, messages] of Object.entries(localeMessages)) {
      const emptyKeys = flattenLeafKeys(messages).filter((key) => {
        const current = getLeafValue(messages, key)
        return typeof current !== 'string' || current.trim() === ''
      })
      expect(emptyKeys, `${locale} has empty or non-string messages`).toEqual([])
    }
  })

  it('contains every statically referenced production key', () => {
    for (const [locale, messages] of Object.entries(localeMessages)) {
      expect(
        missingKeys(usedKeys, new Set(flattenLeafKeys(messages))),
        `${locale} is missing referenced keys`
      ).toEqual([])
    }
  })

  it('preserves placeholders, links, tags, and plural separators from the translation source', () => {
    for (const [locale, messages] of Object.entries(localeMessages) as [LocaleName, LocaleValue][]) {
      if (locale === translationSources[locale]) continue
      const source = localeMessages[translationSources[locale]] as unknown as LocaleValue
      const mismatched = flattenLeafKeys(messages).filter((key) => {
        const actual = getLeafValue(messages, key)
        const expected = getLeafValue(source, key)
        return typeof actual !== 'string'
          || typeof expected !== 'string'
          || messageSyntax(actual) !== messageSyntax(expected)
      })
      expect(mismatched, `${locale} has messages with changed syntax`).toEqual([])
    }
  })
})
