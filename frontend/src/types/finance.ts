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

export type RefundSourceType = 'payment_order' | 'manual_credit'
export type RefundQueueStatus =
  | 'all'
  | 'unrefunded'
  | 'refundable'
  | 'processing'
  | 'refunded'
export type RefundState = 'refundable' | 'processing' | 'refunded'

export interface RefundQueueItem {
  source_type: RefundSourceType
  source_id: number
  user_id: number
  user_email: string
  user_username: string
  source_kind: string
  reference: string
  description: string
  source_status: string
  refund_state: RefundState
  amount: string
  paid_amount: string
  bonus_amount: string
  subscription_days: number
  online_eligible: boolean
  cash_eligible: boolean
  online_blocked_reason: string
  cash_blocked_reason: string
  created_at: string
  processed_at?: string | null
}

export interface RefundQueueList {
  items: RefundQueueItem[]
  total: number
  page: number
  page_size: number
  pages: number
}

export interface RefundQueueParams {
  page?: number
  page_size?: number
  user_id?: number
  source_type?: RefundSourceType | ''
  status?: RefundQueueStatus | ''
  keyword?: string
  start_at?: string
  end_at?: string
  timezone?: string
}

export interface RefundSourceDetail extends RefundQueueItem {
  pay_amount: string
  currency: string
  provider_key: string
  subscription_days: number
  current_balance: string
  current_paid_balance: string
  current_bonus_balance: string
}

export interface RefundRecord {
  id: number
  source_type: RefundSourceType
  source_id: number
  user_id: number
  operator_id: number
  batch_id?: number | null
  batch_item_id?: number | null
  refund_amount: string
  paid_amount: string
  bonus_amount: string
  subscription_days: number
  currency: string
  reason: string
  external_refund_completed: boolean
  created_at: string
}

export interface CashRefundRequest {
  reason: string
  external_refund_completed: boolean
}

export type RefundBatchStatus = 'pending' | 'running' | 'succeeded' | 'failed'
export type RefundBatchItemStatus = 'pending' | 'succeeded' | 'failed'

export interface RefundBatchItemKey {
  source_type: RefundSourceType
  source_id: number
}

export interface CreateRefundBatchRequest {
  reason: string
  external_refund_completed: boolean
  items: RefundBatchItemKey[]
}

export interface RefundBatchItem {
  id: number
  batch_id: number
  sequence_no: number
  source_type: RefundSourceType
  source_id: number
  user_id: number
  user_email: string
  user_username: string
  reference: string
  description: string
  refund_amount: string
  paid_amount: string
  bonus_amount: string
  subscription_days: number
  status: RefundBatchItemStatus
  error_code: string
  error_message: string
  refund_record_id?: number | null
  processed_at?: string | null
  created_at: string
  updated_at: string
}

export interface RefundBatch {
  id: number
  operator_id: number
  reason: string
  mode: 'cash'
  status: RefundBatchStatus
  idempotency_key: string
  total_count: number
  processed_count: number
  succeeded_count: number
  failed_count: number
  error_message: string
  started_at?: string | null
  finished_at?: string | null
  created_at: string
  updated_at: string
  items?: RefundBatchItem[]
}

export interface RefundBatchListParams {
  page?: number
  page_size?: number
  status?: RefundBatchStatus | ''
}

export interface RefundBatchListResponse {
  items: RefundBatch[]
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
