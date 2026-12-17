import { computed, onBeforeUnmount, ref, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { buildApiUrl } from '@/api/url'
import { refreshAuthTokens } from '@/api/tokenRefresh'

export const USAGE_REFRESH_MODES = ['live', 'off', '5', '10', '30'] as const
export type UsageRefreshMode = (typeof USAGE_REFRESH_MODES)[number]
export type UsageRefreshStatus = 'off' | 'paused' | 'auto' | 'connecting' | 'connected' | 'reconnecting'

export interface UseUsageLiveRefreshOptions {
  isAdmin: boolean
  onRefresh: () => Promise<void> | void
  paused?: MaybeRefOrGetter<boolean>
  defaultMode?: UsageRefreshMode
  storageKey?: string
  fetchImpl?: typeof fetch
  reconnectBaseDelayMs?: number
  reconnectMaxDelayMs?: number
}

const DEFAULT_STORAGE_KEY = 'usage:refresh-mode'
const USER_REFRESH_INTERVAL_MS = 3000
const ADMIN_REFRESH_INTERVAL_MS = 5000
const MIN_REFRESH_INTERVAL_MS = 500
const MAX_REFRESH_INTERVAL_MS = 60000
const DEFAULT_RECONNECT_BASE_DELAY_MS = 1000
const DEFAULT_RECONNECT_MAX_DELAY_MS = 30000

export function isUsageRefreshMode(value: unknown): value is UsageRefreshMode {
  return typeof value === 'string' && (USAGE_REFRESH_MODES as readonly string[]).includes(value)
}

function readStoredMode(storageKey: string, fallback: UsageRefreshMode): UsageRefreshMode {
  if (typeof localStorage === 'undefined') return fallback
  try {
    const stored = localStorage.getItem(storageKey)
    return isUsageRefreshMode(stored) ? stored : fallback
  } catch {
    return fallback
  }
}

function readAuthToken(): string | null {
  if (typeof localStorage === 'undefined') return null
  try {
    const token = localStorage.getItem('auth_token')
    return token && token.trim() ? token : null
  } catch {
    return null
  }
}

function parseRefreshInterval(data: string): number | null {
  try {
    const parsed = JSON.parse(data) as { refresh_interval_ms?: unknown }
    const interval = Number(parsed.refresh_interval_ms)
    if (!Number.isFinite(interval) || interval <= 0) return null
    return Math.min(Math.max(Math.round(interval), MIN_REFRESH_INTERVAL_MS), MAX_REFRESH_INTERVAL_MS)
  } catch {
    return null
  }
}

function consumeSSEBlocks(buffer: string, dispatch: (event: string, data: string) => void): string {
  let remaining = buffer
  while (true) {
    const separator = remaining.match(/\r?\n\r?\n/)
    if (!separator || separator.index === undefined) return remaining
    const block = remaining.slice(0, separator.index)
    remaining = remaining.slice(separator.index + separator[0].length)

    let eventName = ''
    const dataLines: string[] = []
    for (const line of block.split(/\r?\n/)) {
      if (!line || line.startsWith(':')) continue
      const colonIndex = line.indexOf(':')
      const field = colonIndex === -1 ? line : line.slice(0, colonIndex)
      let value = colonIndex === -1 ? '' : line.slice(colonIndex + 1)
      if (value.startsWith(' ')) value = value.slice(1)
      if (field === 'event') eventName = value
      else if (field === 'data') dataLines.push(value)
    }

    if (eventName) dispatch(eventName, dataLines.join('\n'))
  }
}

export function useUsageLiveRefresh(options: UseUsageLiveRefreshOptions) {
  const storageKey = options.storageKey ?? DEFAULT_STORAGE_KEY
  const reconnectBaseDelayMs = options.reconnectBaseDelayMs ?? DEFAULT_RECONNECT_BASE_DELAY_MS
  const reconnectMaxDelayMs = options.reconnectMaxDelayMs ?? DEFAULT_RECONNECT_MAX_DELAY_MS
  const streamPath = options.isAdmin ? '/admin/usage/stream' : '/usage/stream'
  const fetchImpl: typeof fetch = options.fetchImpl ?? ((input, init) => globalThis.fetch(input, init))

  let unmounted = false
  let manualDisconnected = false
  let streamGeneration = 0
  let reconnectAttempt = 0
  let hasConnectedOnce = false
  let refreshInFlight = false
  let refreshQueued = false
  let lastAutoRefreshAt = 0
  let abortController: AbortController | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let refreshTimer: ReturnType<typeof setTimeout> | null = null
  let autoTimer: ReturnType<typeof setTimeout> | null = null

  const mode = ref<UsageRefreshMode>(readStoredMode(storageKey, options.defaultMode ?? 'live'))
  const connected = ref(false)
  const pending = ref(false)
  const status = ref<UsageRefreshStatus>(
    mode.value === 'off' ? 'off' : mode.value === 'live' ? 'paused' : 'auto'
  )
  const refreshIntervalMs = ref(options.isAdmin ? ADMIN_REFRESH_INTERVAL_MS : USER_REFRESH_INTERVAL_MS)
  const hidden = ref(typeof document !== 'undefined' && document.hidden)
  const online = ref(typeof navigator === 'undefined' || navigator.onLine !== false)
  const paused = computed(() => Boolean(toValue(options.paused ?? false)))
  const suspended = computed(() => paused.value || hidden.value || !online.value)
  const autoIntervalSeconds = computed<number | null>(() => {
    if (mode.value === 'live' || mode.value === 'off') return null
    return Number(mode.value)
  })

  const clearTimer = (timer: ReturnType<typeof setTimeout> | null): null => {
    if (timer !== null) clearTimeout(timer)
    return null
  }

  const clearRefreshTimer = () => {
    refreshTimer = clearTimer(refreshTimer)
  }

  const clearReconnectTimer = () => {
    reconnectTimer = clearTimer(reconnectTimer)
  }

  const clearAutoTimer = () => {
    autoTimer = clearTimer(autoTimer)
  }

  const cancelStream = () => {
    streamGeneration += 1
    if (abortController) {
      abortController.abort()
      abortController = null
    }
    connected.value = false
  }

  const isCurrentStream = (generation: number, controller: AbortController) => (
    generation === streamGeneration && !controller.signal.aborted && !unmounted
  )

  const scheduleLiveRefresh = () => {
    if (unmounted || mode.value !== 'live' || suspended.value) return
    pending.value = true
    if (refreshTimer !== null) return
    const elapsed = lastAutoRefreshAt > 0 ? Date.now() - lastAutoRefreshAt : Number.POSITIVE_INFINITY
    const wait = Math.max(0, refreshIntervalMs.value - elapsed)
    if (wait === 0) {
      void runRefresh('live')
      return
    }
    refreshTimer = setTimeout(() => {
      refreshTimer = null
      if (!unmounted && mode.value === 'live' && !suspended.value) void runRefresh('live')
    }, wait)
  }

  const scheduleAutoRefresh = () => {
    clearAutoTimer()
    const seconds = autoIntervalSeconds.value
    if (seconds === null || unmounted || suspended.value || manualDisconnected) return
    autoTimer = setTimeout(() => {
      autoTimer = null
      if (
        unmounted
        || suspended.value
        || manualDisconnected
        || autoIntervalSeconds.value !== seconds
      ) return
      void runRefresh('auto')
    }, seconds * 1000)
  }

  const runRefresh = async (trigger: 'live' | 'auto') => {
    if (trigger === 'live' && (mode.value !== 'live' || suspended.value || unmounted)) return
    if (refreshInFlight) {
      if (trigger === 'live') refreshQueued = true
      pending.value = true
      return
    }

    refreshInFlight = true
    pending.value = true
    try {
      await options.onRefresh()
    } catch {
      // SSE and polling refreshes must keep running when a single request fails.
    } finally {
      refreshInFlight = false
      if (trigger === 'live') lastAutoRefreshAt = Date.now()

      if (mode.value === 'live' && !suspended.value) {
        if (refreshQueued) {
          refreshQueued = false
          scheduleLiveRefresh()
        }
      } else if (
        mode.value !== 'off'
        && !suspended.value
        && !manualDisconnected
        && autoIntervalSeconds.value !== null
      ) {
        scheduleAutoRefresh()
      }

      pending.value = refreshInFlight || refreshQueued || refreshTimer !== null
    }
  }

  const scheduleReconnect = (generation: number) => {
    if (generation !== streamGeneration || unmounted || !canRunLive()) return
    connected.value = false
    status.value = 'reconnecting'
    clearReconnectTimer()
    const delay = Math.min(
      reconnectBaseDelayMs * 2 ** Math.min(reconnectAttempt, 10),
      reconnectMaxDelayMs
    )
    reconnectAttempt += 1
    reconnectTimer = setTimeout(() => {
      reconnectTimer = null
      if (generation !== streamGeneration) return
      connectLive()
    }, delay)
  }

  const handleLiveEvent = (eventName: string, data: string, generation: number) => {
    if (generation !== streamGeneration) return
    if (eventName === 'ready') {
      const interval = parseRefreshInterval(data)
      if (interval !== null) refreshIntervalMs.value = interval
      connected.value = true
      status.value = 'connected'
      reconnectAttempt = 0
      if (hasConnectedOnce) {
        lastAutoRefreshAt = 0
        scheduleLiveRefresh()
      } else {
        hasConnectedOnce = true
      }
      return
    }
    if (eventName === 'heartbeat') {
      connected.value = true
      status.value = 'connected'
      return
    }
    if (eventName === 'changed' || eventName === 'resync') {
      scheduleLiveRefresh()
    }
  }

  const readLiveStream = async (
    body: ReadableStream<Uint8Array>,
    generation: number,
    controller: AbortController
  ) => {
    const reader = body.getReader()
    const decoder = new TextDecoder()
    let buffer = ''
    try {
      while (isCurrentStream(generation, controller)) {
        const chunk = await reader.read()
        if (chunk.done) break
        if (!chunk.value) continue
        buffer += decoder.decode(chunk.value, { stream: true })
        buffer = consumeSSEBlocks(buffer, (event, data) => handleLiveEvent(event, data, generation))
      }
      if (!isCurrentStream(generation, controller)) return
      buffer += decoder.decode()
      consumeSSEBlocks(buffer, (event, data) => handleLiveEvent(event, data, generation))
    } finally {
      reader.releaseLock()
    }
  }

  const consumeLiveStream = async (generation: number, controller: AbortController) => {
    let refreshedFor401 = false
    try {
      while (isCurrentStream(generation, controller)) {
        const token = readAuthToken()
        if (!token) {
          connected.value = false
          status.value = 'paused'
          return
        }

        let response: Response
        try {
          response = await fetchImpl(buildApiUrl(streamPath), {
            method: 'GET',
            headers: {
              Authorization: `Bearer ${token}`,
              Accept: 'text/event-stream',
              'Cache-Control': 'no-cache',
            },
            cache: 'no-store',
            credentials: 'same-origin',
            signal: controller.signal,
          })
        } catch {
          if (isCurrentStream(generation, controller)) scheduleReconnect(generation)
          return
        }
        if (!isCurrentStream(generation, controller)) return

        if (response.status === 401 && !refreshedFor401) {
          refreshedFor401 = true
          try {
            await refreshAuthTokens({ failedAccessToken: token })
          } catch {
            if (isCurrentStream(generation, controller)) scheduleReconnect(generation)
            return
          }
          if (!isCurrentStream(generation, controller)) return
          continue
        }

        if (!response.ok || !response.body) {
          scheduleReconnect(generation)
          return
        }

        await readLiveStream(response.body, generation, controller)
        if (isCurrentStream(generation, controller)) scheduleReconnect(generation)
        return
      }
    } catch {
      if (isCurrentStream(generation, controller)) scheduleReconnect(generation)
    }
  }

  const canRunLive = () => (
    !unmounted
    && !manualDisconnected
    && mode.value === 'live'
    && !suspended.value
  )

  const connectLive = () => {
    if (!canRunLive()) return
    if (!readAuthToken()) {
      cancelStream()
      status.value = 'paused'
      return
    }

    cancelStream()
    streamGeneration += 1
    const generation = streamGeneration
    const controller = new AbortController()
    abortController = controller
    status.value = reconnectAttempt > 0 ? 'reconnecting' : 'connecting'
    void consumeLiveStream(generation, controller)
  }

  const synchronize = () => {
    clearRefreshTimer()
    clearReconnectTimer()
    clearAutoTimer()
    refreshQueued = false

    if (mode.value === 'off') {
      cancelStream()
      pending.value = refreshInFlight
      status.value = 'off'
      return
    }

    if (suspended.value || manualDisconnected) {
      cancelStream()
      pending.value = refreshInFlight
      status.value = 'paused'
      return
    }

    if (mode.value === 'live') {
      reconnectAttempt = 0
      connectLive()
      return
    }

    cancelStream()
    status.value = 'auto'
    scheduleAutoRefresh()
  }

  const setMode = (nextMode: UsageRefreshMode) => {
    if (!isUsageRefreshMode(nextMode)) return
    manualDisconnected = false
    try {
      localStorage.setItem(storageKey, nextMode)
    } catch {
      // Storage can be unavailable in private browsing; the mode still applies in memory.
    }
    if (mode.value === nextMode) {
      synchronize()
      return
    }
    mode.value = nextMode
  }

  const reconnect = () => {
    manualDisconnected = false
    reconnectAttempt = 0
    synchronize()
  }

  const disconnect = () => {
    manualDisconnected = true
    synchronize()
  }

  const handleVisibilityChange = () => {
    hidden.value = document.hidden
  }
  const handleOnline = () => {
    online.value = true
  }
  const handleOffline = () => {
    online.value = false
  }

  watch([mode, suspended], synchronize, { immediate: true })

  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', handleVisibilityChange)
  }
  if (typeof window !== 'undefined') {
    window.addEventListener('online', handleOnline)
    window.addEventListener('offline', handleOffline)
  }

  onBeforeUnmount(() => {
    unmounted = true
    cancelStream()
    clearRefreshTimer()
    clearReconnectTimer()
    clearAutoTimer()
    pending.value = false
    if (typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', handleVisibilityChange)
    }
    if (typeof window !== 'undefined') {
      window.removeEventListener('online', handleOnline)
      window.removeEventListener('offline', handleOffline)
    }
  })

  return {
    mode,
    status,
    connected,
    pending,
    refreshIntervalMs,
    setMode,
    reconnect,
    disconnect,
  }
}
