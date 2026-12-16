import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import InviteCodeFormDialog from '../components/InviteCodeFormDialog.vue'
import type { InviteCode } from '@/types/inviteCode'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

const BaseDialogStub = defineComponent({
  props: {
    show: { type: Boolean, default: false },
    title: { type: String, default: '' }
  },
  template: '<div v-if="show"><slot /><slot name="footer" /></div>'
})

const inviteCode: InviteCode = {
  id: 1,
  code: 'winter-2026',
  name: '冬季活动',
  campaign_tag: 'winter',
  remark: '',
  enabled: true,
  max_claims: 100,
  claimed_count: 10,
  remaining_claims: 90,
  unlimited: false,
  starts_at: null,
  ends_at: null,
  invitee_bonus_reward: '5.00000000',
  inviter_bonus_reward: '2.00000000',
  inviter_user_id: null,
  inviter_username: '',
  created_by: 1,
  created_by_username: 'admin',
  created_at: '2026-12-16T00:00:00Z',
  updated_at: '2026-12-16T00:00:00Z'
}

function mountDialog(props: {
  show: boolean
  mode: 'create' | 'edit'
  inviteCode?: InviteCode | null
}) {
  return mount(InviteCodeFormDialog, {
    props,
    global: {
      stubs: {
        BaseDialog: BaseDialogStub
      }
    }
  })
}

describe('InviteCodeFormDialog', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('validates name, code charset, claim limit, time range and rewards before creating', async () => {
    const wrapper = mountDialog({ show: true, mode: 'create' })

    await wrapper.get('form').trigger('submit.prevent')
    expect(wrapper.text()).toContain('admin.inviteCodes.validation.nameRequired')
    expect(wrapper.emitted('submit')).toBeUndefined()

    await wrapper.get('#invite-code-name').setValue('冬季活动')
    await wrapper.get('#invite-code-code').setValue('Bad Code!')
    await wrapper.get('form').trigger('submit.prevent')
    expect(wrapper.text()).toContain('admin.inviteCodes.validation.codeInvalid')
    expect(wrapper.emitted('submit')).toBeUndefined()

    await wrapper.get('#invite-code-code').setValue(' Winter-2026 ')
    await wrapper.get('#invite-code-max-claims').setValue('1000000001')
    await wrapper.get('#invite-code-starts-at').setValue('2026-12-18T10:00')
    await wrapper.get('#invite-code-ends-at').setValue('2026-12-18T10:00')
    await wrapper.get('#invite-code-invitee-reward').setValue('1.123456789')
    await wrapper.get('form').trigger('submit.prevent')

    expect(wrapper.text()).toContain('admin.inviteCodes.validation.maxClaimsInvalid')
    expect(wrapper.text()).toContain('admin.inviteCodes.validation.timeRangeInvalid')
    expect(wrapper.text()).toContain('admin.inviteCodes.validation.rewardInvalid')
    expect(wrapper.emitted('submit')).toBeUndefined()

    await wrapper.get('#invite-code-max-claims').setValue('25')
    await wrapper.get('#invite-code-ends-at').setValue('2026-12-19T10:00')
    await wrapper.get('#invite-code-invitee-reward').setValue('5.00000000')
    await wrapper.get('#invite-code-inviter-reward').setValue('2.5')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.emitted('submit')?.[0]?.[0]).toMatchObject({
      code: 'winter-2026',
      name: '冬季活动',
      enabled: true,
      max_claims: 25,
      invitee_bonus_reward: '5.00000000',
      inviter_bonus_reward: '2.5'
    })
  })

  it('keeps the code immutable and rejects a claim limit below the claimed count when editing', async () => {
    const wrapper = mountDialog({ show: true, mode: 'edit', inviteCode })

    expect(wrapper.get('#invite-code-code').attributes('readonly')).toBeDefined()
    expect(wrapper.text()).toContain('admin.inviteCodes.form.claimedCount')

    await wrapper.get('#invite-code-max-claims').setValue('5')
    await wrapper.get('form').trigger('submit.prevent')

    expect(wrapper.text()).toContain('admin.inviteCodes.validation.maxClaimsBelowClaimed')
    expect(wrapper.emitted('submit')).toBeUndefined()

    await wrapper.get('#invite-code-max-claims').setValue('0')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    const payload = wrapper.emitted('submit')?.[0]?.[0] as Record<string, unknown>
    expect(payload).toMatchObject({ max_claims: 0 })
    expect(payload).not.toHaveProperty('code')
    expect(payload).not.toHaveProperty('claimed_count')
  })
})
