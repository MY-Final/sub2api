import { createReadStream, existsSync, statSync } from 'node:fs'
import { createServer, request as httpRequest } from 'node:http'
import { extname, join, normalize, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const defaultDist = resolve(fileURLToPath(new URL('../../backend/internal/web/dist', import.meta.url)))
const backendUrl = process.env.PERF_BACKEND_URL || 'http://127.0.0.1:18080'
const port = Number(process.env.PERF_PORT || 43174)
const host = process.env.PERF_HOST || '127.0.0.1'
const distDir = resolve(process.env.PERF_DIST_DIR || defaultDist)
const proxyPrefixes = ['/api/', '/v1/', '/setup']
const contentTypes = {
  '.css': 'text/css; charset=utf-8',
  '.html': 'text/html; charset=utf-8',
  '.ico': 'image/x-icon',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.map': 'application/json; charset=utf-8',
  '.png': 'image/png',
  '.svg': 'image/svg+xml',
  '.webp': 'image/webp',
  '.woff2': 'font/woff2',
}

function proxyRequest(req, res) {
  const target = new URL(req.url || '/', backendUrl)
  const headers = { ...req.headers, host: target.host }
  const upstream = httpRequest(target, { method: req.method, headers }, (upstreamRes) => {
    res.writeHead(upstreamRes.statusCode || 502, upstreamRes.headers)
    upstreamRes.pipe(res)
  })
  res.on('close', () => {
    if (!res.writableEnded) upstream.destroy()
  })
  upstream.on('error', (error) => {
    if (!res.headersSent) res.writeHead(502, { 'content-type': 'text/plain; charset=utf-8' })
    res.end(`proxy error: ${error.message}`)
  })
  req.pipe(upstream)
}

function sendFile(res, filePath) {
  res.writeHead(200, {
    'content-type': contentTypes[extname(filePath).toLowerCase()] || 'application/octet-stream',
    'cache-control': 'no-cache',
  })
  createReadStream(filePath).pipe(res)
}

const server = createServer((req, res) => {
  if (proxyPrefixes.some((prefix) => (req.url || '').startsWith(prefix))) {
    proxyRequest(req, res)
    return
  }

  const pathname = decodeURIComponent(new URL(req.url || '/', 'http://localhost').pathname)
  const candidate = resolve(distDir, `.${normalize(pathname)}`)
  if (candidate.startsWith(distDir) && existsSync(candidate) && statSync(candidate).isFile()) {
    sendFile(res, candidate)
    return
  }

  const indexPath = join(distDir, 'index.html')
  if (!existsSync(indexPath)) {
    res.writeHead(404, { 'content-type': 'text/plain; charset=utf-8' })
    res.end(`index.html not found in ${distDir}`)
    return
  }
  sendFile(res, indexPath)
})

server.listen(port, host, () => {
  console.log(`perf static server: http://${host}:${port} -> ${distDir}, proxy ${backendUrl}`)
})
