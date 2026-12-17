import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import enMessages from '@/i18n/locales/en'

const financeMessages = {
  title: 'Manual Credits',
  actions: {
    export: 'Export CSV',
    create: 'New Manual Credit',
    detail: 'Details',
    reverse: 'Reverse',
  },
  summary: {
    count: 'Records',
    paidAmount: 'Paid Amount',
    bonusAmount: 'Bonus Amount',
    totalAmount: 'Total Amount',
  },
  status: {
    completed: 'Completed',
    reversed: 'Reversed',
  },
  filters: {
    keyword: 'Keyword',
    keywordPlaceholder: 'Search keyword',
    allStatuses: 'All statuses',
    userId: 'User ID',
    userIdPlaceholder: 'User ID',
    operatorId: 'Operator ID',
    operatorIdPlaceholder: 'Operator ID',
    startAt: 'Start date',
    endAt: 'End date',
    reset: 'Reset',
    invalidUserId: 'User ID must be a positive integer',
    invalidOperatorId: 'Operator ID must be a positive integer',
    dateRangeInvalid: 'Start date must not be after end date',
  },
  export: {
    exporting: 'Exporting...',
    orders: 'Export Orders',
    refunds: 'Export Refunds',
    rebates: 'Export Rebates',
    success: 'Export completed',
    failed: 'Export failed',
  },
  form: {
    title: 'New Manual Credit',
    confirmTitle: 'Confirm Manual Credit',
    user: 'User',
    userSelectPlaceholder: 'Select user',
    userPlaceholder: 'Search user by email or username',
    noUserFound: 'No users found',
    userSearchFailed: 'User search failed',
    changeUser: 'Change user',
    selectUserRequired: 'Select a user',
    paidAmount: 'Paid amount',
    bonusAmount: 'Bonus amount',
    amountPlaceholder: '0.00',
    amountHint: 'Up to 8 decimal places',
    amountInvalid: 'Enter a valid non-negative amount with up to 8 decimals',
    amountTooLarge: 'Amount exceeds the maximum limit',
    amountZero: 'At least one amount must be greater than zero',
    reason: 'Reason',
    reasonPlaceholder: 'Enter the reason',
    reasonRequired: 'Reason is required',
    reasonTooLong: 'Reason must be at most 500 characters',
    reference: 'Reference',
    referencePlaceholder: 'External reference',
    referenceTooLong: 'Reference must be at most 128 characters',
    remark: 'Remark',
    remarkPlaceholder: 'Optional remark',
    remarkTooLong: 'Remark must be at most 500 characters',
    confirmPaidDelta: 'Paid balance increase',
    confirmBonusDelta: 'Bonus balance increase',
    confirmTotalDelta: 'Total balance increase',
    confirmHint: 'Review the amounts before submitting',
    next: 'Next',
    back: 'Back',
    submit: 'Submit',
    submitting: 'Submitting...',
    success: 'Manual credit created',
    successReplayed: 'Manual credit replayed',
  },
  detail: {
    title: 'Manual Credit Details',
    loading: 'Loading...',
    retry: 'Retry',
    reason: 'Reason',
    operator: 'Operator',
    idempotencyKey: 'Idempotency key',
    reference: 'Reference',
    remark: 'Remark',
    reversedSection: 'Reversal',
    reversedAt: 'Reversed at',
    reversalOperator: 'Reversal operator',
    reversalReason: 'Reversal reason',
    balanceChange: 'Balance change',
    before: 'Before',
    after: 'After',
    paidBalance: 'Paid balance',
    bonusBalance: 'Bonus balance',
    totalBalance: 'Total balance',
    operations: 'Operations',
    noOperations: 'No operations',
    operationDeltas: 'Deltas',
    operationBalanceBeforeAfter: 'Before / After',
    operationTarget: 'Target user',
    associatedReversal: 'Reversal record',
    operationTypes: {
      manual_credit: 'Manual credit',
      manual_credit_reversal: 'Manual credit reversal',
    },
  },
  reverse: {
    title: 'Reverse Manual Credit',
    confirmTitle: 'Confirm Reversal',
    description: 'This deducts the original paid and bonus amounts.',
    reason: 'Reversal reason',
    reasonPlaceholder: 'Enter the reversal reason',
    reasonRequired: 'Reversal reason is required',
    reasonTooLong: 'Reversal reason must be at most 500 characters',
    deductPaid: 'Paid balance deduction',
    deductBonus: 'Bonus balance deduction',
    next: 'Next',
    back: 'Back',
    submit: 'Confirm Reversal',
    submitting: 'Submitting...',
    success: 'Manual credit reversed',
    successReplayed: 'Manual credit reversal replayed',
  },
  errors: {
    IDEMPOTENCY_KEY_CONFLICT: 'Idempotency key conflicts with a different request',
    INSUFFICIENT_BALANCE_FOR_REVERSAL: 'Insufficient balance for reversal',
    MANUAL_CREDIT_ALREADY_REVERSED: 'Manual credit has already been reversed',
  },
}

function buildTestMessages() {
  const base = enMessages as Record<string, any>
  return {
    ...base,
    admin: {
      ...(base.admin ?? {}),
      finance: {
        ...(base.admin?.finance ?? {}),
        ...financeMessages,
        errors: {
          ...(base.admin?.finance?.errors ?? {}),
          ...financeMessages.errors,
        },
      },
    },
  }
}

export function createFinanceTestI18n() {
  return createI18n({
    legacy: false,
    locale: 'en',
    fallbackLocale: 'en',
    missingWarn: false,
    fallbackWarn: false,
    messages: { en: buildTestMessages() },
  })
}

export function createFinanceTestPinia() {
  const pinia = createPinia()
  setActivePinia(pinia)
  return pinia
}
