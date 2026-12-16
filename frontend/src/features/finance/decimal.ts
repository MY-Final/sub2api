export const FINANCE_AMOUNT_SCALE = 8
export const FINANCE_MAX_AMOUNT = '999999999999.99999999'

const SCALE_FACTOR = 10n ** BigInt(FINANCE_AMOUNT_SCALE)
const MAX_SCALED = 999999999999n * SCALE_FACTOR + 99999999n

export type FinanceAmountParseResult =
  | { ok: true; canonical: string; scaled: bigint }
  | { ok: false; reason: 'invalid' | 'out_of_range' }

export function parseFinanceAmount(raw: string): FinanceAmountParseResult {
  const text = raw.trim()
  if (text === '') return { ok: false, reason: 'invalid' }

  const dotIndex = text.indexOf('.')
  const integerRaw = dotIndex === -1 ? text : text.slice(0, dotIndex)
  const fractionRaw = dotIndex === -1 ? '' : text.slice(dotIndex + 1)
  if (integerRaw === '' || (dotIndex !== -1 && fractionRaw === '')) {
    return { ok: false, reason: 'invalid' }
  }
  if (dotIndex !== -1 && text.indexOf('.', dotIndex + 1) !== -1) {
    return { ok: false, reason: 'invalid' }
  }
  if (!/^\d+$/.test(integerRaw) || (fractionRaw !== '' && !/^\d+$/.test(fractionRaw))) {
    return { ok: false, reason: 'invalid' }
  }
  if (fractionRaw.length > FINANCE_AMOUNT_SCALE) {
    return { ok: false, reason: 'invalid' }
  }

  const integerNormalized = integerRaw.replace(/^0+/, '') || '0'
  if (integerNormalized.length > 12) {
    return { ok: false, reason: 'out_of_range' }
  }
  const fractionPadded = (fractionRaw + '0'.repeat(FINANCE_AMOUNT_SCALE)).slice(0, FINANCE_AMOUNT_SCALE)
  const scaled = BigInt(integerNormalized) * SCALE_FACTOR + BigInt(fractionPadded)
  if (scaled > MAX_SCALED) {
    return { ok: false, reason: 'out_of_range' }
  }

  const fractionTrimmed = fractionRaw.replace(/0+$/, '')
  const canonical = fractionTrimmed ? `${integerNormalized}.${fractionTrimmed}` : integerNormalized
  return { ok: true, canonical, scaled }
}

export function parseSignedFinanceAmount(raw: string): bigint | null {
  let text = raw.trim()
  if (text === '') return null
  let sign = 1n
  if (text.startsWith('-')) {
    sign = -1n
    text = text.slice(1)
  } else if (text.startsWith('+')) {
    text = text.slice(1)
  }
  const parsed = parseFinanceAmount(text)
  if (!parsed.ok) return null
  return parsed.scaled * sign
}

export function normalizeFinanceAmountInput(raw: string): string | null {
  const parsed = parseFinanceAmount(raw)
  return parsed.ok ? parsed.canonical : null
}

export function canonicalFromScaledFinanceAmount(scaled: bigint): string {
  const negative = scaled < 0n
  const absolute = negative ? -scaled : scaled
  const integer = absolute / SCALE_FACTOR
  const fraction = (absolute % SCALE_FACTOR).toString().padStart(FINANCE_AMOUNT_SCALE, '0').replace(/0+$/, '')
  return `${negative ? '-' : ''}${integer}${fraction ? `.${fraction}` : ''}`
}

export function formatScaledFinanceAmount(scaled: bigint, minFractionDigits = 2): string {
  const negative = scaled < 0n
  const absolute = negative ? -scaled : scaled
  const integer = absolute / SCALE_FACTOR
  const fraction = (absolute % SCALE_FACTOR).toString().padStart(FINANCE_AMOUNT_SCALE, '0')
  let trimmed = fraction.replace(/0+$/, '')
  if (trimmed.length < minFractionDigits) {
    trimmed = fraction.slice(0, minFractionDigits)
  }
  return `${negative ? '-' : ''}${integer}${trimmed ? `.${trimmed}` : ''}`
}

export function formatFinanceAmount(raw: string | null | undefined): string {
  if (!raw) return '0.00'
  const scaled = parseSignedFinanceAmount(raw)
  if (scaled === null) return raw
  return formatScaledFinanceAmount(scaled, 2)
}

export function formatSignedFinanceAmount(raw: string | null | undefined): string {
  if (!raw) return '0.00'
  const scaled = parseSignedFinanceAmount(raw)
  if (scaled === null) return raw
  const formatted = formatScaledFinanceAmount(scaled, 2)
  return scaled > 0n ? `+${formatted}` : formatted
}

export function formatNegatedFinanceAmount(raw: string | null | undefined): string {
  if (!raw) return '0.00'
  const scaled = parseSignedFinanceAmount(raw)
  if (scaled === null) return raw
  return formatScaledFinanceAmount(-scaled, 2)
}

export function addFinanceAmounts(left: string, right: string): string | null {
  const parsedLeft = parseFinanceAmount(left)
  const parsedRight = parseFinanceAmount(right)
  if (!parsedLeft.ok || !parsedRight.ok) return null
  const sum = parsedLeft.scaled + parsedRight.scaled
  if (sum > MAX_SCALED) return null
  return canonicalFromScaledFinanceAmount(sum)
}

export function exceedsMaxFinanceAmount(scaled: bigint): boolean {
  return scaled > MAX_SCALED
}
