const balanceFormatter = new Intl.NumberFormat('en-US', {
  style: 'currency',
  currency: 'USD',
  minimumFractionDigits: 2,
  maximumFractionDigits: 8
})

export const formatBalanceAmount = balanceFormatter.format

export function isBalanceType(type: string): boolean {
  return type === 'balance' || type === 'admin_balance' || type === 'affiliate_balance'
}

export function hasBalanceAllocation(type: string): boolean {
  return type === 'balance' || type === 'admin_balance'
}

export function balanceTotal(paid: number, bonus: number): number {
  if (![paid, bonus].every(amount => Number.isFinite(amount) && amount >= 0 && Number(amount.toFixed(8)) === amount)) {
    return 0
  }
  return Number((paid + bonus).toFixed(8))
}
