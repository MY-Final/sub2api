import { apiClient } from './client'
import type { LedgerListParams, UserLedgerResponse } from '@/types/finance'
import { cleanLedgerListParams } from '@/utils/ledger'

export async function getMyLedger(
  params: LedgerListParams = {},
): Promise<UserLedgerResponse> {
  const { data } = await apiClient.get<UserLedgerResponse>('/user/ledger', {
    params: cleanLedgerListParams(params, true),
  })
  return data
}

export const ledgerAPI = {
  getMyLedger,
}

export default ledgerAPI
