import type { PaymentOrder } from '@/types/payment'

export type ManualCreditStatus = 'completed' | 'reversed'

export type FinancialOperationType = 'manual_credit' | 'manual_credit_reversal'

export interface ManualCredit {
  id: number
  user_id: number
  user_email: string
  user_username: string
  paid_amount: string
  bonus_amount: string
  total_amount: string
  reason: string
  reference: string
  remark: string
  idempotency_key: string
  operator_id: number
  operator_username: string
  status: ManualCreditStatus
  created_at: string
  reversed_at: string | null
  reversal_reason: string
  reversal_operator_id: number | null
  reversal_operator_username: string
}

export interface ManualCreditSummary {
  count: number
  paid_amount: string
  bonus_amount: string
  total_amount: string
}

export interface ManualCreditListResponse {
  items: ManualCredit[]
  total: number
  page: number
  page_size: number
  pages: number
  summary: ManualCreditSummary
}

export interface ManualCreditListParams {
  page?: number
  page_size?: number
  user_id?: number
  operator_id?: number
  start_at?: string
  end_at?: string
  timezone?: string
  keyword?: string
  status?: ManualCreditStatus | ''
}

export interface BalanceSnapshot {
  balance: string
  paid_balance: string
  bonus_balance: string
}

export interface FinancialOperation {
  id: number
  operation_type: FinancialOperationType
  operator_id: number
  operator_username: string
  target_user_id: number
  manual_credit_id: number
  reversal_id: number | null
  paid_delta: string
  bonus_delta: string
  paid_before: string
  bonus_before: string
  paid_after: string
  bonus_after: string
  reason: string
  created_at: string
}

export interface ManualCreditDetail {
  record: ManualCredit
  before: BalanceSnapshot
  after: BalanceSnapshot
  operations: FinancialOperation[]
}

export interface CreateManualCreditRequest {
  user_id: number
  paid_amount: string
  bonus_amount: string
  reason: string
  reference: string
  remark: string
}

export interface ReverseManualCreditRequest {
  reason: string
}

export interface FinanceMutationResult<T> {
  data: T
  replayed: boolean
}

export interface ManualCreditExportResult {
  blob: Blob
  filename: string
}

export interface FinanceUserOption {
  id: number
  email: string
  username: string
}

export interface AdminOrderExportRow extends Omit<PaymentOrder, 'refund_requested_by'> {
  user_email?: string
  user_name?: string
  user_notes?: string | null
  payment_trade_no?: string
  refund_at?: string | null
  refund_requested_by?: string | number | null
  failed_at?: string | null
  failed_reason?: string | null
  updated_at?: string
}

export interface LedgerListParams {
  page?: number
  page_size?: number
  user_id?: number
  operator_id?: number
  operation?: string
  keyword?: string
  start_at?: string
  end_at?: string
  timezone?: string
}

export interface LedgerCreditItem {
  operation: string
  paid_in: string
  bonus_in: string
  total_in: string
  count: number
}

export interface LedgerSummary {
  total_balance: string
  paid_balance: string
  bonus_balance: string
  frozen_balance: string
  frozen_paid_balance: string
  frozen_bonus_balance: string
  range_paid_cost: string
  range_bonus_cost: string
  range_total_cost: string
  range_requests: number
  today_checkin_amount: string
  today_checkin_users: number
  debt_users: number
  debt_amount: string
  credits: LedgerCreditItem[]
}

export interface LedgerCostSummary {
  paid_cost: string
  bonus_cost: string
  total_cost: string
  requests: number
}

export interface LedgerDailyUsage {
  user_id: number
  user_email: string
  user_username: string
  date: string
  paid_cost: string
  bonus_cost: string
  total_cost: string
  requests: number
}

export interface LedgerDailyUsagePage {
  items: LedgerDailyUsage[]
  total: number
  page: number
  page_size: number
  pages: number
  summary: LedgerCostSummary
}

export interface LedgerTransaction {
  id: number
  user_id: number
  user_email: string
  user_username: string
  operation: string
  reference: string
  operator_id: number | null
  operator_username: string
  reason: string
  paid_delta: string
  bonus_delta: string
  paid_after: string
  bonus_after: string
  frozen_paid_after: string
  frozen_bonus_after: string
  created_at: string
}

export interface LedgerTransactionPage {
  items: LedgerTransaction[]
  total: number
  page: number
  page_size: number
  pages: number
}

export interface UserLedgerSnapshot {
  balance: string
  paid_balance: string
  bonus_balance: string
  frozen_balance: string
  frozen_paid_balance: string
  frozen_bonus_balance: string
}

export interface UserLedgerResponse {
  snapshot: UserLedgerSnapshot
  items: LedgerTransaction[]
  total: number
  page: number
  page_size: number
  pages: number
}
