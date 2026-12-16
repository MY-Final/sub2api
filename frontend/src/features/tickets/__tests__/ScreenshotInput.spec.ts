import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import ScreenshotInput from '../components/ScreenshotInput.vue'
import type { SelectedScreenshot } from '../screenshotUtils'

const pngBytes = new Uint8Array([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3])

function screenshot(id: string): SelectedScreenshot {
  return {
    id,
    name: `${id}.png`,
    mime: 'image/png',
    size: pngBytes.length,
    data: 'data:image/png;base64,iVBORw=='
  }
}

describe('ScreenshotInput', () => {
  it('选择 PNG 文件后输出 Data URL 并支持移除', async () => {
    const wrapper = mount(ScreenshotInput, {
      props: { modelValue: [] }
    })
    const input = wrapper.get('input[type="file"]')
    const file = new File([pngBytes], 'evidence.png', { type: 'image/png' })
    Object.defineProperty(input.element, 'files', {
      configurable: true,
      value: [file]
    })
    await input.trigger('change')
    await vi.waitFor(() => {
      expect(wrapper.emitted('update:modelValue')).toBeTruthy()
    })
    const emitted = wrapper.emitted('update:modelValue')?.[0]?.[0] as SelectedScreenshot[]
    expect(emitted).toHaveLength(1)
    expect(emitted[0].name).toBe('evidence.png')
    expect(emitted[0].data.startsWith('data:image/png;base64,')).toBe(true)

    const withFile = mount(ScreenshotInput, {
      props: { modelValue: [screenshot('old')] }
    })
    await withFile.get('[aria-label="移除 old.png"]').trigger('click')
    expect(withFile.emitted('update:modelValue')?.[0]).toEqual([[]])
  })

  it('达到三张上限后阻止继续添加并提示错误', async () => {
    const wrapper = mount(ScreenshotInput, {
      props: {
        modelValue: [screenshot('a'), screenshot('b'), screenshot('c')]
      }
    })
    await wrapper.get('[data-testid="ticket-screenshot-dropzone"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('最多上传 3 张截图')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })
})
