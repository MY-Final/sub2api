import { describe, expect, it } from 'vitest'
import { ledgerDeltaTone } from '../ledger'

describe('ledgerDeltaTone', () => {
  it('detects positive, negative, and zero deltas', () => {
    expect(ledgerDeltaTone('10.00000000')).toBe('positive')
    expect(ledgerDeltaTone('+0.00000001')).toBe('positive')
    expect(ledgerDeltaTone('-0.50000000')).toBe('negative')
    expect(ledgerDeltaTone('0.00000000')).toBe('zero')
    expect(ledgerDeltaTone('-0.00000000')).toBe('zero')
    expect(ledgerDeltaTone('')).toBe('zero')
    expect(ledgerDeltaTone(null)).toBe('zero')
    expect(ledgerDeltaTone('invalid')).toBe('zero')
  })
})
