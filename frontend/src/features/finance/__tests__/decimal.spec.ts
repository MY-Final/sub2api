import { describe, expect, it } from 'vitest'
import {
  addFinanceAmounts,
  canonicalFromScaledFinanceAmount,
  exceedsMaxFinanceAmount,
  formatFinanceAmount,
  formatNegatedFinanceAmount,
  formatScaledFinanceAmount,
  formatSignedFinanceAmount,
  normalizeFinanceAmountInput,
  parseFinanceAmount,
  parseSignedFinanceAmount,
} from '../decimal'

describe('finance decimal helpers', () => {
  it('parses valid decimal strings up to 8 fractional digits', () => {
    expect(parseFinanceAmount('0')).toEqual({
      ok: true,
      canonical: '0',
      scaled: 0n,
    })
    expect(parseFinanceAmount(' 12.5 ')).toEqual({
      ok: true,
      canonical: '12.5',
      scaled: 1250000000n,
    })
    expect(parseFinanceAmount('00012.50000000')).toEqual({
      ok: true,
      canonical: '12.5',
      scaled: 1250000000n,
    })
    expect(parseFinanceAmount('999999999999.99999999')).toMatchObject({ ok: true })
    expect(normalizeFinanceAmountInput('1.23000000')).toBe('1.23')
  })

  it('rejects invalid formats and out-of-range values', () => {
    for (const value of ['', ' ', '.5', '5.', '1.2.3', '-1', '+1', '1e3', 'abc', '1.123456789']) {
      expect(parseFinanceAmount(value), value).toEqual({ ok: false, reason: 'invalid' })
    }
    expect(parseFinanceAmount('1000000000000')).toEqual({ ok: false, reason: 'out_of_range' })
    expect(parseFinanceAmount('1000000000000.00000001')).toEqual({
      ok: false,
      reason: 'out_of_range',
    })
  })

  it('parses and formats signed amounts without floating point math', () => {
    expect(parseSignedFinanceAmount('+1.5')).toBe(150000000n)
    expect(parseSignedFinanceAmount('-1.5')).toBe(-150000000n)
    expect(parseSignedFinanceAmount('0')).toBe(0n)
    expect(parseSignedFinanceAmount('bad')).toBeNull()

    expect(canonicalFromScaledFinanceAmount(-123450000n)).toBe('-1.2345')
    expect(formatScaledFinanceAmount(100000000n)).toBe('1.00')
    expect(formatScaledFinanceAmount(150000000n)).toBe('1.50')
    expect(formatScaledFinanceAmount(123450000n)).toBe('1.2345')
    expect(formatFinanceAmount('10.00000000')).toBe('10.00')
    expect(formatFinanceAmount('')).toBe('0.00')
    expect(formatSignedFinanceAmount('2.00000000')).toBe('+2.00')
    expect(formatSignedFinanceAmount('-2.00000000')).toBe('-2.00')
    expect(formatNegatedFinanceAmount('2.00000000')).toBe('-2.00')
    expect(formatNegatedFinanceAmount('0.00000000')).toBe('0.00')
  })

  it('adds amounts as scaled integers and checks combined limits', () => {
    expect(addFinanceAmounts('0.1', '0.2')).toBe('0.3')
    expect(addFinanceAmounts('10.00000001', '0.00000009')).toBe('10.0000001')
    expect(addFinanceAmounts('999999999999.99999999', '0.00000001')).toBeNull()
    expect(addFinanceAmounts('bad', '1')).toBeNull()
    expect(exceedsMaxFinanceAmount(99999999999999999999n)).toBe(false)
    expect(exceedsMaxFinanceAmount(100000000000000000000n)).toBe(true)
  })
})
