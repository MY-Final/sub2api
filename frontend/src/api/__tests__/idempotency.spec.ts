import { describe, expect, it } from 'vitest'
import { PayloadBoundIdempotencyKey } from '../idempotency'

describe('PayloadBoundIdempotencyKey', () => {
  it('reuses the key for the same payload and changes it when the payload changes', () => {
    const key = new PayloadBoundIdempotencyKey()
    const payload = { amount: 10, user_id: 1 }
    const first = key.resolve(payload)
    expect(key.resolve({ ...payload })).toBe(first)
    expect(key.resolve({ amount: 11, user_id: 1 })).not.toBe(first)
  })

  it('generates a new key after reset', () => {
    const key = new PayloadBoundIdempotencyKey()
    const payload = { amount: 10, user_id: 1 }
    const first = key.resolve(payload)
    key.reset()
    expect(key.resolve(payload)).not.toBe(first)
  })
})
