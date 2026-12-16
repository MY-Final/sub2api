import type { BasePaginationResponse } from '@/types'

export interface InviteCode {
  id: number
  code: string
  name: string
  campaign_tag: string
  remark: string
  enabled: boolean
  max_claims: number
  claimed_count: number
  remaining_claims: number | null
  unlimited: boolean
  starts_at: string | null
  ends_at: string | null
  invitee_bonus_reward: string
  inviter_bonus_reward: string
  inviter_user_id: number | null
  inviter_username: string
  created_by: number
  created_by_username: string
  created_at: string
  updated_at: string
}

export interface InviteCodeSummary {
  total_codes: number
  enabled_count: number
  total_claimed: number
  unlimited_count: number
}

export interface InviteCodeListResponse extends BasePaginationResponse<InviteCode> {
  summary: InviteCodeSummary
}

export interface InviteCodeListFilters {
  keyword?: string
  enabled?: boolean
  campaign_tag?: string
  start_at?: string
  end_at?: string
  timezone?: string
}

export interface CreateInviteCodeRequest {
  code: string
  name: string
  campaign_tag: string
  remark: string
  enabled: boolean
  max_claims: number
  starts_at: string | null
  ends_at: string | null
  inviter_user_id: number | null
  invitee_bonus_reward: string
  inviter_bonus_reward: string
}

export type UpdateInviteCodeRequest = Omit<CreateInviteCodeRequest, 'code'>

export interface InviteCodeClaim {
  id: number
  invite_code_id: number
  user_id: number
  username: string
  email: string
  inviter_user_id: number | null
  inviter_username: string
  claimed_at: string
  reward_status: 'credited' | 'no_reward'
  failure_reason: string
  invitee_reward_amount: string
  inviter_reward_amount: string
}

export type InviteCodeClaimsResponse = BasePaginationResponse<InviteCodeClaim>

export interface DeleteInviteCodeResponse {
  id: number
}

export interface PublicInviteCodeValidation {
  available: boolean
  code: string
  name: string
  campaign_tag: string
  required: boolean
  unlimited: boolean
  remaining_claims: number | null
  reason_code: string
}
