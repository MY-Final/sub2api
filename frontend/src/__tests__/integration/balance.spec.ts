import { afterEach, beforeAll, describe, expect, it } from 'vitest'
import { DOMWrapper, enableAutoUnmount, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import UserBalanceModal from '@/components/admin/user/UserBalanceModal.vue'
import BalanceBreakdown from '@/components/common/BalanceBreakdown.vue'
import { i18n, initI18n } from '@/i18n'
import type { AdminUser } from '@/types'

enableAutoUnmount(afterEach)
beforeAll(initI18n)

function openBalanceModal(operation: 'add' | 'subtract') {
  const user = {
    id: 1,
    email: 'balance@example.com',
    balance: 0.3,
    paid_balance: 0.1,
    bonus_balance: 0.2,
    frozen_paid_balance: 1,
    frozen_bonus_balance: 2
  } as AdminUser
  mount(UserBalanceModal, {
    props: { show: true, operation, user },
    global: { plugins: [createPinia(), i18n] }
  })
  const dialog = new DOMWrapper(document.body).get('[role="dialog"]')
  const [paid, bonus] = dialog.findAll('input[type="number"]')
  const submit = dialog.get('button[type="submit"]')
  return { dialog, paid, bonus, submit }
}

describe('实充与赠送余额', () => {
  it('允许只赠送余额，拒绝负数和超过八位小数的金额', async () => {
    const { dialog, paid, bonus, submit } = openBalanceModal('add')
    expect(submit.attributes('disabled')).toBeDefined()
    await bonus.setValue('0.00000001')
    expect(dialog.text()).toContain('$0.30000001')
    expect(submit.attributes('disabled')).toBeUndefined()
    await paid.setValue('-0.1')
    expect(submit.attributes('disabled')).toBeDefined()
    await paid.setValue('0.000000001')
    expect(submit.attributes('disabled')).toBeDefined()
  })

  it('逐项校验扣减金额，全部扣减只使用可用余额', async () => {
    const { dialog, paid, bonus, submit } = openBalanceModal('subtract')
    await paid.setValue('0.11')
    expect(submit.attributes('disabled')).toBeDefined()
    await paid.setValue('0')
    await bonus.setValue('0.21')
    expect(submit.attributes('disabled')).toBeDefined()
    await dialog.get('form button[type="button"]').trigger('click')
    expect((paid.element as HTMLInputElement).value).toBe('0.1')
    expect((bonus.element as HTMLInputElement).value).toBe('0.2')
    expect(dialog.text()).toContain('$0.00')
    expect(submit.attributes('disabled')).toBeUndefined()
  })

  it('区分缺少分项数据的旧记录与实际金额为零的记录', async () => {
    const breakdown = mount(BalanceBreakdown, { global: { plugins: [i18n] } })
    expect(breakdown.text()).toBe('')
    await breakdown.setProps({ paid: 0, bonus: null })
    expect(breakdown.text()).toBe(`${i18n.global.t('common.paid')} $0.00`)
  })
})
