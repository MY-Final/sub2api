import { apiClient } from '../client'
import type {
  CreateInviteCodeRequest,
  DeleteInviteCodeResponse,
  InviteCode,
  InviteCodeClaimsResponse,
  InviteCodeListFilters,
  InviteCodeListResponse,
  UpdateInviteCodeRequest
} from '@/types/inviteCode'

export async function list(
  page: number = 1,
  pageSize: number = 20,
  filters?: InviteCodeListFilters,
  options?: { signal?: AbortSignal }
): Promise<InviteCodeListResponse> {
  const params: Record<string, string | number | boolean> = {
    page,
    page_size: pageSize
  }
  const keyword = filters?.keyword?.trim()
  if (keyword) {
    params.keyword = keyword
  }
  if (filters?.enabled !== undefined) {
    params.enabled = filters.enabled
  }
  const campaignTag = filters?.campaign_tag?.trim()
  if (campaignTag) {
    params.campaign_tag = campaignTag
  }
  if (filters?.start_at) {
    params.start_at = filters.start_at
  }
  if (filters?.end_at) {
    params.end_at = filters.end_at
  }
  if (filters?.timezone) {
    params.timezone = filters.timezone
  }
  const { data } = await apiClient.get<InviteCodeListResponse>('/admin/invite-codes', {
    params,
    signal: options?.signal
  })
  return data
}

export async function getById(id: number): Promise<InviteCode> {
  const { data } = await apiClient.get<InviteCode>(`/admin/invite-codes/${id}`)
  return data
}

export async function create(request: CreateInviteCodeRequest): Promise<InviteCode> {
  const { data } = await apiClient.post<InviteCode>('/admin/invite-codes', request)
  return data
}

export async function update(id: number, request: UpdateInviteCodeRequest): Promise<InviteCode> {
  const { data } = await apiClient.put<InviteCode>(`/admin/invite-codes/${id}`, request)
  return data
}

export async function deleteCode(id: number): Promise<DeleteInviteCodeResponse> {
  const { data } = await apiClient.delete<DeleteInviteCodeResponse>(`/admin/invite-codes/${id}`)
  return data
}

export async function listClaims(
  id: number,
  page: number = 1,
  pageSize: number = 20,
  options?: { signal?: AbortSignal }
): Promise<InviteCodeClaimsResponse> {
  const { data } = await apiClient.get<InviteCodeClaimsResponse>(
    `/admin/invite-codes/${id}/claims`,
    {
      params: { page, page_size: pageSize },
      signal: options?.signal
    }
  )
  return data
}

export const inviteCodesAPI = {
  list,
  getById,
  create,
  update,
  delete: deleteCode,
  listClaims
}

export default inviteCodesAPI
