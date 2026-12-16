import { beforeEach, describe, expect, it, vi } from 'vitest'

const { getMock, postMock, putMock, deleteMock } = vi.hoisted(() => ({
  getMock: vi.fn(),
  postMock: vi.fn(),
  putMock: vi.fn(),
  deleteMock: vi.fn()
}))

vi.mock('../client', () => ({
  apiClient: {
    get: getMock,
    post: postMock,
    put: putMock,
    delete: deleteMock
  }
}))

import { getPublicInviteCode } from '../inviteCodes'
import {
  create,
  deleteCode,
  list,
  listClaims,
  update
} from '../admin/inviteCodes'
import type {
  CreateInviteCodeRequest,
  UpdateInviteCodeRequest
} from '@/types/inviteCode'

describe('invite code APIs', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getMock.mockResolvedValue({ data: {} })
    postMock.mockResolvedValue({ data: {} })
    putMock.mockResolvedValue({ data: {} })
    deleteMock.mockResolvedValue({ data: {} })
  })

  it('encodes the public invite code path', async () => {
    await getPublicInviteCode(' Winter 2026 ')

    expect(getMock).toHaveBeenCalledWith('/invite-codes/public/Winter%202026', {
      signal: undefined
    })
  })

  it('sends standard admin list, detail update, delete and claims requests', async () => {
    const signal = new AbortController().signal
    const createPayload: CreateInviteCodeRequest = {
      code: 'winter-2026',
      name: '冬季活动',
      campaign_tag: 'winter',
      remark: '',
      enabled: true,
      max_claims: 100,
      starts_at: null,
      ends_at: null,
      inviter_user_id: null,
      invitee_bonus_reward: '0',
      inviter_bonus_reward: '0'
    }
    const updatePayload: UpdateInviteCodeRequest = {
      name: '冬季活动',
      campaign_tag: 'winter',
      remark: '',
      enabled: false,
      max_claims: 0,
      starts_at: null,
      ends_at: null,
      inviter_user_id: null,
      invitee_bonus_reward: '0',
      inviter_bonus_reward: '0'
    }

    await list(
      2,
      50,
      {
        keyword: '  winter  ',
        enabled: false,
        campaign_tag: '  campaign ',
        start_at: '2026-12-01',
        end_at: '2026-12-31',
        timezone: 'Asia/Shanghai'
      },
      { signal }
    )
    expect(getMock).toHaveBeenCalledWith('/admin/invite-codes', {
      params: {
        page: 2,
        page_size: 50,
        keyword: 'winter',
        enabled: false,
        campaign_tag: 'campaign',
        start_at: '2026-12-01',
        end_at: '2026-12-31',
        timezone: 'Asia/Shanghai'
      },
      signal
    })

    await listClaims(7, 3, 30, { signal })
    expect(getMock).toHaveBeenLastCalledWith('/admin/invite-codes/7/claims', {
      params: { page: 3, page_size: 30 },
      signal
    })

    await create(createPayload)
    expect(postMock).toHaveBeenCalledWith('/admin/invite-codes', createPayload)

    await update(7, updatePayload)
    expect(putMock).toHaveBeenCalledWith('/admin/invite-codes/7', updatePayload)

    await deleteCode(7)
    expect(deleteMock).toHaveBeenCalledWith('/admin/invite-codes/7')
  })
})
