import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { installBackgroundAnimationPause } from '@/utils/backgroundAnimationPause'

let documentHidden = false
let cleanup: (() => void) | null = null

function setDocumentHidden(value: boolean) {
  documentHidden = value
  document.dispatchEvent(new Event('visibilitychange'))
}

beforeEach(() => {
  documentHidden = false
  Object.defineProperty(document, 'hidden', {
    configurable: true,
    get: () => documentHidden,
  })
  document.documentElement.classList.remove('background-animations-paused')
})

afterEach(() => {
  cleanup?.()
  cleanup = null
})

describe('installBackgroundAnimationPause', () => {
  it('隐藏时暂停动画并在恢复可见后解除暂停', () => {
    cleanup = installBackgroundAnimationPause()

    expect(document.documentElement.classList.contains('background-animations-paused')).toBe(false)

    setDocumentHidden(true)
    expect(document.documentElement.classList.contains('background-animations-paused')).toBe(true)

    setDocumentHidden(false)
    expect(document.documentElement.classList.contains('background-animations-paused')).toBe(false)
  })

  it('隐藏状态下安装会立即暂停动画', () => {
    documentHidden = true
    cleanup = installBackgroundAnimationPause()

    expect(document.documentElement.classList.contains('background-animations-paused')).toBe(true)
  })

  it('清理后移除监听与暂停类', () => {
    cleanup = installBackgroundAnimationPause()
    setDocumentHidden(true)
    cleanup()
    cleanup = null

    expect(document.documentElement.classList.contains('background-animations-paused')).toBe(false)
    setDocumentHidden(true)
    expect(document.documentElement.classList.contains('background-animations-paused')).toBe(false)
  })
})
