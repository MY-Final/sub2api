import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import AnnouncementImagesEditor from '../AnnouncementImagesEditor.vue'
import type { AnnouncementImage } from '@/types/announcementImages'

const { uploadImage, getImage, showError } = vi.hoisted(() => ({
  uploadImage: vi.fn(),
  getImage: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    announcements: {
      uploadImage,
      getImage
    }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError })
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
    locale: { value: 'zh-CN' }
  })
}))

const uploadedImage: AnnouncementImage = {
  id: 7,
  content_type: 'image/png',
  size: 4,
  width: 1,
  height: 1,
  created_at: '2026-12-16T10:00:00Z'
}

describe('AnnouncementImagesEditor', () => {
  beforeEach(() => {
    uploadImage.mockReset()
    getImage.mockReset()
    showError.mockReset()
    getImage.mockResolvedValue(new Blob(['data'], { type: 'image/png' }))
    Object.defineProperty(URL, 'createObjectURL', {
      configurable: true,
      writable: true,
      value: vi.fn(() => 'blob:announcement-image')
    })
    Object.defineProperty(URL, 'revokeObjectURL', {
      configurable: true,
      writable: true,
      value: vi.fn()
    })
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('uploads selected images and appends them to the model', async () => {
    uploadImage.mockResolvedValue(uploadedImage)
    const wrapper = mount(AnnouncementImagesEditor, {
      props: { modelValue: [] },
      global: { stubs: { Icon: true, Teleport: true } }
    })

    const input = wrapper.get('input[type="file"]')
    const file = new File([new Uint8Array([1, 2, 3, 4])], 'notice.png', { type: 'image/png' })
    Object.defineProperty(input.element, 'files', {
      configurable: true,
      value: [file]
    })
    await input.trigger('change')

    await vi.waitFor(() => expect(uploadImage).toHaveBeenCalledTimes(1))
    expect(uploadImage).toHaveBeenCalledWith('AQIDBA==')
    await flushPromises()
    const updates = wrapper.emitted('update:modelValue') ?? []
    expect(updates[updates.length - 1]).toEqual([[uploadedImage]])

    await wrapper.setProps({ modelValue: [uploadedImage] })
    await vi.waitFor(() => expect(getImage).toHaveBeenCalledWith(7, expect.any(Object)))
    await vi.waitFor(() => expect(wrapper.find('img').exists()).toBe(true))

    await wrapper.get('button[aria-label="Announcement image #7"]').trigger('click')
    expect(wrapper.findAll('img')).toHaveLength(2)

    await wrapper.get('button[aria-label="common.remove"]').trigger('click')
    const removeUpdates = wrapper.emitted('update:modelValue') ?? []
    expect(removeUpdates[removeUpdates.length - 1]).toEqual([[]])
  })

  it('rejects selections beyond the nine image limit', async () => {
    const existing: AnnouncementImage[] = Array.from({ length: 8 }, (_, index) => ({
      ...uploadedImage,
      id: index + 1
    }))
    const wrapper = mount(AnnouncementImagesEditor, {
      props: { modelValue: existing },
      global: { stubs: { Icon: true, Teleport: true } }
    })
    const input = wrapper.get('input[type="file"]')
    const files = [
      new File(['a'], 'a.png', { type: 'image/png' }),
      new File(['b'], 'b.png', { type: 'image/png' })
    ]
    Object.defineProperty(input.element, 'files', {
      configurable: true,
      value: files
    })
    await input.trigger('change')
    await flushPromises()

    expect(uploadImage).not.toHaveBeenCalled()
    expect(showError).toHaveBeenCalledTimes(1)
  })
})
