type ViewTransitionDocument = Document & {
  startViewTransition?: (callback: () => void) => {
    finished: Promise<void>
  }
}

export function applyThemeChange(dark: boolean, updateState: () => void): void {
  const root = document.documentElement
  const apply = () => {
    updateState()
    root.classList.toggle('dark', dark)
  }
  const startViewTransition = (document as ViewTransitionDocument).startViewTransition
  if (!startViewTransition || root.classList.contains('theme-transitioning')) {
    apply()
    return
  }

  root.classList.add('theme-transitioning')
  const transition = startViewTransition.call(document, apply)
  void transition.finished.finally(() => {
    root.classList.remove('theme-transitioning')
  })
}
