#!/usr/bin/env node

import { spawn } from 'node:child_process'
import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises'
import { existsSync } from 'node:fs'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { gunzipSync } from 'node:zlib'

const scriptDir = dirname(fileURLToPath(import.meta.url))
const repoRoot = resolve(scriptDir, '../..')
const chromeCandidates = [
  process.env.CHROME_PATH,
  'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',
  'C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe',
  'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe',
  'C:\\Program Files\\Microsoft\\Edge\\Application\\msedge.exe',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
].filter(Boolean)

const ROUTES = [
  { path: '/home', name: '首页', auth: false },
  { path: '/login', name: '登录', auth: false },
  { path: '/register', name: '注册', auth: false },
  { path: '/dashboard', name: '用户仪表盘', auth: true, chartUpdate: true, switchPaths: ['/keys', '/usage', '/dashboard'] },
  { path: '/key-usage', name: 'Key 用量', auth: false },
  { path: '/usage', name: '用量记录', auth: true, chartUpdate: true, switchPaths: ['/keys', '/dashboard', '/usage'] },
  { path: '/keys', name: 'API Keys', auth: true, modalSelector: '[data-tour="keys-create-btn"]', switchPaths: ['/usage', '/dashboard', '/keys'] },
  { path: '/available-channels', name: '可用渠道', auth: true },
  { path: '/admin/dashboard', name: '管理仪表盘', auth: true, chartUpdate: true, switchPaths: ['/admin/users', '/admin/audit-logs', '/admin/dashboard'] },
  { path: '/admin/ops', name: 'Ops 仪表盘', auth: true, switchPaths: ['/admin/dashboard', '/admin/users', '/admin/ops'] },
  { path: '/admin/channels/monitor', name: '渠道监控管理', auth: true, modalSelectorText: ['创建监控', '新建监控', 'Create Monitor'] },
  { path: '/monitor', name: '渠道监控', auth: true, modalSelector: '[data-testid="monitor-card"], main article, main button[class*="rounded-2xl"]', autoRefreshStorageKey: 'channel-status-auto-refresh' },
  { path: '/admin/users', name: '用户管理', auth: true, modalSelectorText: ['创建用户', '新建用户', 'Create User'], switchPaths: ['/admin/audit-logs', '/admin/dashboard', '/admin/users'] },
  { path: '/admin/audit-logs', name: '审计日志', auth: true, modalSelectorText: ['详情', 'Detail'], switchPaths: ['/admin/users', '/admin/dashboard', '/admin/audit-logs'] },
  { path: '/admin/channels/pricing', name: '渠道定价', auth: true, modalSelectorText: ['创建渠道', '新建渠道', 'Create Channel'] },
  { path: '/admin/settings', name: '系统设置', auth: true },
]

const DEFAULT_SCENARIOS = ['cold', 'warm', 'idle', 'scroll', 'sidebar', 'dropdown', 'route-switch']
const ALL_SCENARIOS = ['cold', 'warm', 'idle', 'scroll', 'sidebar', 'dropdown', 'modal', 'route-switch', 'chart-update', 'theme-toggle', 'auto-refresh', 'background', 'sse']

function parseArgs(argv) {
  const args = {}
  for (let index = 0; index < argv.length; index += 1) {
    const token = argv[index]
    if (!token.startsWith('--')) continue
    const key = token.slice(2)
    const next = argv[index + 1]
    if (!next || next.startsWith('--')) {
      args[key] = true
    } else {
      args[key] = next
      index += 1
    }
  }
  return args
}

const args = parseArgs(process.argv.slice(2))
const baseUrl = String(args['base-url'] || 'http://127.0.0.1:43173').replace(/\/$/, '')
const backendUrl = String(args['backend-url'] || 'http://127.0.0.1:18080').replace(/\/$/, '')
const cpuSlowdown = Number(args.cpu || 4)
const [viewportWidth, viewportHeight] = String(args.viewport || '1440x900').split('x').map(Number)
const viewport = { width: viewportWidth, height: viewportHeight, name: viewportWidth <= 500 ? 'mobile' : 'desktop' }
const durationMs = Number(args.duration || 4000)
const settleMs = Number(args.settle || 1200)
const backgroundDurationMs = Number(args['background-duration'] || 32000)
const label = String(args.label || 'baseline')
const outputPath = resolve(repoRoot, String(args.output || `tools/perf/results/${label}-${viewport.name}.json`))
const traceMode = Boolean(args.trace)
const injectCss = args['inject-css'] ? String(args['inject-css']) : ''
const injectJs = args['inject-js'] ? String(args['inject-js']) : ''
const email = String(process.env.PERF_EMAIL || args.email || 'admin@sub2api.test')
const password = String(process.env.PERF_PASSWORD || args.password || '')
const routesArg = String(args.routes || 'core')
const scenariosArg = String(args.scenarios || DEFAULT_SCENARIOS.join(','))
const scenarios = scenariosArg === 'all' ? ALL_SCENARIOS : scenariosArg.split(',').map((value) => value.trim()).filter(Boolean)

const CORE_ROUTES = ['/home', '/login', '/register', '/dashboard', '/key-usage', '/usage', '/keys', '/available-channels', '/admin/dashboard', '/admin/ops', '/admin/channels/monitor', '/monitor', '/admin/users', '/admin/audit-logs', '/admin/channels/pricing', '/admin/settings']
const selectedPaths = routesArg === 'all' ? ROUTES.map((route) => route.path) : routesArg === 'core' ? CORE_ROUTES : routesArg.split(',').map((value) => value.trim()).filter(Boolean)
const selectedRoutes = selectedPaths.map((routePath) => ROUTES.find((route) => route.path === routePath) || { path: routePath, name: routePath, auth: routePath.startsWith('/admin') || !['/home', '/login', '/register', '/key-usage'].includes(routePath) })

class CDPClient {
  constructor(url) {
    this.url = url
    this.sequence = 0
    this.pending = new Map()
    this.handlers = new Map()
    this.waiters = []
  }

  async connect() {
    this.socket = new WebSocket(this.url)
    await new Promise((resolveConnect, rejectConnect) => {
      this.socket.addEventListener('open', resolveConnect, { once: true })
      this.socket.addEventListener('error', rejectConnect, { once: true })
    })
    this.socket.addEventListener('message', (event) => this.handleMessage(JSON.parse(String(event.data))))
  }

  handleMessage(message) {
    if (message.id) {
      const entry = this.pending.get(message.id)
      if (!entry) return
      this.pending.delete(message.id)
      if (message.error) entry.reject(new Error(`${entry.method}: ${message.error.message}`))
      else entry.resolve(message.result || {})
      return
    }

    const matchedWaiters = []
    for (const waiter of this.waiters) {
      if (waiter.method !== message.method) continue
      if (waiter.sessionId && waiter.sessionId !== message.sessionId) continue
      waiter.resolve(message.params || {})
      matchedWaiters.push(waiter)
    }
    this.waiters = this.waiters.filter((waiter) => !matchedWaiters.includes(waiter))

    for (const handler of this.handlers.get(message.method) || []) {
      handler(message.params || {}, message.sessionId)
    }
  }

  send(method, params = {}, sessionId) {
    const id = ++this.sequence
    const payload = { id, method, params }
    if (sessionId) payload.sessionId = sessionId
    return new Promise((resolveMessage, rejectMessage) => {
      this.pending.set(id, { resolve: resolveMessage, reject: rejectMessage, method })
      this.socket.send(JSON.stringify(payload))
    })
  }

  on(method, handler) {
    const handlers = this.handlers.get(method) || []
    handlers.push(handler)
    this.handlers.set(method, handlers)
    return () => {
      const current = this.handlers.get(method) || []
      this.handlers.set(method, current.filter((entry) => entry !== handler))
    }
  }

  waitFor(method, timeoutMs = 15000, sessionId) {
    return new Promise((resolveWait, rejectWait) => {
      const waiter = {
        method,
        sessionId,
        resolve: (params) => {
          clearTimeout(timer)
          resolveWait(params)
        },
      }
      const timer = setTimeout(() => {
        this.waiters = this.waiters.filter((entry) => entry !== waiter)
        rejectWait(new Error(`Timeout waiting for ${method}`))
      }, timeoutMs)
      this.waiters.push(waiter)
    })
  }

  close() {
    this.socket?.close()
  }
}

function sleep(ms) {
  return new Promise((resolveSleep) => setTimeout(resolveSleep, ms))
}

async function findFreePort() {
  return new Promise((resolvePort, rejectPort) => {
    const server = createServer()
    server.once('error', rejectPort)
    server.listen(0, '127.0.0.1', () => {
      const address = server.address()
      const port = typeof address === 'object' && address ? address.port : 0
      server.close(() => resolvePort(port))
    })
  })
}

async function waitForChrome(port) {
  const deadline = Date.now() + 20000
  while (Date.now() < deadline) {
    try {
      const response = await fetch(`http://127.0.0.1:${port}/json/version`)
      if (response.ok) return response.json()
    } catch {
      await sleep(100)
    }
  }
  throw new Error('Chrome DevTools endpoint did not become ready')
}

function buildHarness() {
  return `(() => {
    if (globalThis.__PERF_HARNESS__) return;
    const nativeRequestAnimationFrame = globalThis.requestAnimationFrame.bind(globalThis);
    const nativeCancelAnimationFrame = globalThis.cancelAnimationFrame.bind(globalThis);
    const nativeSetTimeout = globalThis.setTimeout.bind(globalThis);
    const nativeClearTimeout = globalThis.clearTimeout.bind(globalThis);
    const nativeSetInterval = globalThis.setInterval.bind(globalThis);
    const nativeClearInterval = globalThis.clearInterval.bind(globalThis);
    const state = {
      running: false,
      startPerformanceMs: 0,
      endPerformanceMs: 0,
      startWallMs: 0,
      endWallMs: 0,
      lastFrame: 0,
      intervals: [],
      longTasks: [],
      loaf: [],
      shifts: [],
      visibilityChanges: 0,
      hiddenAnimationSnapshots: [],
      rafId: 0,
      runtime: {
        rafCallbackCount: 0,
        rafCallbackTotalMs: 0,
        rafWhileHiddenCount: 0,
        timerCallbackCount: 0,
        timerCallbackTotalMs: 0,
        timerWhileHiddenCount: 0,
        intervalCallbackCount: 0,
        intervalWhileHiddenCount: 0,
        timeoutCallbackCount: 0,
        timeoutWhileHiddenCount: 0,
        callbacks: new Map(),
      },
      schedules: new Map(),
    };
    const clearObservations = () => {
      state.intervals = [];
      state.longTasks = [];
      state.loaf = [];
      state.shifts = [];
      state.visibilityChanges = 0;
      state.hiddenAnimationSnapshots = [];
      state.runtime.rafCallbackCount = 0;
      state.runtime.rafCallbackTotalMs = 0;
      state.runtime.rafWhileHiddenCount = 0;
      state.runtime.timerCallbackCount = 0;
      state.runtime.timerCallbackTotalMs = 0;
      state.runtime.timerWhileHiddenCount = 0;
      state.runtime.intervalCallbackCount = 0;
      state.runtime.intervalWhileHiddenCount = 0;
      state.runtime.timeoutCallbackCount = 0;
      state.runtime.timeoutWhileHiddenCount = 0;
      state.runtime.callbacks.clear();
    };
    const callbackName = (callback) => {
      try {
        return callback?.name || '(anonymous)';
      } catch {
        return '(anonymous)';
      }
    };
    const recordCallback = (kind, callback, elapsedMs, hidden) => {
      if (!state.running) return;
      const runtime = state.runtime;
      runtime.timerCallbackCount += kind === 'timeout' || kind === 'interval' ? 1 : 0;
      runtime.timerCallbackTotalMs += kind === 'timeout' || kind === 'interval' ? elapsedMs : 0;
      runtime.timerWhileHiddenCount += (kind === 'timeout' || kind === 'interval') && hidden ? 1 : 0;
      runtime.intervalCallbackCount += kind === 'interval' ? 1 : 0;
      runtime.intervalWhileHiddenCount += kind === 'interval' && hidden ? 1 : 0;
      runtime.timeoutCallbackCount += kind === 'timeout' ? 1 : 0;
      runtime.timeoutWhileHiddenCount += kind === 'timeout' && hidden ? 1 : 0;
      runtime.rafCallbackCount += kind === 'raf' ? 1 : 0;
      runtime.rafCallbackTotalMs += kind === 'raf' ? elapsedMs : 0;
      runtime.rafWhileHiddenCount += kind === 'raf' && hidden ? 1 : 0;
      const name = callbackName(callback);
      const key = kind + ':' + name;
      let current = runtime.callbacks.get(key);
      if (!current) {
        const stack = (new Error().stack || '').split('\\n').slice(2, 7).map((line) => line.trim()).join(' | ');
        let source = '';
        try {
          source = Function.prototype.toString.call(callback).replace(/\\s+/g, ' ').slice(0, 240);
        } catch {}
        current = { count: 0, totalMs: 0, maxMs: 0, sampleStack: stack, sampleSource: source };
        runtime.callbacks.set(key, current);
      }
      current.count += 1;
      current.totalMs += elapsedMs;
      current.maxMs = Math.max(current.maxMs, elapsedMs);
    };
    const callbackRows = (limit = 12) => [...state.runtime.callbacks.entries()]
      .map(([name, value]) => ({
        name,
        count: value.count,
        totalMs: Number(value.totalMs.toFixed(3)),
        maxMs: Number(value.maxMs.toFixed(3)),
        sampleStack: value.sampleStack,
        sampleSource: value.sampleSource,
      }))
      .sort((left, right) => right.totalMs - left.totalMs)
      .slice(0, limit);
    globalThis.requestAnimationFrame = (callback) => {
      if (typeof callback !== 'function') return nativeRequestAnimationFrame(callback);
      const wrapped = (timestamp) => {
        const startedAt = performance.now();
        const hidden = document.visibilityState === 'hidden';
        try {
          return callback(timestamp);
        } finally {
          recordCallback('raf', callback, performance.now() - startedAt, hidden);
        }
      };
      return nativeRequestAnimationFrame(wrapped);
    };
    globalThis.setTimeout = (callback, delay, ...callbackArgs) => {
      if (typeof callback !== 'function') return nativeSetTimeout(callback, delay, ...callbackArgs);
      const scheduleId = nativeSetTimeout(() => {
        state.schedules.delete(timerId);
        const startedAt = performance.now();
        const hidden = document.visibilityState === 'hidden';
        try {
          return callback(...callbackArgs);
        } finally {
          recordCallback('timeout', callback, performance.now() - startedAt, hidden);
        }
      }, delay);
      const timerId = Number(scheduleId);
      state.schedules.set(timerId, { kind: 'timeout', delay: Number(delay) || 0, callback: callbackName(callback) });
      return scheduleId;
    };
    globalThis.clearTimeout = (timerId) => {
      state.schedules.delete(Number(timerId));
      return nativeClearTimeout(timerId);
    };
    globalThis.setInterval = (callback, delay, ...callbackArgs) => {
      if (typeof callback !== 'function') return nativeSetInterval(callback, delay, ...callbackArgs);
      const wrapped = () => {
        const startedAt = performance.now();
        const hidden = document.visibilityState === 'hidden';
        try {
          return callback(...callbackArgs);
        } finally {
          recordCallback('interval', callback, performance.now() - startedAt, hidden);
        }
      };
      const intervalId = nativeSetInterval(wrapped, delay);
      state.schedules.set(Number(intervalId), { kind: 'interval', delay: Number(delay) || 0, callback: callbackName(callback) });
      return intervalId;
    };
    globalThis.clearInterval = (intervalId) => {
      state.schedules.delete(Number(intervalId));
      return nativeClearInterval(intervalId);
    };
    const percentages = (values) => {
      if (!values.length) return { p50: 0, p95: 0, p99: 0, max: 0 };
      const sorted = [...values].sort((a, b) => a - b);
      const at = (ratio) => sorted[Math.min(sorted.length - 1, Math.max(0, Math.ceil(sorted.length * ratio) - 1))];
      return { p50: at(0.5), p95: at(0.95), p99: at(0.99), max: sorted[sorted.length - 1] };
    };
    const snapshot = () => {
      const intervals = state.intervals;
      const sum = intervals.reduce((total, value) => total + value, 0);
      const mean = intervals.length ? sum / intervals.length : 0;
      const frameTimes = percentages(intervals);
      const windowMs = state.endPerformanceMs > state.startPerformanceMs ? state.endPerformanceMs - state.startPerformanceMs : 0;
      const observedMs = intervals.length > 1 ? intervals.reduce((total, value) => total + value, 0) : 0;
      const runningAnimations = typeof document.getAnimations === 'function'
        ? document.getAnimations().filter((animation) => animation.playState === 'running')
        : [];
      const activeIntervals = [...state.schedules.values()].filter((entry) => entry.kind === 'interval');
      const activeTimeouts = [...state.schedules.values()].filter((entry) => entry.kind === 'timeout');
      return {
        running: state.running,
        durationMs: Number(windowMs.toFixed(3)),
        observedIntervalMs: Number(observedMs.toFixed(3)),
        frameCount: intervals.length + (state.lastFrame ? 1 : 0),
        intervalCount: intervals.length,
        averageFrameMs: Number(mean.toFixed(3)),
        averageFps: mean > 0 ? Number((1000 / mean).toFixed(2)) : 0,
        windowFps: windowMs > 0 ? Number(((state.frameCount / windowMs) * 1000).toFixed(2)) : 0,
        p50FrameMs: Number(frameTimes.p50.toFixed(3)),
        p95FrameMs: Number(frameTimes.p95.toFixed(3)),
        p99FrameMs: Number(frameTimes.p99.toFixed(3)),
        maxFrameMs: Number(frameTimes.max.toFixed(3)),
        framesOver33ms: intervals.filter((value) => value > 33.335).length,
        framesOver50ms: intervals.filter((value) => value > 50).length,
        framesOver100ms: intervals.filter((value) => value > 100).length,
        longTaskCount: state.longTasks.length,
        longTaskMaxMs: state.longTasks.length ? Number(Math.max(...state.longTasks.map((entry) => entry.duration)).toFixed(3)) : 0,
        longTaskTotalMs: Number(state.longTasks.reduce((total, entry) => total + entry.duration, 0).toFixed(3)),
        longAnimationFrameCount: state.loaf.length,
        longAnimationFrameMaxMs: state.loaf.length ? Number(Math.max(...state.loaf.map((entry) => entry.duration)).toFixed(3)) : 0,
        longAnimationFrameBlockingMaxMs: state.loaf.length ? Number(Math.max(...state.loaf.map((entry) => entry.blockingDuration || 0)).toFixed(3)) : 0,
        cls: Number(state.shifts.reduce((total, entry) => total + (entry.hadRecentInput ? 0 : entry.value), 0).toFixed(6)),
        visibilityChanges: state.visibilityChanges,
        hiddenAnimationSnapshots: state.hiddenAnimationSnapshots,
        runtime: {
          rafCallbackCount: state.runtime.rafCallbackCount,
          rafCallbackTotalMs: Number(state.runtime.rafCallbackTotalMs.toFixed(3)),
          rafWhileHiddenCount: state.runtime.rafWhileHiddenCount,
          timerCallbackCount: state.runtime.timerCallbackCount,
          timerCallbackTotalMs: Number(state.runtime.timerCallbackTotalMs.toFixed(3)),
          timerWhileHiddenCount: state.runtime.timerWhileHiddenCount,
          intervalCallbackCount: state.runtime.intervalCallbackCount,
          intervalWhileHiddenCount: state.runtime.intervalWhileHiddenCount,
          timeoutCallbackCount: state.runtime.timeoutCallbackCount,
          timeoutWhileHiddenCount: state.runtime.timeoutWhileHiddenCount,
          activeIntervalCount: activeIntervals.length,
          activeTimeoutCount: activeTimeouts.length,
          activeIntervals: activeIntervals.slice(0, 12),
          runningAnimationCount: runningAnimations.length,
          runningAnimations: runningAnimations.slice(0, 12).map((animation) => ({
            name: animation.animationName || animation.transitionProperty || animation.constructor?.name || 'animation',
            currentTime: Number(animation.currentTime || 0),
          })),
          overlays: {
            driver: Boolean(document.querySelector('.driver-overlay, .driver-popover')),
            announcement: Boolean(document.querySelector('[data-testid="announcement-popup-dismiss"]')),
            dialog: document.querySelectorAll('[role="dialog"]').length,
          },
          callbacks: callbackRows(),
        },
      };
    };
    try {
      const longTaskObserver = new PerformanceObserver((list) => {
        if (!state.running) return;
        for (const entry of list.getEntries()) {
          state.longTasks.push({ startTime: entry.startTime, duration: entry.duration, name: entry.name });
        }
      });
      longTaskObserver.observe({ type: 'longtask', buffered: false });
      if (PerformanceObserver.supportedEntryTypes.includes('long-animation-frame')) {
        const loafObserver = new PerformanceObserver((list) => {
          if (!state.running) return;
          for (const entry of list.getEntries()) {
            state.loaf.push({ startTime: entry.startTime, duration: entry.duration, blockingDuration: entry.blockingDuration || 0 });
          }
        });
        loafObserver.observe({ type: 'long-animation-frame', buffered: false });
      }
      const shiftObserver = new PerformanceObserver((list) => {
        if (!state.running) return;
        for (const entry of list.getEntries()) {
          state.shifts.push({ startTime: entry.startTime, value: entry.value, hadRecentInput: entry.hadRecentInput });
        }
      });
      shiftObserver.observe({ type: 'layout-shift', buffered: false });
    } catch {}

    document.addEventListener('visibilitychange', () => {
      if (state.running) {
        state.visibilityChanges += 1;
        state.lastFrame = 0;
        if (document.visibilityState === 'hidden') {
          const captureAnimations = (label) => {
            if (document.visibilityState !== 'hidden' || typeof document.getAnimations !== 'function') return;
            const animations = document.getAnimations();
            state.hiddenAnimationSnapshots.push({
              label,
              atMs: Number((performance.now() - state.startPerformanceMs).toFixed(1)),
              runningCount: animations.filter((animation) => animation.playState === 'running').length,
              animations: animations.slice(0, 12).map((animation) => ({
                name: animation.animationName || animation.transitionProperty || animation.constructor?.name || 'animation',
                playState: animation.playState,
                currentTime: Number(animation.currentTime || 0),
              })),
            });
          };
          captureAnimations('hidden');
          nativeSetTimeout(() => captureAnimations('hidden+5s'), 5000);
          nativeSetTimeout(() => captureAnimations('hidden+30s'), 30000);
        }
      }
    });

    const frame = (timestamp) => {
      if (!state.running) return;
      if (state.lastFrame > 0) state.intervals.push(timestamp - state.lastFrame);
      state.lastFrame = timestamp;
      state.rafId = nativeRequestAnimationFrame(frame);
    };

    globalThis.__PERF_HARNESS__ = {
      start() {
        clearObservations();
        state.running = true;
        state.lastFrame = 0;
        state.startPerformanceMs = performance.now();
        state.endPerformanceMs = state.startPerformanceMs;
        state.startWallMs = Date.now();
        state.endWallMs = state.startWallMs;
        nativeCancelAnimationFrame(state.rafId);
        state.rafId = nativeRequestAnimationFrame(frame);
        return performance.now();
      },
      stop() {
        if (state.running) {
          state.endPerformanceMs = performance.now();
          state.endWallMs = Date.now();
        }
        state.running = false;
        nativeCancelAnimationFrame(state.rafId);
        return snapshot();
      },
      snapshot,
      wait(ms) {
        return new Promise((resolveWait) => nativeSetTimeout(resolveWait, ms));
      },
      nextFrame(callback) {
        return nativeRequestAnimationFrame(callback);
      },
    };

    if (globalThis.__PERF_AUTO_START__ || sessionStorage.getItem('__perf_auto_start__') === '1') {
      globalThis.__PERF_HARNESS__.start();
    }
  })()`
}

function buildStorageScript(route, authSession) {
  const entries = []
  if (route.auth && authSession) {
    entries.push(['auth_token', authSession.accessToken])
    entries.push(['refresh_token', authSession.refreshToken])
    entries.push(['auth_user', JSON.stringify(authSession.user)])
    entries.push(['token_expires_at', String(Date.now() + Number(authSession.expiresIn || 3600) * 1000)])
    const userId = authSession.user?.id ?? 'guest'
    const role = authSession.user?.role ?? 'user'
    entries.push([`admin_guide_${userId}_${role}_v4_interactive`, 'true'])
    entries.push([`user_guide_${userId}_${role}_v4_interactive`, 'true'])
  }
  if (route.autoRefreshStorageKey && ['auto-refresh', 'background'].some((item) => scenarios.includes(item))) {
    entries.push([route.autoRefreshStorageKey, JSON.stringify({ enabled: true, interval_seconds: 30 })])
  }
  return `(() => {
    try {
      ${entries.map(([key, value]) => `localStorage.setItem(${JSON.stringify(key)}, ${JSON.stringify(value)});`).join('\n      ')}
    } catch {}
  })()`
}

async function login(emailAddress, secret) {
  const response = await fetch(`${backendUrl}/api/v1/auth/login`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ email: emailAddress, password: secret }),
  })
  const payload = await response.json()
  if (!response.ok || payload.code !== 0 || !payload.data?.access_token) {
    throw new Error(`Login failed: HTTP ${response.status} ${payload.code || ''}`)
  }
  const accessToken = payload.data.access_token
  const meResponse = await fetch(`${backendUrl}/api/v1/auth/me`, {
    headers: { authorization: `Bearer ${accessToken}` },
  })
  const mePayload = await meResponse.json()
  if (!meResponse.ok || mePayload.code !== 0) throw new Error(`Auth profile failed: HTTP ${meResponse.status}`)
  return {
    accessToken,
    refreshToken: payload.data.refresh_token || '',
    expiresIn: payload.data.expires_in,
    user: mePayload.data,
  }
}

async function getPerformanceMetrics(cdp, sessionId) {
  const { metrics } = await cdp.send('Performance.getMetrics', {}, sessionId)
  return Object.fromEntries(metrics.map((metric) => [metric.name, metric.value]))
}

function diffMetrics(start, end) {
  const delta = (name) => {
    const startValue = start[name] || 0
    const endValue = end[name] || 0
    return Number((endValue >= startValue ? endValue - startValue : endValue).toFixed(4))
  }
  return {
    layoutCount: delta('LayoutCount'),
    recalcStyleCount: delta('RecalcStyleCount'),
    layoutDurationMs: Number((delta('LayoutDuration') * 1000).toFixed(3)),
    recalcStyleDurationMs: Number((delta('RecalcStyleDuration') * 1000).toFixed(3)),
    scriptDurationMs: Number((delta('ScriptDuration') * 1000).toFixed(3)),
    taskDurationMs: Number((delta('TaskDuration') * 1000).toFixed(3)),
    jsHeapUsedSize: end.JSHeapUsedSize || 0,
    jsHeapTotalSize: end.JSHeapTotalSize || 0,
    nodes: end.Nodes || 0,
    jsEventListeners: end.JSEventListeners || 0,
    documents: end.Documents || 0,
    frames: end.Frames || 0,
  }
}

function summarizeTrace(tracePayload) {
  const events = Array.isArray(tracePayload) ? tracePayload : (tracePayload.traceEvents || [])
  const mainThreads = new Set()
  for (const event of events) {
    if (event.name === 'thread_name' && event.args?.name === 'CrRendererMain') {
      mainThreads.add(`${event.pid}:${event.tid}`)
    }
  }
  const timeline = events.filter((event) => event.ph === 'X' && event.dur > 0 && mainThreads.has(`${event.pid}:${event.tid}`))
  const durationByEvent = new Map()
  const scripts = new Map()
  for (const event of timeline) {
    const current = durationByEvent.get(event.name) || { count: 0, totalUs: 0, maxUs: 0 }
    current.count += 1
    current.totalUs += event.dur
    current.maxUs = Math.max(current.maxUs, event.dur)
    durationByEvent.set(event.name, current)
    if (event.name === 'FunctionCall' && event.args?.data) {
      const data = event.args.data
      const source = data.url || data.scriptName || '(anonymous)'
      const key = `${data.functionName || '(anonymous)'} @ ${source}`
      const scriptCurrent = scripts.get(key) || { count: 0, totalUs: 0, maxUs: 0 }
      scriptCurrent.count += 1
      scriptCurrent.totalUs += event.dur
      scriptCurrent.maxUs = Math.max(scriptCurrent.maxUs, event.dur)
      scripts.set(key, scriptCurrent)
    }
  }
  const mapToRows = (map, limit) => [...map.entries()]
    .map(([name, value]) => ({
      name,
      count: value.count,
      totalMs: Number((value.totalUs / 1000).toFixed(3)),
      maxMs: Number((value.maxUs / 1000).toFixed(3)),
    }))
    .sort((left, right) => right.totalMs - left.totalMs)
    .slice(0, limit)
  const longTasks = timeline
    .filter((event) => event.name === 'RunTask' && event.dur > 50000)
    .sort((left, right) => right.dur - left.dur)
    .slice(0, 8)
    .map((task) => {
      const taskStart = task.ts
      const taskEnd = task.ts + task.dur
      const childEvents = timeline.filter((event) => (
        event !== task
        && event.ts >= taskStart
        && event.ts + event.dur <= taskEnd
        && [
          'EventDispatch',
          'TimerFire',
          'FireAnimationFrame',
          'EvaluateScript',
          'v8.compile',
          'v8.compileModule',
          'RunMicrotasks',
          'XHRLoad',
          'FunctionCall',
          'Layout',
          'UpdateLayoutTree',
          'PrePaint',
          'Paint',
          'Layerize',
          'Commit',
          'v8.evaluateModule',
          'MajorGC',
          'MinorGC',
          'GCScavenger',
        ].includes(event.name)
      ))
      const childMap = new Map()
      const scriptMap = new Map()
      for (const event of childEvents) {
        const current = childMap.get(event.name) || { count: 0, totalUs: 0, maxUs: 0 }
        current.count += 1
        current.totalUs += event.dur
        current.maxUs = Math.max(current.maxUs, event.dur)
        childMap.set(event.name, current)
        if (event.name === 'FunctionCall' && event.args?.data) {
          const data = event.args.data
          const source = data.url || data.scriptName || '(anonymous)'
          const key = `${data.functionName || '(anonymous)'} @ ${source}`
          const scriptCurrent = scriptMap.get(key) || { count: 0, totalUs: 0, maxUs: 0 }
          scriptCurrent.count += 1
          scriptCurrent.totalUs += event.dur
          scriptCurrent.maxUs = Math.max(scriptCurrent.maxUs, event.dur)
          scriptMap.set(key, scriptCurrent)
        }
      }
      return {
        startMs: Number(((task.ts - (timeline[0]?.ts || 0)) / 1000).toFixed(3)),
        durationMs: Number((task.dur / 1000).toFixed(3)),
        events: mapToRows(childMap, 8),
        scripts: mapToRows(scriptMap, 8),
      }
    })
  return {
    mainThreadEventCount: timeline.length,
    topMainThreadEvents: mapToRows(durationByEvent, 25),
    topScripts: mapToRows(scripts, 20),
    longTasks,
  }
}

async function readTraceStream(cdp, streamHandle, sessionId, compression) {
  const chunks = []
  let encoding = null
  for (;;) {
    const response = await cdp.send('IO.read', { handle: streamHandle, size: 2 * 1024 * 1024 }, sessionId)
    const data = String(response.data || '')
    if (encoding === null) {
      encoding = data.trimStart().startsWith('{') || data.trimStart().startsWith('[') ? 'utf8' : 'base64'
    }
    chunks.push(Buffer.from(data, encoding))
    if (response.eof) break
  }
  await cdp.send('IO.close', { handle: streamHandle }, sessionId)
  const raw = Buffer.concat(chunks)
  const decoded = compression === 'gzip' || (raw[0] === 0x1f && raw[1] === 0x8b) ? gunzipSync(raw) : raw
  return JSON.parse(decoded.toString('utf8'))
}

async function startTrace(cdp, sessionId) {
  await cdp.send('Tracing.start', {
    categories: 'devtools.timeline,blink.user_timing,v8.execute,loading,latencyInfo,disabled-by-default-devtools.timeline,disabled-by-default-devtools.timeline.frame',
    options: 'sampling-frequency=10000',
    transferMode: 'ReturnAsStream',
  })
}

async function stopTrace(cdp, sessionId) {
  const completePromise = cdp.waitFor('Tracing.tracingComplete', 20000)
  await cdp.send('Tracing.end', {})
  const complete = await completePromise
  if (!complete.stream) return null
  return summarizeTrace(await readTraceStream(cdp, complete.stream, undefined, complete.streamCompression))
}

async function evaluate(cdp, sessionId, expression, awaitPromise = false) {
  const response = await cdp.send('Runtime.evaluate', {
    expression,
    awaitPromise,
    returnByValue: true,
    userGesture: true,
  }, sessionId)
  if (response.exceptionDetails) {
    throw new Error(`Runtime evaluation failed: ${response.exceptionDetails.text}`)
  }
  return response.result?.value
}

async function waitForDocumentReady(cdp, sessionId) {
  const deadline = Date.now() + 15000
  while (Date.now() < deadline) {
    try {
      const ready = await evaluate(cdp, sessionId, 'document.readyState')
      if (ready === 'complete') return
    } catch {}
    await sleep(100)
  }
  throw new Error('Document did not reach readyState=complete')
}

async function waitForNetworkSettle(cdp, sessionId, quietMs = 650, maxMs = 10000) {
  const tracker = { active: 0, lastActivity: Date.now() }
  const offRequest = cdp.on('Network.requestWillBeSent', (_params, eventSession) => {
    if (eventSession !== sessionId) return
    tracker.active += 1
    tracker.lastActivity = Date.now()
  })
  const offFinished = cdp.on('Network.loadingFinished', (_params, eventSession) => {
    if (eventSession !== sessionId) return
    tracker.active = Math.max(0, tracker.active - 1)
    tracker.lastActivity = Date.now()
  })
  const offFailed = cdp.on('Network.loadingFailed', (_params, eventSession) => {
    if (eventSession !== sessionId) return
    tracker.active = Math.max(0, tracker.active - 1)
    tracker.lastActivity = Date.now()
  })
  const deadline = Date.now() + maxMs
  while (Date.now() < deadline) {
    if (tracker.active === 0 && Date.now() - tracker.lastActivity >= quietMs) break
    await sleep(100)
  }
  offRequest()
  offFinished()
  offFailed()
}

function scenarioActionExpression(scenario, route, scenarioDurationMs) {
  if (scenario === 'scroll') {
    return `new Promise((resolveAction) => {
      const started = performance.now();
      const maxScroll = Math.max(0, document.documentElement.scrollHeight - window.innerHeight);
      let direction = 1;
      let position = 0;
      const step = (now) => {
        const progress = (now - started) / ${Math.max(500, scenarioDurationMs - 250)};
        if (progress >= 1 || maxScroll === 0) {
          window.scrollTo(0, 0);
          resolveAction({ maxScroll, progress });
          return;
        }
        const speed = maxScroll > window.innerHeight ? 24 : 12;
        position += speed * direction;
        if (position >= maxScroll) { position = maxScroll; direction = -1; }
        if (position <= 0) { position = 0; direction = 1; }
        window.scrollTo(0, position);
        globalThis.__PERF_HARNESS__.nextFrame(step);
      };
      globalThis.__PERF_HARNESS__.nextFrame(step);
    })`
  }
  if (scenario === 'sidebar') {
    return `(async () => {
      const buttons = [...document.querySelectorAll('aside button')];
      const collapseButton = buttons[buttons.length - 1];
      if (!collapseButton) return { clicked: false };
      collapseButton.click();
      await globalThis.__PERF_HARNESS__.wait(480);
      collapseButton.click();
      await globalThis.__PERF_HARNESS__.wait(480);
      return { clicked: true };
    })()`
  }
  if (scenario === 'dropdown') {
    return `(async () => {
      const buttons = [...document.querySelectorAll('header button')];
      const menuButton = buttons.find((button) => button.getAttribute('aria-label')?.match(/user menu|用户菜单/i) || button.querySelector('img') || button.querySelector('div[class*="rounded-xl"]'));
      if (!menuButton) return { clicked: false };
      menuButton.click();
      await globalThis.__PERF_HARNESS__.wait(350);
      document.body.click();
      await globalThis.__PERF_HARNESS__.wait(250);
      return { clicked: true };
    })()`
  }
  if (scenario === 'modal') {
    const selector = route.modalSelector ? JSON.stringify(route.modalSelector) : 'null'
    const textList = route.modalSelectorText ? JSON.stringify(route.modalSelectorText) : 'null'
    return `(async () => {
      let trigger = ${selector} ? document.querySelector(${selector}) : null;
      if (!trigger) {
        const labels = ${textList} || ['创建', '新建', '详情', 'Create', 'Detail'];
        const buttons = [...document.querySelectorAll('main button, [role="dialog"] button')];
        trigger = buttons.find((button) => {
          if (button.disabled) return false;
          const text = (button.textContent || button.getAttribute('aria-label') || '').trim();
          return labels.some((label) => text.includes(label));
        });
      }
      if (!trigger) return { clicked: false };
      trigger.click();
      await globalThis.__PERF_HARNESS__.wait(500);
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }));
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }));
      await globalThis.__PERF_HARNESS__.wait(300);
      return { clicked: true, text: (trigger.textContent || '').trim().slice(0, 80) };
    })()`
  }
  if (scenario === 'route-switch') {
    const targetPaths = route.switchPaths || []
    return `(async () => {
      const targets = ${JSON.stringify(targetPaths)};
      const visited = [];
      for (const path of targets) {
        const link = [...document.querySelectorAll('a[href]')].find((anchor) => anchor.getAttribute('href') === path);
        if (!link) continue;
        link.click();
        visited.push(path);
        await globalThis.__PERF_HARNESS__.wait(650);
      }
      return { visited };
    })()`
  }
  if (scenario === 'chart-update') {
    return `(async () => {
      const findTrigger = () => {
        const label = [...document.querySelectorAll('main span')].find((element) => /粒度|granularity/i.test(element.textContent || ''));
        return label?.parentElement?.querySelector('button[aria-haspopup="true"]') || null;
      };
      if (!findTrigger()) return { updated: [], clicked: false };
      const updated = [];
      for (let index = 0; index < 2; index += 1) {
        const trigger = findTrigger();
        if (!trigger) break;
        trigger.click();
        await globalThis.__PERF_HARNESS__.wait(180);
        const options = [...document.querySelectorAll('[role="option"]')]
          .filter((option) => !option.classList.contains('select-option-disabled'));
        const nextOption = options.find((option) => option.getAttribute('aria-selected') !== 'true');
        if (!nextOption) {
          document.body.click();
          break;
        }
        updated.push((nextOption.textContent || '').trim().slice(0, 40));
        nextOption.click();
        await globalThis.__PERF_HARNESS__.wait(900);
      }
      return { updated, clicked: updated.length > 0 };
    })()`
  }
  if (scenario === 'theme-toggle') {
    return `(async () => {
      const themeButton = [...document.querySelectorAll('aside button, header button, main button')].find((button) => /切换到浅色模式|切换到深色模式|浅色模式|深色模式|Switch to Light Mode|Switch to Dark Mode/i.test((button.getAttribute('title') || '') + (button.textContent || '')));
      if (!themeButton) return { clicked: false };
      themeButton.click();
      await globalThis.__PERF_HARNESS__.wait(400);
      themeButton.click();
      await globalThis.__PERF_HARNESS__.wait(400);
      return { clicked: true, theme: document.documentElement.classList.contains('dark') ? 'dark' : 'light' };
    })()`
  }
  return null
}

async function createPage(cdp, route, authSession, options = {}) {
  const { autoStart = false, cacheDisabled = false, clearCache = false } = options
  const { targetId } = await cdp.send('Target.createTarget', { url: 'about:blank' })
  const { sessionId } = await cdp.send('Target.attachToTarget', { targetId, flatten: true })
  await Promise.all([
    cdp.send('Page.enable', {}, sessionId),
    cdp.send('Runtime.enable', {}, sessionId),
    cdp.send('Network.enable', {}, sessionId),
    cdp.send('Performance.enable', {}, sessionId),
  ])
  if (clearCache) await cdp.send('Network.clearBrowserCache', {}, sessionId)
  await cdp.send('Network.setCacheDisabled', { cacheDisabled }, sessionId)
  await cdp.send('Emulation.setCPUThrottlingRate', { rate: cpuSlowdown }, sessionId)
  await cdp.send('Emulation.setDeviceMetricsOverride', {
    width: viewport.width,
    height: viewport.height,
    deviceScaleFactor: 1,
    mobile: viewport.width <= 500,
    screenWidth: viewport.width,
    screenHeight: viewport.height,
  }, sessionId)
  await cdp.send('Page.addScriptToEvaluateOnNewDocument', {
    source: `${autoStart ? 'globalThis.__PERF_AUTO_START__ = true;' : ''}\n${buildStorageScript(route, authSession)}`,
  }, sessionId)
  await cdp.send('Page.addScriptToEvaluateOnNewDocument', { source: buildHarness() }, sessionId)
  return { targetId, sessionId }
}

async function navigate(cdp, sessionId, routePath) {
  const loadPromise = cdp.waitFor('Page.loadEventFired', 15000, sessionId)
  await cdp.send('Page.navigate', { url: `${baseUrl}${routePath}` }, sessionId)
  await Promise.race([loadPromise.catch(() => null), sleep(15000)])
  await waitForDocumentReady(cdp, sessionId)
  await waitForNetworkSettle(cdp, sessionId)
}

async function applyProbeOverrides(cdp, sessionId) {
  if (injectCss) {
    await evaluate(cdp, sessionId, `(() => {
      const style = document.createElement('style');
      style.dataset.perfProbe = 'css';
      style.textContent = ${JSON.stringify(injectCss)};
      document.head.appendChild(style);
    })()`)
  }
  if (injectJs) {
    await evaluate(cdp, sessionId, injectJs)
  }
}

async function tryVisibility(cdp, targetId) {
  const bg = await cdp.send('Target.createTarget', { url: 'about:blank' })
  await cdp.send('Target.activateTarget', { targetId: bg.targetId })
  await sleep(250)
  return bg.targetId
}

async function waitUntilHidden(cdp, sessionId, deadlineMs = 2500) {
  const deadline = Date.now() + deadlineMs
  while (Date.now() < deadline) {
    if (await evaluate(cdp, sessionId, 'document.visibilityState') === 'hidden') return true
    await sleep(100)
  }
  return false
}

async function triggerSettingSseBurst(authSession, updateCount = 6) {
  const headers = {
    authorization: `Bearer ${authSession.accessToken}`,
    'content-type': 'application/json',
  }
  const settingsResponse = await fetch(`${backendUrl}/api/v1/admin/settings`, { headers })
  const settingsPayload = await settingsResponse.json()
  const original = settingsPayload.data?.table_default_page_size ?? 20
  const alternate = original === 20 ? 21 : 20
  let applied = 0
  try {
    for (let index = 0; index < updateCount; index += 1) {
      const response = await fetch(`${backendUrl}/api/v1/admin/settings`, {
        method: 'PUT',
        headers,
        body: JSON.stringify({ table_default_page_size: index % 2 === 0 ? alternate : original }),
      })
      if (response.ok) applied += 1
      await sleep(350)
    }
  } finally {
    await fetch(`${backendUrl}/api/v1/admin/settings`, {
      method: 'PUT',
      headers,
      body: JSON.stringify({ table_default_page_size: original }),
    })
  }
  return { updateCount, applied, restoredKey: 'table_default_page_size' }
}

async function prepareMeasurementAccount(authSession) {
  if (!authSession) return { popupAnnouncementIdsMarkedRead: [] }
  const headers = { authorization: `Bearer ${authSession.accessToken}` }
  const response = await fetch(`${backendUrl}/api/v1/announcements`, { headers })
  if (!response.ok) return { popupAnnouncementIdsMarkedRead: [] }
  const payload = await response.json()
  const unreadPopups = (payload.data || []).filter((item) => item.notify_mode === 'popup' && !item.read_at)
  for (const item of unreadPopups) {
    await fetch(`${backendUrl}/api/v1/announcements/${item.id}/read`, {
      method: 'POST',
      headers,
    })
  }
  return { popupAnnouncementIdsMarkedRead: unreadPopups.map((item) => item.id) }
}

async function measureInteractionBatch(cdp, route, batchScenarios, authSession) {
  const { targetId, sessionId } = await createPage(cdp, route, authSession)
  const pageErrors = []
  const networkRequests = []
  const offException = cdp.on('Runtime.exceptionThrown', (params, eventSession) => {
    if (eventSession === sessionId) pageErrors.push(params.exceptionDetails?.text || 'Runtime exception')
  })
  const offNetwork = cdp.on('Network.requestWillBeSent', (params, eventSession) => {
    if (eventSession !== sessionId) return
    networkRequests.push({
      url: params.request?.url || '',
      method: params.request?.method || '',
      type: params.type || '',
      wallMs: Date.now(),
      timestampMs: params.timestamp ? params.timestamp * 1000 : Date.now(),
    })
  })
  const orderedScenarios = [...batchScenarios].sort((left, right) => {
    if (left === 'route-switch') return 1
    if (right === 'route-switch') return -1
    return 0
  })

  try {
    await navigate(cdp, sessionId, route.path)
    await sleep(settleMs)
    await applyProbeOverrides(cdp, sessionId)
    const results = []
    for (const scenario of orderedScenarios) {
      await evaluate(cdp, sessionId, `(() => {
        document.documentElement.style.scrollBehavior = 'auto';
        window.scrollTo(0, 0);
        document.documentElement.style.scrollBehavior = '';
        document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }));
        window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true }));
      })()`)
      await sleep(100)
      const errorStart = pageErrors.length
      const startMetrics = await getPerformanceMetrics(cdp, sessionId)
      const startWallMs = Date.now()
      let traceSummary = null
      if (traceMode) await startTrace(cdp, sessionId)
      await evaluate(cdp, sessionId, 'globalThis.__PERF_HARNESS__.start()')
      const networkStartIndex = networkRequests.length
      const extra = {}
      const expression = scenarioActionExpression(scenario, route, durationMs)
      if (expression) extra.action = await evaluate(cdp, sessionId, expression, true)
      const elapsed = Date.now() - startWallMs
      if (elapsed < durationMs) await sleep(durationMs - elapsed)
      if (traceMode) traceSummary = await stopTrace(cdp, sessionId)
      const frame = await evaluate(cdp, sessionId, 'globalThis.__PERF_HARNESS__.stop()')
      const endMetrics = await getPerformanceMetrics(cdp, sessionId)
      extra.requestCount = networkRequests.length - networkStartIndex
      extra.apiRequests = networkRequests.slice(networkStartIndex)
        .filter((request) => /\/api\/|\/v1\//.test(request.url))
        .map((request) => new URL(request.url).pathname)
      results.push({
        route: route.path,
        routeName: route.name,
        scenario,
        viewport,
        cpuSlowdown,
        cacheState: 'warm-interaction',
        frame,
        metrics: diffMetrics(startMetrics, endMetrics),
        extra,
        pageErrors: pageErrors.slice(errorStart),
        traceSummary,
      })
      process.stderr.write(` fps=${frame.averageFps} p95=${frame.p95FrameMs}ms\n`)
    }
    return results
  } finally {
    offException()
    offNetwork()
    await cdp.send('Target.closeTarget', { targetId }).catch(() => {})
  }
}

async function measureRun(cdp, route, scenario, authSession) {
  const isLoad = scenario === 'cold' || scenario === 'warm'
  const autoStart = scenario === 'cold'
  const { targetId, sessionId } = await createPage(cdp, route, authSession, {
    autoStart,
    cacheDisabled: scenario === 'cold',
    clearCache: scenario === 'cold',
  })
  const pageErrors = []
  const networkRequests = []
  const offException = cdp.on('Runtime.exceptionThrown', (params, eventSession) => {
    if (eventSession === sessionId) pageErrors.push(params.exceptionDetails?.text || 'Runtime exception')
  })
  const offNetwork = cdp.on('Network.requestWillBeSent', (params, eventSession) => {
    if (eventSession !== sessionId) return
    networkRequests.push({
      url: params.request?.url || '',
      method: params.request?.method || '',
      type: params.type || '',
      wallMs: Date.now(),
      timestampMs: params.timestamp ? params.timestamp * 1000 : Date.now(),
    })
  })
  let traceSummary = null
  let result
  let backgroundTargetId = null

  try {
    if (scenario === 'cold') {
      const startMetrics = await getPerformanceMetrics(cdp, sessionId)
      if (traceMode) await startTrace(cdp, sessionId)
      await navigate(cdp, sessionId, route.path)
      await sleep(settleMs)
      if (traceMode) traceSummary = await stopTrace(cdp, sessionId)
      const frame = await evaluate(cdp, sessionId, 'globalThis.__PERF_HARNESS__?.stop()')
      const endMetrics = await getPerformanceMetrics(cdp, sessionId)
      result = { frame, metrics: diffMetrics(startMetrics, endMetrics), extra: { cache: 'cold' } }
    } else {
      await navigate(cdp, sessionId, route.path)
      await sleep(settleMs)
      await applyProbeOverrides(cdp, sessionId)
      if (scenario === 'warm') {
        await evaluate(cdp, sessionId, `sessionStorage.setItem('__perf_auto_start__', '1')`)
        const startMetrics = await getPerformanceMetrics(cdp, sessionId)
        if (traceMode) await startTrace(cdp, sessionId)
        const reloadLoad = cdp.waitFor('Page.loadEventFired', 15000, sessionId)
        await cdp.send('Page.reload', { ignoreCache: false }, sessionId)
        await Promise.race([reloadLoad.catch(() => null), sleep(15000)])
        await waitForDocumentReady(cdp, sessionId)
        await waitForNetworkSettle(cdp, sessionId)
        await sleep(settleMs)
        if (traceMode) traceSummary = await stopTrace(cdp, sessionId)
        const frame = await evaluate(cdp, sessionId, 'globalThis.__PERF_HARNESS__?.stop()')
        const endMetrics = await getPerformanceMetrics(cdp, sessionId)
        result = { frame, metrics: diffMetrics(startMetrics, endMetrics), extra: { cache: 'warm' } }
      } else {
        const startMetrics = await getPerformanceMetrics(cdp, sessionId)
        const startWallMs = Date.now()
        if (traceMode) await startTrace(cdp, sessionId)
        await evaluate(cdp, sessionId, 'globalThis.__PERF_HARNESS__.start()')
        const networkStartIndex = networkRequests.length
        let extra = {}
        let ssePromise = null

        if (scenario === 'auto-refresh') {
          await sleep(32200)
        } else if (scenario === 'background') {
          backgroundTargetId = await tryVisibility(cdp, targetId)
          const hidden = await waitUntilHidden(cdp, sessionId)
          const hiddenStartWallMs = Date.now()
          await sleep(backgroundDurationMs)
          const visibilityAtEnd = await evaluate(cdp, sessionId, 'document.visibilityState')
          const hiddenRequests = networkRequests.filter((request) => request.wallMs >= hiddenStartWallMs && request.wallMs < hiddenStartWallMs + backgroundDurationMs)
          extra = {
            hidden,
            visibilityAtEnd,
            backgroundDurationMs,
            hiddenRequests: hiddenRequests.map((request) => request.url),
            hiddenRequestCount: hiddenRequests.length,
          }
          await cdp.send('Target.activateTarget', { targetId })
          await sleep(250)
        } else if (scenario === 'sse') {
          ssePromise = triggerSettingSseBurst(authSession, 6)
          const elapsed = Date.now() - startWallMs
          if (elapsed < durationMs) await sleep(durationMs - elapsed)
          extra.sse = await ssePromise
        } else {
          const expression = scenarioActionExpression(scenario, route, durationMs)
          if (expression) {
            extra.action = await evaluate(cdp, sessionId, expression, true)
          }
          const elapsed = Date.now() - startWallMs
          if (elapsed < durationMs) await sleep(durationMs - elapsed)
        }

        if (traceMode) traceSummary = await stopTrace(cdp, sessionId)
        const frame = await evaluate(cdp, sessionId, 'globalThis.__PERF_HARNESS__.stop()')
        const endMetrics = await getPerformanceMetrics(cdp, sessionId)
        extra.requestCount = networkRequests.length - networkStartIndex
        extra.apiRequests = networkRequests.slice(networkStartIndex).filter((request) => /\/api\/|\/v1\//.test(request.url)).map((request) => new URL(request.url).pathname)
        result = { frame, metrics: diffMetrics(startMetrics, endMetrics), extra }
      }
    }
  } finally {
    offException()
    offNetwork()
    if (backgroundTargetId) {
      await cdp.send('Target.closeTarget', { targetId: backgroundTargetId }).catch(() => {})
    }
    await cdp.send('Target.closeTarget', { targetId }).catch(() => {})
  }

  return {
    route: route.path,
    routeName: route.name,
    scenario,
    viewport,
    cpuSlowdown,
    cacheState: scenario === 'cold' ? 'cleared' : scenario === 'warm' ? 'warm' : 'warm-interaction',
    ...result,
    pageErrors,
    traceSummary,
  }
}

async function main() {
  if (selectedRoutes.some((route) => route.auth) && !password) {
    throw new Error('PERF_PASSWORD is required for authenticated routes')
  }
  const chromePath = chromeCandidates.find((candidate) => existsSync(candidate))
  if (!chromePath) throw new Error('Chrome or Edge executable not found')
  if (!Number.isFinite(viewport.width) || !Number.isFinite(viewport.height)) throw new Error('Invalid viewport')

  const authSession = password ? await login(email, password) : null
  const fixture = await prepareMeasurementAccount(authSession)
  const port = await findFreePort()
  const profileDir = await mkdtemp(`${tmpdir()}\\sub2api-perf-`)
  const chromeProcess = spawn(chromePath, [
    '--headless=new',
    `--remote-debugging-port=${port}`,
    `--user-data-dir=${profileDir}`,
    '--no-first-run',
    '--no-default-browser-check',
    '--disable-extensions',
    '--disable-background-networking',
    '--disable-features=Translate,CalculateNativeWinOcclusion',
    '--enable-precise-memory-info',
    `--window-size=${viewport.width},${viewport.height}`,
    'about:blank',
  ], { stdio: 'ignore' })

  let cdp
  try {
    const version = await waitForChrome(port)
    cdp = new CDPClient(version.webSocketDebuggerUrl)
    await cdp.connect()
    const runs = []
    const runRoutes = selectedRoutes
    const runScenarios = traceMode && !args.scenarios ? ['cold'] : scenarios
    const individualScenarios = new Set(['cold', 'warm', 'auto-refresh', 'background', 'sse'])
    for (const route of runRoutes) {
      const allowedScenarios = runScenarios.filter((scenario) => {
        if (scenario === 'modal' && !route.modalSelector && !route.modalSelectorText) return false
        if (scenario === 'sidebar' && (!route.auth || viewport.name === 'mobile')) return false
        if (scenario === 'dropdown' && !route.auth) return false
        if (scenario === 'route-switch' && !route.switchPaths?.length) return false
        if (scenario === 'chart-update' && !route.chartUpdate) return false
        if (scenario === 'theme-toggle' && !route.auth && route.path !== '/home') return false
        if (scenario === 'auto-refresh' && !route.autoRefreshStorageKey) return false
        if (scenario === 'background' && !route.auth) return false
        if (scenario === 'sse' && !route.auth) return false
        return true
      })
      const batch = allowedScenarios.filter((scenario) => !individualScenarios.has(scenario))
      if (batch.length) {
        process.stderr.write(`[perf] ${viewport.name} ${route.path} interactions(${batch.join(',')})...\n`)
        try {
          const batchRuns = await measureInteractionBatch(cdp, route, batch, authSession)
          runs.push(...batchRuns)
        } catch (error) {
          runs.push({
            route: route.path,
            routeName: route.name,
            scenario: 'interaction-batch',
            viewport,
            cpuSlowdown,
            error: error.message,
          })
          process.stderr.write(` ERROR ${error.message}\n`)
        }
      }
      for (const scenario of allowedScenarios.filter((item) => individualScenarios.has(item))) {
        process.stderr.write(`[perf] ${viewport.name} ${route.path} ${scenario}...`)
        try {
          const run = await measureRun(cdp, route, scenario, authSession)
          runs.push(run)
          process.stderr.write(` fps=${run.frame?.averageFps ?? 0} p95=${run.frame?.p95FrameMs ?? 0}ms\n`)
        } catch (error) {
          runs.push({
            route: route.path,
            routeName: route.name,
            scenario,
            viewport,
            cpuSlowdown,
            error: error.message,
          })
          process.stderr.write(` ERROR ${error.message}\n`)
        }
      }
    }

    const payload = {
      meta: {
        timestamp: new Date().toISOString(),
        label,
        baseUrl,
        backendUrl,
        viewport,
        cpuSlowdown,
        durationMs,
        settleMs,
        traceMode,
        browser: version.Browser,
        userAgent: version['User-Agent'],
        platform: process.platform,
        node: process.version,
        host: process.env.COMPUTERNAME || process.env.HOSTNAME || '',
        fixture,
      },
      runs,
    }
    await mkdir(dirname(outputPath), { recursive: true })
    await writeFile(outputPath, `${JSON.stringify(payload, null, 2)}\n`, 'utf8')
    const summary = runs.reduce((accumulator, run) => {
      if (run.error) {
        accumulator.errors += 1
        return accumulator
      }
      accumulator.total += 1
      accumulator.fpsTotal += run.frame.averageFps
      accumulator.p95Total += run.frame.p95FrameMs
      accumulator.longTasks += run.frame.longTaskCount
      return accumulator
    }, { total: 0, errors: 0, fpsTotal: 0, p95Total: 0, longTasks: 0 })
    console.log(JSON.stringify({
      output: outputPath,
      runs: runs.length,
      failed: summary.errors,
      averageFps: summary.total ? Number((summary.fpsTotal / summary.total).toFixed(2)) : 0,
      averageP95FrameMs: summary.total ? Number((summary.p95Total / summary.total).toFixed(2)) : 0,
      longTasks: summary.longTasks,
    }, null, 2))
  } finally {
    cdp?.close()
    chromeProcess.kill()
    await sleep(200)
    await rm(profileDir, { recursive: true, force: true }).catch(() => {})
  }
}

main().catch((error) => {
  console.error(error.stack || error.message)
  process.exit(1)
})
