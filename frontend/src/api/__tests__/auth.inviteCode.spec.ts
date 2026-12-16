import { beforeEach, describe, expect, it, vi } from 'vitest'

const { postMock } = vi.hoisted(() => ({ postMock: vi.fn() }))

vi.mock('../client', () => ({
  apiClient: { post: postMock }
}))

import { register } from '../auth'

const authResponse = {
  access_token: 'token',
  token_type: 'Bearer',
  user: {
    id: 1,
    username: 'user',
    email: 'user@example.com'
  }
}

describe('auth registration invite code bridge', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    sessionStorage.clear()
    window.history.replaceState({}, '', '/')
    postMock.mockResolvedValue({ data: authResponse })
  })

  it('attaches the pending invite_code from the email-verification URL query', async () => {
    window.history.replaceState({}, '', '/email-verify?invite_code=%20WINTER-2026%20')

    await register({
      email: 'user@example.com',
      password: 'secret-123',
      verify_code: '123456'
    })

    expect(postMock).toHaveBeenCalledWith('/auth/register', {
      email: 'user@example.com',
      password: 'secret-123',
      verify_code: '123456',
      invite_code: 'winter-2026'
    })
  })

  it('uses an explicit invite_code without being overwritten by pending data', async () => {
    window.history.replaceState({}, '', '/email-verify?invite_code=pending-code')

    await register({
      email: 'user@example.com',
      password: 'secret-123',
      invite_code: 'explicit-code'
    })

    expect(postMock).toHaveBeenCalledWith('/auth/register', {
      email: 'user@example.com',
      password: 'secret-123',
      invite_code: 'explicit-code'
    })
  })

  it('does not add invite_code without pending data or an explicit field', async () => {
    await register({
      email: 'user@example.com',
      password: 'secret-123'
    })

    expect(postMock).toHaveBeenCalledWith('/auth/register', {
      email: 'user@example.com',
      password: 'secret-123'
    })
  })
})
