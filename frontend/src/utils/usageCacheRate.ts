import type { UsageLog } from '@/types'

export interface UsageCacheRateParts {
  input: number
  read: number
  write: number
  rate: number
}

type CacheRateRow = Pick<UsageLog, 'input_tokens' | 'cache_read_tokens' | 'cache_creation_tokens'>

const toBucket = (value: number | null | undefined): number | null => {
  if (value == null) return 0
  if (!Number.isFinite(value) || value < 0) return null
  return value
}

export const usageCacheRateParts = (row: CacheRateRow | null | undefined): UsageCacheRateParts | null => {
  if (!row) return null
  const input = toBucket(row.input_tokens)
  const read = toBucket(row.cache_read_tokens)
  const write = toBucket(row.cache_creation_tokens)
  if (input == null || read == null || write == null) return null
  const total = input + read + write
  if (total <= 0) return null
  const rate = read / total
  return Number.isFinite(rate) ? { input, read, write, rate } : null
}

export const formatUsageCacheRate = (row: CacheRateRow | null | undefined): string | null => {
  const parts = usageCacheRateParts(row)
  if (!parts) return null
  if (parts.rate === 0) return '0%'
  const rounded = Math.round(parts.rate * 1000) / 10
  if (rounded <= 0) return '<0.1%'
  if (rounded >= 100) return '100%'
  return `${rounded.toFixed(1)}%`
}
