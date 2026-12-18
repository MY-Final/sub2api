export interface VisibilityTimer {
  start: () => void
  stop: () => void
  isActive: () => boolean
}

export function createVisibilityTimer(callback: () => void, intervalMs: number): VisibilityTimer {
  let timerId: ReturnType<typeof setInterval> | null = null
  let active = false

  const isHidden = () => typeof document !== 'undefined' && document.hidden

  const clear = () => {
    if (timerId !== null) {
      clearInterval(timerId)
      timerId = null
    }
  }

  const schedule = () => {
    if (!active || timerId !== null || isHidden()) return
    timerId = setInterval(callback, intervalMs)
  }

  const handleVisibilityChange = () => {
    if (isHidden()) clear()
    else schedule()
  }

  return {
    start() {
      if (active) return
      active = true
      if (typeof document !== 'undefined') {
        document.addEventListener('visibilitychange', handleVisibilityChange)
      }
      schedule()
    },
    stop() {
      if (!active) return
      active = false
      clear()
      if (typeof document !== 'undefined') {
        document.removeEventListener('visibilitychange', handleVisibilityChange)
      }
    },
    isActive() {
      return active
    },
  }
}
