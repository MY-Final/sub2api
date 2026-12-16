import type { TrendDataPoint } from '@/types'

export const TOKEN_ACTIVITY_DAYS = 365
const DAY_MS = 86400 * 1000
const RANGE_DAYS = 31

export function formatLocalDate(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

export function startOfLocalDay(date: Date): number {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()
}

export type TrendFetcher = (startDate: string, endDate: string) => Promise<TrendDataPoint[]>

export async function loadTokenActivity(fetchTrend: TrendFetcher, today: number): Promise<Map<string, number>> {
  const firstDay = today - (TOKEN_ACTIVITY_DAYS - 1) * DAY_MS
  const ranges: { start: number; end: number }[] = []
  for (let start = firstDay; start <= today; start += RANGE_DAYS * DAY_MS) {
    ranges.push({ start, end: Math.min(start + RANGE_DAYS * DAY_MS, today + DAY_MS) - DAY_MS })
  }

  const totals = new Map<string, number>()
  for (let index = 0; index < ranges.length; index += 3) {
    const results = await Promise.allSettled(
      ranges.slice(index, index + 3).map(async (range) => {
        const points = await fetchTrend(formatLocalDate(new Date(range.start)), formatLocalDate(new Date(range.end)))
        if (!Array.isArray(points)) throw new Error('Invalid usage data')
        return points
      })
    )
    for (const result of results) {
      if (result.status === 'rejected') throw result.reason
      for (const point of result.value) totals.set(point.date.slice(0, 10), point.total_tokens)
    }
  }
  return totals
}
