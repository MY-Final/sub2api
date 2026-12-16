import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { TicketAttachment as TicketAttachmentRecord } from '@/api/tickets'
import TicketAttachment from '../components/TicketAttachment.vue'

const api = vi.hoisted(() => ({
  adminAttachment: vi.fn(),
  userAttachment: vi.fn()
}))

vi.mock('@/api/tickets', () => ({
  adminTicketsAPI: {
    getAttachment: api.adminAttachment
  },
  userTicketsAPI: {
    getAttachment: api.userAttachment
  }
}))

const originalCreateObjectURL = URL.createObjectURL
const originalRevokeObjectURL = URL.revokeObjectURL
const createObjectURL = vi.fn(() => 'blob:ticket-shot')
const revokeObjectURL = vi.fn()

function attachment(overrides: Partial<TicketAttachmentRecord> = {}): TicketAttachmentRecord {
  return {
    id: 8,
    name: 'error.png',
    content_type: 'image/png',
    size: 128,
    expires_at: Math.floor(Date.now() / 1000) + 3600,
    ...overrides
  }
}

function mountAttachment(record: TicketAttachmentRecord = attachment()) {
  return mount(TicketAttachment, {
    props: {
      ticketId: 5,
      attachment: record,
      scope: 'admin' as const
    },
    global: {
      stubs: {
        BaseDialog: {
          props: ['show'],
          template: '<div v-if="show"><slot /></div>'
        }
      }
    }
  })
}

describe('TicketAttachment', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    Object.defineProperty(URL, 'createObjectURL', {
      configurable: true,
      writable: true,
      value: createObjectURL
    })
    Object.defineProperty(URL, 'revokeObjectURL', {
      configurable: true,
      writable: true,
      value: revokeObjectURL
    })
  })

  afterEach(() => {
    Object.defineProperty(URL, 'createObjectURL', {
      configurable: true,
      writable: true,
      value: originalCreateObjectURL
    })
    Object.defineProperty(URL, 'revokeObjectURL', {
      configurable: true,
      writable: true,
      value: originalRevokeObjectURL
    })
  })

  it('加载管理员附件并以 Blob URL 展示，卸载时释放', async () => {
    const blob = new Blob(['png'], { type: 'image/png' })
    api.adminAttachment.mockResolvedValue(blob)
    const wrapper = mountAttachment()
    await flushPromises()

    expect(api.adminAttachment).toHaveBeenCalledWith(5, 8)
    expect(api.userAttachment).not.toHaveBeenCalled()
    expect(createObjectURL).toHaveBeenCalledWith(blob)
    expect(wrapper.get('[data-testid="ticket-attachment"] img').attributes('src')).toBe(
      'blob:ticket-shot'
    )

    wrapper.unmount()
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:ticket-shot')
  })

  it('超过有效期时直接展示过期状态且不请求附件', async () => {
    const wrapper = mountAttachment(
      attachment({ expires_at: Math.floor(Date.now() / 1000) - 10 })
    )
    await flushPromises()

    expect(api.adminAttachment).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="ticket-attachment-expired"]').text()).toContain('截图已过期')
  })

  it('接口返回 410 时展示过期状态', async () => {
    api.adminAttachment.mockRejectedValueOnce({ status: 410, reason: 'TICKET_IMAGE_EXPIRED' })
    const wrapper = mountAttachment()
    await flushPromises()

    expect(api.adminAttachment).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-testid="ticket-attachment-expired"]').text()).toContain('截图已过期')
  })
})
