import { parseSignedFinanceAmount } from './decimal'

export type LedgerDeltaTone = 'positive' | 'negative' | 'zero'

export function ledgerDeltaTone(raw: string | null | undefined): LedgerDeltaTone {
  const scaled = parseSignedFinanceAmount(raw ?? '')
  if (scaled === null || scaled === 0n) return 'zero'
  return scaled > 0n ? 'positive' : 'negative'
}
