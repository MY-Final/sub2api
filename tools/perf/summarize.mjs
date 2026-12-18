#!/usr/bin/env node

import { readFile, writeFile, mkdir } from 'node:fs/promises'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const scriptDir = dirname(fileURLToPath(import.meta.url))
const repoRoot = resolve(scriptDir, '../..')
const args = process.argv.slice(2)
const options = {}
for (let index = 0; index < args.length; index += 1) {
  if (!args[index].startsWith('--')) continue
  const key = args[index].slice(2)
  const next = args[index + 1]
  if (!next || next.startsWith('--')) options[key] = true
  else {
    options[key] = next
    index += 1
  }
}

function formatNumber(value, digits = 2) {
  if (value === null || value === undefined || Number.isNaN(Number(value))) return '—'
  return Number(value).toFixed(digits)
}

function summarizePayload(payload) {
  const groups = new Map()
  for (const run of payload.runs || []) {
    if (run.error) continue
    const key = `${run.route}|${run.scenario}`
    const current = groups.get(key) || {
      route: run.route,
      routeName: run.routeName,
      scenario: run.scenario,
      viewport: `${run.viewport.width}x${run.viewport.height}`,
      samples: [],
    }
    current.samples.push(run)
    groups.set(key, current)
  }
  return groups
}

function tableFor(payload) {
  const groups = summarizePayload(payload)
  const rows = [...groups.values()].map((group) => {
    const sample = group.samples[0]
    return {
      route: group.route,
      page: group.routeName,
      scenario: group.scenario,
      viewport: group.viewport,
      samples: group.samples.length,
      fps: sample.frame.averageFps,
      p95: sample.frame.p95FrameMs,
      over33: sample.frame.framesOver33ms,
      over50: sample.frame.framesOver50ms,
      longTasks: sample.frame.longTaskCount,
      longTaskMax: sample.frame.longTaskMaxMs,
      layout: sample.metrics.layoutCount,
      style: sample.metrics.recalcStyleCount,
      script: sample.metrics.scriptDurationMs,
      heap: sample.metrics.jsHeapUsedSize,
      nodes: sample.metrics.nodes,
      errors: sample.pageErrors.length,
      extra: sample.extra || {},
    }
  })
  return rows
}

const input = resolve(repoRoot, options.input || 'tools/perf/results/baseline-desktop.json')
const output = resolve(repoRoot, options.output || 'tools/perf/results/summary.md')
const title = options.title || '帧率测量汇总'
const payload = JSON.parse(await readFile(input, 'utf8'))
const rows = tableFor(payload)
const lines = [
  `# ${title}`,
  '',
  `- 采集时间：${payload.meta.timestamp}`,
  `- 浏览器：${payload.meta.browser || '—'}`,
  `- 视口：${payload.meta.viewport.width}x${payload.meta.viewport.height}（${payload.meta.viewport.name}）`,
  `- CPU 降速：${payload.meta.cpuSlowdown}x`,
  `- 服务地址：${payload.meta.baseUrl}`,
  `- 采样结果：${payload.runs.length} 条，失败 ${payload.runs.filter((run) => run.error).length} 条`,
  '',
  '| 页面 | 场景 | 平均 FPS | P95 帧时间(ms) | >33ms | >50ms | Long Tasks | 最长任务(ms) | Layout | Recalc Style | 脚本(ms) | JS 堆(MB) | DOM 节点 |',
  '| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |',
  ...rows.map((row) => `| ${row.route} | ${row.scenario} | ${formatNumber(row.fps)} | ${formatNumber(row.p95)} | ${row.over33} | ${row.over50} | ${row.longTasks} | ${formatNumber(row.longTaskMax)} | ${formatNumber(row.layout, 0)} | ${formatNumber(row.style, 0)} | ${formatNumber(row.script)} | ${formatNumber(row.heap / 1024 / 1024)} | ${formatNumber(row.nodes, 0)} |`),
  '',
]

const badRuns = payload.runs.filter((run) => run.error)
if (badRuns.length) {
  lines.push('## 失败记录', '')
  for (const run of badRuns) lines.push(`- \`${run.route}\` / \`${run.scenario}\`：${run.error}`)
  lines.push('')
}

await mkdir(dirname(output), { recursive: true })
await writeFile(output, `${lines.join('\n')}\n`, 'utf8')
console.log(JSON.stringify({ output, rows: rows.length, failed: badRuns.length }, null, 2))
