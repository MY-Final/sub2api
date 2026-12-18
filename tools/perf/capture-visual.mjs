#!/usr/bin/env node

import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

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
  { path: '/home', auth: false },
  { path: '/login', auth: false },
  { path: '/dashboard', auth: true },
  { path: '/usage', auth: true },
  { path: '/admin/dashboard', auth: true },
  { path: '/admin/ops', auth: true },
  { path: '/admin/settings', auth: true },
]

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
const baseUrl = String(args['base-url'] || 'http://127.0.0.1:43174').replace(/\/$/, '')
const backendUrl = String(args['backend-url'] || 'http://127.0.0.1:18080').replace(/\/$/, '')
const email = String(process.env.PERF_EMAIL || args.email || 'admin@sub2api.test')
const password = String(process.env.PERF_PASSWORD || args.password || '')
const settleMs = Number(args.settle || 1500)
const label = String(args.label || 'visual')
const outputDir = resolve(repoRoot, String(args['output-dir'] || `tools/perf/results/${label}`))
const routes = String(args.routes || '/home,/login,/dashboard,/usage,/admin/dashboard,/admin/ops,/admin/settings')
  .split(',')
  .map((route) => route.trim())
  .filter(Boolean)
  .map((routePath) => ROUTES.find((route) => route.path === routePath) || { path: routePath, auth: routePath !== '/home' && routePath !== '/login' })
const viewportNames = String(args.viewports || '1440x900,390x844').split(',').map((entry) => entry.trim()).filter(Boolean)
const themes = String(args.themes || 'light,dark').split(',').map((entry) => entry.trim()).filter(Boolean)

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
    } catch {}
    await sleep(100)
  }
  throw new Error('Chrome DevTools endpoint did not become ready')
}

async function login(emailAddress, secret) {
  const response = await fetch(`${backendUrl}/api/v1/auth/login`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ email: emailAddress, password: secret }),
  })
  const payload = await response.json()
  if (!response.ok || payload.code !== 0 || !payload.data?.access_token) {
    throw new Error(`Login failed: HTTP ${response.status}`)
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

function storageScript(route, authSession, theme) {
  const entries = [['theme', theme]]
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
  const authKeys = ['auth_token', 'refresh_token', 'auth_user', 'token_expires_at']
  return `(() => {
    try {
      ${entries.map(([key, value]) => `localStorage.setItem(${JSON.stringify(key)}, ${JSON.stringify(value)});`).join('\n      ')}
      ${route.auth ? '' : authKeys.map((key) => `localStorage.removeItem(${JSON.stringify(key)});`).join('\n      ')}
    } catch {}
  })()`
}

async function evaluate(cdp, sessionId, expression, awaitPromise = false) {
  const response = await cdp.send('Runtime.evaluate', {
    expression,
    awaitPromise,
    returnByValue: true,
    userGesture: true,
  }, sessionId)
  if (response.exceptionDetails) throw new Error(`Runtime evaluation failed: ${response.exceptionDetails.text}`)
  return response.result?.value
}

async function navigate(cdp, sessionId, routePath) {
  const loadPromise = cdp.waitFor('Page.loadEventFired', 15000, sessionId)
  await cdp.send('Page.navigate', { url: `${baseUrl}${routePath}` }, sessionId)
  await Promise.race([loadPromise.catch(() => null), sleep(15000)])
  const deadline = Date.now() + 15000
  while (Date.now() < deadline) {
    try {
      if (await evaluate(cdp, sessionId, 'document.readyState') === 'complete') break
    } catch {}
    await sleep(100)
  }
}

async function waitForNetworkSettle(cdp, sessionId, quietMs = 650, maxMs = 12000) {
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

function fileName(viewportName, theme, routePath) {
  const routePart = routePath === '/' ? 'root' : routePath.replace(/^\/+/, '').replace(/[^a-z0-9]+/gi, '_')
  return `${viewportName}-${theme}-${routePart}.png`
}

async function capturePage(cdp, route, viewportName, theme, authSession) {
  const [width, height] = viewportName.split('x').map(Number)
  const { targetId } = await cdp.send('Target.createTarget', { url: 'about:blank' })
  const { sessionId } = await cdp.send('Target.attachToTarget', { targetId, flatten: true })
  const pageErrors = []
  const offException = cdp.on('Runtime.exceptionThrown', (params, eventSession) => {
    if (eventSession === sessionId) pageErrors.push(params.exceptionDetails?.text || 'Runtime exception')
  })
  try {
    await Promise.all([
      cdp.send('Page.enable', {}, sessionId),
      cdp.send('Runtime.enable', {}, sessionId),
      cdp.send('Network.enable', {}, sessionId),
    ])
    await cdp.send('Emulation.setDeviceMetricsOverride', {
      width,
      height,
      deviceScaleFactor: 1,
      mobile: width <= 500,
      screenWidth: width,
      screenHeight: height,
    }, sessionId)
    await cdp.send('Page.addScriptToEvaluateOnNewDocument', {
      source: storageScript(route, authSession, theme),
    }, sessionId)
    await navigate(cdp, sessionId, route.path)
    await waitForNetworkSettle(cdp, sessionId)
    await sleep(settleMs)
    const state = await evaluate(cdp, sessionId, `(() => {
      window.scrollTo(0, 0);
      document.querySelectorAll('svg').forEach((svg) => {
        if (typeof svg.pauseAnimations === 'function') {
          svg.pauseAnimations();
          svg.setCurrentTime(0);
        }
      });
      document.getAnimations().forEach((animation) => {
        try {
          animation.pause();
          animation.currentTime = 0;
        } catch {}
      });
      return {
        theme: document.documentElement.classList.contains('dark') ? 'dark' : 'light',
        nodes: document.querySelectorAll('*').length,
        title: document.title,
      };
    })()`)
    await sleep(120)
    const screenshot = await cdp.send('Page.captureScreenshot', {
      format: 'png',
      fromSurface: true,
      captureBeyondViewport: false,
    }, sessionId)
    const outputFile = resolve(outputDir, fileName(viewportName, theme, route.path))
    await writeFile(outputFile, Buffer.from(screenshot.data, 'base64'))
    return {
      route: route.path,
      viewport: viewportName,
      theme,
      file: outputFile,
      appliedTheme: state.theme,
      nodes: state.nodes,
      title: state.title,
      pageErrors,
    }
  } finally {
    offException()
    await cdp.send('Target.closeTarget', { targetId }).catch(() => {})
  }
}

async function main() {
  const chromePath = chromeCandidates.find((candidate) => existsSync(candidate))
  if (!chromePath) throw new Error('Chrome or Edge executable not found')
  if (routes.some((route) => route.auth) && !password) throw new Error('PERF_PASSWORD is required')
  const authSession = password ? await login(email, password) : null
  await mkdir(outputDir, { recursive: true })
  const port = await findFreePort()
  const profileDir = await mkdtemp(`${tmpdir()}\\sub2api-visual-`)
  const chromeProcess = spawn(chromePath, [
    '--headless=new',
    `--remote-debugging-port=${port}`,
    `--user-data-dir=${profileDir}`,
    '--no-first-run',
    '--no-default-browser-check',
    '--disable-extensions',
    '--disable-background-networking',
    '--disable-features=Translate,CalculateNativeWinOcclusion',
    'about:blank',
  ], { stdio: 'ignore' })

  let cdp
  try {
    const version = await waitForChrome(port)
    cdp = new CDPClient(version.webSocketDebuggerUrl)
    await cdp.connect()
    const captures = []
    for (const viewportName of viewportNames) {
      for (const theme of themes) {
        for (const route of routes) {
          process.stderr.write(`[visual] ${viewportName} ${theme} ${route.path}...\n`)
          captures.push(await capturePage(cdp, route, viewportName, theme, authSession))
        }
      }
    }
    await writeFile(resolve(outputDir, 'manifest.json'), `${JSON.stringify({
      meta: {
        timestamp: new Date().toISOString(),
        label,
        baseUrl,
        backendUrl,
        browser: version.Browser,
        userAgent: version['User-Agent'],
        settleMs,
      },
      captures,
    }, null, 2)}\n`, 'utf8')
    console.log(JSON.stringify({ outputDir, captures: captures.length, errors: captures.filter((capture) => capture.pageErrors.length).length }, null, 2))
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
