import { onBeforeUnmount, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { buildApiUrl } from '@/api/url'
import {
  CONSOLE_EVENT_READY,
  CONSOLE_EVENT_TOPICS,
  type ConsoleEventHandlers,
} from '@/types/consoleEvents'

const DEFAULT_CONSOLE_EVENT_PATH = '/console/events'

export interface UseConsoleEventsOptions extends ConsoleEventHandlers {
  url?: MaybeRefOrGetter<string>
  enabled?: MaybeRefOrGetter<boolean>
  eventSourceFactory?: (url: string) => EventSource
}

function resolveConsoleEventURL(path: string): string {
  const trimmed = path.trim() || DEFAULT_CONSOLE_EVENT_PATH
  if (/^[a-z][a-z\d+.-]*:\/\//i.test(trimmed) || trimmed.startsWith('//')) {
    return trimmed
  }
  return buildApiUrl(trimmed)
}

export function useConsoleEvents(options: UseConsoleEventsOptions = {}) {
  let source: EventSource | null = null
  let boundListeners: Array<{ name: string; listener: EventListener }> = []

  function close(): void {
    if (!source) return
    for (const { name, listener } of boundListeners) {
      source.removeEventListener(name, listener)
    }
    boundListeners = []
    source.close()
    source = null
  }

  function connect(): void {
    close()
    if (!toValue(options.enabled ?? true)) return
    if (!options.eventSourceFactory && typeof EventSource === 'undefined') return

    const streamURL = resolveConsoleEventURL(toValue(options.url ?? DEFAULT_CONSOLE_EVENT_PATH))
    const nextSource = options.eventSourceFactory
      ? options.eventSourceFactory(streamURL)
      : new EventSource(streamURL)
    source = nextSource

    const bind = (name: string, handler?: () => void): void => {
      if (!handler) return
      const listener: EventListener = () => handler()
      nextSource.addEventListener(name, listener)
      boundListeners.push({ name, listener })
    }
    bind(CONSOLE_EVENT_READY, options.onReady)
    bind(CONSOLE_EVENT_TOPICS[0], options.onAnnouncements)
    bind(CONSOLE_EVENT_TOPICS[1], options.onNotice)
  }

  watch(
    [() => toValue(options.enabled ?? true), () => toValue(options.url ?? DEFAULT_CONSOLE_EVENT_PATH)],
    connect,
    { immediate: true }
  )
  onBeforeUnmount(close)

  return { close, reconnect: connect }
}
