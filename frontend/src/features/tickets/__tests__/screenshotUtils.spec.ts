import { describe, expect, it } from 'vitest'
import {
  createTicketRequestKey,
  detectTicketImageMime,
  extractClipboardImageFiles,
  extractDroppedFiles,
  prepareScreenshotFiles
} from '../screenshotUtils'

const pngBytes = new Uint8Array([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3])
const jpegBytes = new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 1, 2, 3])
const gifBytes = new Uint8Array([0x47, 0x49, 0x46, 0x38, 0x39, 0x61])

function imageFile(bytes: Uint8Array, name: string, type = ''): File {
  return new File([bytes], name, { type })
}

describe('ticket screenshot utilities', () => {
  it('根据文件内容识别 PNG 与 JPEG 签名', () => {
    expect(detectTicketImageMime(pngBytes)).toBe('image/png')
    expect(detectTicketImageMime(jpegBytes)).toBe('image/jpeg')
    expect(detectTicketImageMime(gifBytes)).toBeNull()
  })

  it('将 PNG/JPEG 转为 Data URL 并限制总数量', async () => {
    const prepared = await prepareScreenshotFiles([
      imageFile(pngBytes, 'panel.png', 'image/png'),
      imageFile(jpegBytes, '', 'image/jpeg')
    ])
    expect(prepared).toHaveLength(2)
    expect(prepared[0].mime).toBe('image/png')
    expect(prepared[0].data.startsWith('data:image/png;base64,')).toBe(true)
    expect(prepared[0].size).toBe(pngBytes.length)
    expect(prepared[1].mime).toBe('image/jpeg')
    expect(prepared[1].name).toBe('screenshot-2.jpg')
    expect(prepared[1].data.startsWith('data:image/jpeg;base64,')).toBe(true)

    await expect(
      prepareScreenshotFiles(
        [imageFile(pngBytes, 'a.png'), imageFile(pngBytes, 'b.png')],
        2
      )
    ).rejects.toThrow('最多上传 3 张截图')
  })

  it('拒绝非 PNG/JPEG 文件与超限文件', async () => {
    await expect(
      prepareScreenshotFiles([imageFile(gifBytes, 'anim.gif', 'image/gif')])
    ).rejects.toThrow('仅支持 PNG 或 JPEG')

    const oversized = new File([new Uint8Array(5 * 1024 * 1024 + 1)], 'big.png', {
      type: 'image/png'
    })
    await expect(prepareScreenshotFiles([oversized])).rejects.toThrow('不能超过 5 MB')
  })

  it('提取剪贴板与拖放图片文件', () => {
    const pasted = imageFile(pngBytes, 'paste.png', 'image/png')
    const event = {
      clipboardData: { files: [pasted], items: [] }
    } as unknown as ClipboardEvent
    expect(extractClipboardImageFiles(event)).toEqual([pasted])

    const dropped = imageFile(jpegBytes, 'drop.jpg', 'image/jpeg')
    const dropEvent = {
      dataTransfer: { files: [dropped] }
    } as unknown as DragEvent
    expect(extractDroppedFiles(dropEvent)).toEqual([dropped])
  })

  it('生成不同的幂等请求标识', () => {
    expect(createTicketRequestKey()).not.toBe(createTicketRequestKey())
  })
})
