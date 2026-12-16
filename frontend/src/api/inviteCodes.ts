import { apiClient } from './client'
import type { PublicInviteCodeValidation } from '@/types/inviteCode'

export async function getPublicInviteCode(
  code: string,
  options?: { signal?: AbortSignal }
): Promise<PublicInviteCodeValidation> {
  const normalized = code.trim()
  const { data } = await apiClient.get<PublicInviteCodeValidation>(
    `/invite-codes/public/${encodeURIComponent(normalized)}`,
    { signal: options?.signal }
  )
  return data
}

export const inviteCodesAPI = {
  getPublicInviteCode
}

export default inviteCodesAPI
