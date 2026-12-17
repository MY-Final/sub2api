import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, nextTick, ref } from 'vue'
import { buildApiUrl } from '@/api/url'
import { refreshAuthTokens } from '@/api/tokenRefresh'
import {
  useUsageLiveRefresh,
  type UseUsageLiveRefreshOptions,
} from '@/composables/useUsageLiveRefresh'

vi.mock('@/api/tokenRefresh', () => ({
  refreshAuthTokens: vi.fn(),
}))

const encoder = new TextEncoder()

interface TestEventStream {
  response: Response
  enqueue: (chunk: string) => void
  close: () => void
}

function createEventStream(signal?: AbortSignal | null): TestEventStream {
  let controller!: ReadableStreamDefaultController<Uint8Array>
  const stream = new ReadableStream<Uint8Array>({
    start(nextController) {
      controller = nextController
    },
  })
  const abort = () => {
    try {
      controller.error(new DOMException('Aborted', 'AbortError'))
    } catch {
      // The stream may already be closed by the test.
    }
  }
  if (signal?.aborted) abort()
  else signal?.addEventListener('abort', abort, { once: true })

  return {
    response: {
      ok: true,
      status: 200,
      body: stream,
    } as Response,
    enqueue(chunk: string) {
      controller.enqueue(encoder.encode(chunk))
    },
    close() {
      try {
        controller.close()
      } catch {
        // The stream may already be errored by an abort.
      }
    },
  }
}

function mountLiveRefresh(options: UseUsageLiveRefreshOptions) {
  let live!: ReturnType<typeof useUsageLiveRefresh>
  const wrapper = mount(defineComponent({
    setup() {
      live = useUsageLiveRefresh(options)
      return () => h('div')
    },
  }))
  return { wrapper, live }
}

describe('useUsageLiveRefresh', () => {
  let streams: TestEventStream[] = []
  let fetchMock: ReturnType<typeof vi.fn>
  let wrappers: Array<ReturnType<typeof mount>> = []

  const mountTracked = (options: UseUsageLiveRefreshOptions) => {
    const mounted = mountLiveRefresh(options)
    wrappers.push(mounted.wrapper)
    return mounted
  }

  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
    localStorage.setItem('auth_token', 'token-1')
    streams = []
    wrappers = []
    vi.mocked(refreshAuthTokens).mockReset()
    fetchMock = vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
      const stream = createEventStream(init?.signal)
      streams.push(stream)
      return Promise.resolve(stream.response)
    })
  })

  afterEach(() => {
    for (const wrapper of wrappers) {
      wrapper.unmount()
    }
    for (const stream of streams) {
      stream.close()
    }
    vi.useRealTimers()
  })

  it('connects with bearer auth, parses split SSE frames, and throttles live refreshes', async () => {
    const onRefresh = vi.fn().mockResolvedValue(undefined)
    const { wrapper, live } = mountTracked({
      isAdmin: false,
      onRefresh,
      storageKey: 'usage:live-test',
      fetchImpl: fetchMock as unknown as typeof fetch,
    })
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(fetchMock).toHaveBeenCalledWith(
      buildApiUrl('/usage/stream'),
      expect.objectContaining({
        method: 'GET',
        cache: 'no-store',
        credentials: 'same-origin',
        headers: {
          Authorization: 'Bearer token-1',
          Accept: 'text/event-stream',
          'Cache-Control': 'no-cache',
        },
      })
    )

    streams[0].enqueue('event: ready\ndata: {"refresh_interval_ms":1000}\n\nevent: cha')
    await flushPromises()
    expect(live.status.value).toBe('connected')
    expect(live.connected.value).toBe(true)

    streams[0].enqueue('nged\ndata: {}\n\n')
    await flushPromises()
    expect(live.refreshIntervalMs.value).toBe(1000)
    expect(onRefresh).toHaveBeenCalledTimes(1)

    streams[0].enqueue('event: changed\ndata: {}\n\n')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(999)
    await flushPromises()
    expect(onRefresh).toHaveBeenCalledTimes(1)

    await vi.advanceTimersByTimeAsync(1)
    await flushPromises()
    expect(onRefresh).toHaveBeenCalledTimes(2)

    const signal = (fetchMock.mock.calls[0][1] as RequestInit).signal!
    wrapper.unmount()
    wrappers = wrappers.filter((item) => item !== wrapper)
    expect(signal.aborted).toBe(true)
    expect(live.connected.value).toBe(false)
  })

  it('uses the admin stream path and treats resync as a refresh trigger', async () => {
    const onRefresh = vi.fn().mockResolvedValue(undefined)
    const { live } = mountTracked({
      isAdmin: true,
      onRefresh,
      storageKey: 'usage:admin-live-test',
      fetchImpl: fetchMock as unknown as typeof fetch,
    })
    await flushPromises()

    expect(fetchMock.mock.calls[0][0]).toBe(buildApiUrl('/admin/usage/stream'))
    streams[0].enqueue('event: ready\ndata: {"refresh_interval_ms":5000}\n\n')
    await flushPromises()
    expect(live.refreshIntervalMs.value).toBe(5000)
    expect(onRefresh).not.toHaveBeenCalled()

    streams[0].enqueue('event: resync\ndata: {}\n\n')
    await flushPromises()
    expect(onRefresh).toHaveBeenCalledTimes(1)
  })

  it('pauses on page suspension and offline events, then catches up after reconnecting', async () => {
    const paused = ref(true)
    const onRefresh = vi.fn().mockResolvedValue(undefined)
    const { live } = mountTracked({
      isAdmin: false,
      paused,
      onRefresh,
      storageKey: 'usage:pause-test',
      fetchImpl: fetchMock as unknown as typeof fetch,
    })
    await flushPromises()
    expect(fetchMock).not.toHaveBeenCalled()
    expect(live.status.value).toBe('paused')

    paused.value = false
    await nextTick()
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(1)
    streams[0].enqueue('event: ready\ndata: {"refresh_interval_ms":3000}\n\n')
    await flushPromises()
    expect(live.connected.value).toBe(true)

    const firstSignal = (fetchMock.mock.calls[0][1] as RequestInit).signal!
    window.dispatchEvent(new Event('offline'))
    await flushPromises()
    expect(firstSignal.aborted).toBe(true)
    expect(live.status.value).toBe('paused')

    window.dispatchEvent(new Event('online'))
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(2)
    streams[1].enqueue('event: ready\ndata: {"refresh_interval_ms":3000}\n\n')
    await flushPromises()
    expect(onRefresh).toHaveBeenCalledTimes(1)
    expect(live.connected.value).toBe(true)
  })

  it('refreshes an expired access token once after an SSE 401 response', async () => {
    const onRefresh = vi.fn().mockResolvedValue(undefined)
    vi.mocked(refreshAuthTokens).mockImplementation(async () => {
      localStorage.setItem('auth_token', 'token-2')
      return {
        access_token: 'token-2',
        refresh_token: 'refresh-2',
        expires_in: 3600,
        token_type: 'Bearer',
      }
    })
    fetchMock
      .mockImplementationOnce(() => Promise.resolve({ ok: false, status: 401, body: null } as Response))
      .mockImplementation((_input: RequestInfo | URL, init?: RequestInit) => {
        const stream = createEventStream(init?.signal)
        streams.push(stream)
        return Promise.resolve(stream.response)
      })

    const { live } = mountTracked({
      isAdmin: false,
      onRefresh,
      storageKey: 'usage:401-test',
      fetchImpl: fetchMock as unknown as typeof fetch,
    })
    await flushPromises()
    await flushPromises()

    expect(refreshAuthTokens).toHaveBeenCalledWith({ failedAccessToken: 'token-1' })
    expect(fetchMock).toHaveBeenCalledTimes(2)
    expect((fetchMock.mock.calls[1][1] as RequestInit).headers).toMatchObject({
      Authorization: 'Bearer token-2',
    })

    streams[0].enqueue('event: ready\ndata: {"refresh_interval_ms":3000}\n\n')
    await flushPromises()
    expect(live.connected.value).toBe(true)
  })

  it('reconnects with exponential backoff after network failures', async () => {
    fetchMock.mockRejectedValue(new Error('network down'))
    const { live } = mountTracked({
      isAdmin: false,
      onRefresh: vi.fn(),
      storageKey: 'usage:backoff-test',
      reconnectBaseDelayMs: 100,
      reconnectMaxDelayMs: 250,
      fetchImpl: fetchMock as unknown as typeof fetch,
    })
    await flushPromises()
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(live.status.value).toBe('reconnecting')

    await vi.advanceTimersByTimeAsync(99)
    expect(fetchMock).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(1)
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(2)

    await vi.advanceTimersByTimeAsync(199)
    expect(fetchMock).toHaveBeenCalledTimes(2)
    await vi.advanceTimersByTimeAsync(1)
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(3)

    await vi.advanceTimersByTimeAsync(250)
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(4)
  })

  it('persists refresh modes and supports fixed-interval polling', async () => {
    localStorage.setItem('usage:mode-test', '5')
    const onRefresh = vi.fn().mockResolvedValue(undefined)
    const { live } = mountTracked({
      isAdmin: false,
      onRefresh,
      storageKey: 'usage:mode-test',
      fetchImpl: fetchMock as unknown as typeof fetch,
    })
    expect(live.mode.value).toBe('5')
    expect(live.status.value).toBe('auto')
    expect(fetchMock).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(4999)
    expect(onRefresh).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)
    await flushPromises()
    expect(onRefresh).toHaveBeenCalledTimes(1)

    live.setMode('off')
    await nextTick()
    await flushPromises()
    expect(localStorage.getItem('usage:mode-test')).toBe('off')
    expect(live.status.value).toBe('off')

    await vi.advanceTimersByTimeAsync(10000)
    expect(onRefresh).toHaveBeenCalledTimes(1)

    live.setMode('live')
    await nextTick()
    await flushPromises()
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(live.status.value).toBe('connecting')
  })
})
