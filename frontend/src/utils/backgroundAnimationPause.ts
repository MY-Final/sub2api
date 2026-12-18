const PAUSED_CLASS = 'background-animations-paused'

export function installBackgroundAnimationPause(): () => void {
  if (typeof document === 'undefined') return () => {}

  const sync = () => {
    document.documentElement.classList.toggle(PAUSED_CLASS, document.hidden)
    if (document.hidden) void document.documentElement.offsetWidth
  }

  sync()
  document.addEventListener('visibilitychange', sync)

  return () => {
    document.removeEventListener('visibilitychange', sync)
    document.documentElement.classList.remove(PAUSED_CLASS)
  }
}
