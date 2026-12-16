import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { bulkDelete, bulkUpdate } from '../keys'

const { put, del } = vi.hoisted(() => ({ put: vi.fn(), del: vi.fn() }))
vi.mock('../client', () => ({ apiClient: { put, delete: del } }))

describe('API key bulk updates', () => {
  beforeEach(() => {
    put.mockReset()
    del.mockReset()
  })

  it('updates each selected key once and preserves partial failures', async () => {
    const failure = { response: { status: 403, data: { detail: 'Forbidden' } } }
    put.mockImplementation((url: string) => url === '/keys/2'
      ? Promise.reject(failure)
      : Promise.resolve({ data: { id: Number(url.split('/').pop()) } }))

    const updates = { group_id: 12, quota: 0, expires_at: '', ip_whitelist: [] }
    const result = await bulkUpdate([1, 2, 1, 3], updates)

    expect(put.mock.calls).toEqual([
      ['/keys/1', updates], ['/keys/2', updates], ['/keys/3', updates]
    ])
    expect(result).toEqual({ succeededIds: [1, 3], failures: [{ id: 2, error: failure }] })
  })

  it('limits in-flight requests and continues after a failed batch member', async () => {
    const settle: Array<() => void> = []
    let inFlight = 0
    let peak = 0
    put.mockImplementation(() => new Promise((resolve, reject) => {
      inFlight++
      peak = Math.max(peak, inFlight)
      const index = settle.length
      settle.push(() => {
        inFlight--
        if (index === 0) reject(new Error('network error'))
        else resolve({ data: {} })
      })
    }))

    const pending = bulkUpdate([1, 2, 3, 4, 5, 6, 7], { status: 'inactive' })
    expect(put).toHaveBeenCalledTimes(5)
    settle.slice(0, 4).forEach((finish) => finish())
    await flushPromises()
    expect(put).toHaveBeenCalledTimes(5)
    settle[4]()
    await flushPromises()
    expect(put).toHaveBeenCalledTimes(7)
    settle.slice(5).forEach((finish) => finish())
    const result = await pending

    expect(peak).toBe(5)
    expect(result.succeededIds).toEqual([2, 3, 4, 5, 6, 7])
    expect(result.failures.map(({ id }) => id)).toEqual([1])
  })

  it('does not send requests when no keys are selected', async () => {
    expect(await bulkUpdate([], { quota: 0 })).toEqual({ succeededIds: [], failures: [] })
    expect(put).not.toHaveBeenCalled()
  })

  it('deletes each selected key once and preserves partial failures', async () => {
    const failure = { response: { status: 403, data: { detail: 'Forbidden' } } }
    del.mockImplementation((url: string) => url === '/keys/2'
      ? Promise.reject(failure)
      : Promise.resolve({ data: { message: 'deleted' } }))

    const result = await bulkDelete([1, 2, 1, 3])

    expect(del.mock.calls).toEqual([['/keys/1'], ['/keys/2'], ['/keys/3']])
    expect(result).toEqual({ succeededIds: [1, 3], failures: [{ id: 2, error: failure }] })
  })

  it('limits bulk delete requests in flight and handles an empty selection', async () => {
    const settle: Array<() => void> = []
    let inFlight = 0
    let peak = 0
    del.mockImplementation(() => new Promise((resolve) => {
      inFlight++
      peak = Math.max(peak, inFlight)
      settle.push(() => {
        inFlight--
        resolve({ data: { message: 'deleted' } })
      })
    }))

    expect(await bulkDelete([])).toEqual({ succeededIds: [], failures: [] })
    const pending = bulkDelete([1, 2, 3, 4, 5, 6])
    expect(del).toHaveBeenCalledTimes(5)
    settle.slice(0, 5).forEach((finish) => finish())
    await flushPromises()
    expect(del).toHaveBeenCalledTimes(6)
    settle[5]()
    await pending
    expect(peak).toBe(5)
  })
})
