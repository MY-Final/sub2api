import { describe, expect, test, vi } from 'vitest'
import { TOKEN_ACTIVITY_DAYS, formatLocalDate, loadTokenActivity, startOfLocalDay } from '../tokenActivity'
import type { TrendDataPoint } from '@/types'

function point(date: string, total_tokens: number): TrendDataPoint {
  return {
    date,
    requests: 1,
    input_tokens: 0,
    output_tokens: 0,
    cache_creation_tokens: 0,
    cache_read_tokens: 0,
    total_tokens,
    cost: 0,
    actual_cost: 0,
  }
}

describe('loadTokenActivity', () => {
  test('requests 31-day ranges covering the last 365 days and maps totals by date', async () => {
    const today = startOfLocalDay(new Date(2026, 11, 16))
    const ranges: [string, string][] = []
    const fetchTrend = vi.fn(async (start: string, end: string) => {
      ranges.push([start, end])
      if (end === '2026-12-16') return [point('2026-12-16', 500), point('2026-12-15', 300)]
      if (start === '2025-12-17') return [point('2025-12-17', 250)]
      return []
    })

    const totals = await loadTokenActivity(fetchTrend, today)

    expect(TOKEN_ACTIVITY_DAYS).toBe(365)
    expect(ranges[0]).toEqual(['2025-12-17', '2026-01-16'])
    expect(ranges[ranges.length - 1][1]).toBe('2026-12-16')
    expect(ranges.length).toBe(12)
    expect(totals.get('2026-12-16')).toBe(500)
    expect(totals.get('2026-12-15')).toBe(300)
    expect(totals.get('2025-12-17')).toBe(250)
  })

  test('propagates fetch failures', async () => {
    const today = startOfLocalDay(new Date(2026, 11, 16))
    const fetchTrend = vi.fn(async () => {
      throw new Error('Invalid API key')
    })
    await expect(loadTokenActivity(fetchTrend, today)).rejects.toThrow('Invalid API key')
  })

  test('formats local dates without UTC shifting', () => {
    expect(formatLocalDate(new Date(2026, 0, 5))).toBe('2026-01-05')
    expect(formatLocalDate(new Date(2026, 11, 31))).toBe('2026-12-31')
  })
})
