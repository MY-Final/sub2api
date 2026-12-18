import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createVisibilityTimer } from '@/utils/visibilityTimer'

let documentHidden = false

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
  vi.useFakeTimers()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('createVisibilityTimer', () => {
  it('隐藏期间暂停计时并在恢复可见后继续调度', () => {
    let calls = 0
    const timer = createVisibilityTimer(() => {
      calls += 1
    }, 1000)

    timer.start()
    vi.advanceTimersByTime(3000)
    expect(calls).toBe(3)

    setDocumentHidden(true)
    vi.advanceTimersByTime(5000)
    expect(calls).toBe(3)

    setDocumentHidden(false)
    vi.advanceTimersByTime(2000)
    expect(calls).toBe(5)
    timer.stop()
  })

  it('隐藏状态下启动不创建计时器，恢复可见后才开始计时', () => {
    let calls = 0
    documentHidden = true
    const timer = createVisibilityTimer(() => {
      calls += 1
    }, 1000)

    timer.start()
    vi.advanceTimersByTime(3000)
    expect(calls).toBe(0)

    setDocumentHidden(false)
    vi.advanceTimersByTime(2000)
    expect(calls).toBe(2)
    timer.stop()
  })

  it('停止后不再响应可见性变化', () => {
    let calls = 0
    const timer = createVisibilityTimer(() => {
      calls += 1
    }, 1000)

    timer.start()
    timer.stop()
    setDocumentHidden(true)
    setDocumentHidden(false)
    vi.advanceTimersByTime(5000)
    expect(calls).toBe(0)
    expect(timer.isActive()).toBe(false)
  })
})
