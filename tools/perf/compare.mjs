#!/usr/bin/env node

import { readFile, writeFile, mkdir } from 'node:fs/promises'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const scriptDir = dirname(fileURLToPath(import.meta.url))
const repoRoot = resolve(scriptDir, '../..')

function parseArgs(argv) {
  const args = {}
  for (let index = 0; index < argv.length; index += 1) {
    const token = argv[index]
    if (!token.startsWith('--')) continue
    const key = token.slice(2)
    const next = argv[index + 1]
    if (!next || next.startsWith('--')) args[key] = true
    else {
      args[key] = next
      index += 1
    }
  }
  return args
}

const args = parseArgs(process.argv.slice(2))
const baselinePaths = String(args.baseline || 'tools/perf/results/baseline-desktop-v2.json').split(',').map((value) => resolve(repoRoot, value.trim()))
const afterPaths = String(args.after || 'tools/perf/results/after-final-desktop.json').split(',').map((value) => resolve(repoRoot, value.trim()))
const outputPath = resolve(repoRoot, String(args.output || 'tools/perf/results/comparison.md'))
const title = String(args.title || '基线与修复后对比')

async function loadRuns(paths) {
  const runs = []
  for (const path of paths) {
    const payload = JSON.parse(await readFile(path, 'utf8'))
    for (const run of payload.runs || []) {
      if (!run.error) runs.push(run)
    }
  }
  return runs
}

function formatNumber(value, digits = 2) {
  if (value === null || value === undefined || Number.isNaN(Number(value))) return '—'
  return Number(value).toFixed(digits)
}

function keyOf(run) {
  return `${run.route}|${run.scenario}`
}

function indexRuns(runs) {
  const indexed = new Map()
  for (const run of runs) indexed.set(keyOf(run), run)
  return indexed
}

function average(values) {
  const valid = values.filter((value) => value !== null && value !== undefined && !Number.isNaN(Number(value)))
  if (!valid.length) return null
  return valid.reduce((total, value) => total + Number(value), 0) / valid.length
}

function sum(values) {
  return values.reduce((total, value) => total + Number(value || 0), 0)
}

function maximum(values) {
  const valid = values.filter((value) => value !== null && value !== undefined)
  if (!valid.length) return null
  return Math.max(...valid.map(Number))
}

function aggregate(runs) {
  const frames = runs.map((run) => run.frame)
  const metrics = runs.map((run) => run.metrics)
  return {
    count: runs.length,
    averageFps: average(frames.map((frame) => frame.averageFps)),
    averageP95: average(frames.map((frame) => frame.p95FrameMs)),
    over33: sum(frames.map((frame) => frame.framesOver33ms)),
    over50: sum(frames.map((frame) => frame.framesOver50ms)),
    longTasks: sum(frames.map((frame) => frame.longTaskCount)),
    longTaskMax: maximum(frames.map((frame) => frame.longTaskMaxMs)),
    layout: sum(metrics.map((metric) => metric?.layoutCount || 0)),
    recalcStyle: sum(metrics.map((metric) => metric?.recalcStyleCount || 0)),
    script: average(metrics.map((metric) => metric?.scriptDurationMs)),
    heapMb: average(metrics.map((metric) => metric?.jsHeapUsedSize === null || metric?.jsHeapUsedSize === undefined ? null : metric.jsHeapUsedSize / 1024 / 1024)),
    nodes: average(metrics.map((metric) => metric?.nodes)),
  }
}

function groupByRoute(runs) {
  const groups = new Map()
  for (const run of runs) {
    const current = groups.get(run.route) || []
    current.push(run)
    groups.set(run.route, current)
  }
  return groups
}

const baselineRuns = await loadRuns(baselinePaths)
const afterRuns = await loadRuns(afterPaths)
const baselineIndex = indexRuns(baselineRuns)
const afterIndex = indexRuns(afterRuns)
const matchedKeys = [...baselineIndex.keys()].filter((key) => afterIndex.has(key))
const baselineMatched = matchedKeys.map((key) => baselineIndex.get(key))
const afterMatched = matchedKeys.map((key) => afterIndex.get(key))
const baselineOverall = aggregate(baselineMatched)
const afterOverall = aggregate(afterMatched)

function changeText(before, after, digits = 2, percent = true) {
  if (before === null || after === null || Number(before) === 0) {
    return `${formatNumber(before, digits)} / ${formatNumber(after, digits)}`
  }
  const percentValue = ((Number(after) - Number(before)) / Number(before)) * 100
  return `${formatNumber(before, digits)} / ${formatNumber(after, digits)}${percent ? ` (${percentValue >= 0 ? '+' : ''}${percentValue.toFixed(1)}%)` : ''}`
}

const lines = [
  `# ${title}`,
  '',
  `- 基线有效记录：${baselineRuns.length}`,
  `- 修复后有效记录：${afterRuns.length}`,
  `- 配对记录：${matchedKeys.length}`,
  '',
  '## 整体汇总',
  '',
  '| 指标 | 基线 | 修复后 | 变化 |',
  '| --- | ---: | ---: | ---: |',
  `| 平均 FPS | ${formatNumber(baselineOverall.averageFps)} | ${formatNumber(afterOverall.averageFps)} | ${(afterOverall.averageFps - baselineOverall.averageFps).toFixed(2)} |`,
  `| 平均 P95 帧时间 | ${formatNumber(baselineOverall.averageP95)}ms | ${formatNumber(afterOverall.averageP95)}ms | ${(((afterOverall.averageP95 - baselineOverall.averageP95) / baselineOverall.averageP95) * 100).toFixed(1)}% |`,
  `| >33ms 帧数 | ${baselineOverall.over33} | ${afterOverall.over33} | ${baselineOverall.over33 ? (((afterOverall.over33 - baselineOverall.over33) / baselineOverall.over33) * 100).toFixed(1) : '0.0'}% |`,
  `| >50ms 帧数 | ${baselineOverall.over50} | ${afterOverall.over50} | ${baselineOverall.over50 ? (((afterOverall.over50 - baselineOverall.over50) / baselineOverall.over50) * 100).toFixed(1) : '0.0'}% |`,
  `| Long Task 合计 | ${baselineOverall.longTasks} | ${afterOverall.longTasks} | ${baselineOverall.longTasks ? (((afterOverall.longTasks - baselineOverall.longTasks) / baselineOverall.longTasks) * 100).toFixed(1) : '0.0'}% |`,
  `| 最长 Long Task | ${formatNumber(baselineOverall.longTaskMax)}ms | ${formatNumber(afterOverall.longTaskMax)}ms | |`,
  `| Layout 合计 | ${baselineOverall.layout} | ${afterOverall.layout} | |`,
  `| Recalc Style 合计 | ${baselineOverall.recalcStyle} | ${afterOverall.recalcStyle} | |`,
  `| 平均脚本执行时间 | ${formatNumber(baselineOverall.script)}ms | ${formatNumber(afterOverall.script)}ms | |`,
  `| 平均 JS 堆 | ${formatNumber(baselineOverall.heapMb)}MB | ${formatNumber(afterOverall.heapMb)}MB | |`,
  `| 平均 DOM 节点 | ${formatNumber(baselineOverall.nodes, 0)} | ${formatNumber(afterOverall.nodes, 0)} | |`,
  '',
  '## 逐页汇总',
  '',
  '| 页面 | 场景数 | 平均 FPS（基线/修复后） | 最高 P95(ms)（基线/修复后） | Long Task（基线/修复后） | 最长任务(ms)（基线/修复后） | Layout（基线/修复后） | 修复后 DOM 节点 |',
  '| --- | ---: | --- | --- | --- | --- | --- | ---: |',
]

const baselineByRoute = groupByRoute(baselineMatched)
for (const [route, baselineRouteRuns] of baselineByRoute) {
  const afterRouteRuns = matchedKeys.filter((key) => key.startsWith(`${route}|`)).map((key) => afterIndex.get(key))
  const before = aggregate(baselineRouteRuns)
  const after = aggregate(afterRouteRuns)
  lines.push(`| ${route} | ${before.count} | ${formatNumber(before.averageFps)} / ${formatNumber(after.averageFps)} | ${formatNumber(maximum(baselineRouteRuns.map((run) => run.frame.p95FrameMs)))} / ${formatNumber(maximum(afterRouteRuns.map((run) => run.frame.p95FrameMs)))} | ${before.longTasks} / ${after.longTasks} | ${formatNumber(before.longTaskMax)} / ${formatNumber(after.longTaskMax)} | ${before.layout} / ${after.layout} | ${formatNumber(after.nodes, 0)} |`)
}

lines.push('', '## 逐场景明细', '', '| 页面 | 场景 | 平均 FPS（基线/修复后） | P95(ms)（基线/修复后） | Long Task（基线/修复后） | 最长任务(ms)（基线/修复后） |', '| --- | --- | --- | --- | --- | --- |')
for (const key of matchedKeys) {
  const before = baselineIndex.get(key)
  const after = afterIndex.get(key)
  lines.push(`| ${before.route} | ${before.scenario} | ${formatNumber(before.frame.averageFps)} / ${formatNumber(after.frame.averageFps)} | ${formatNumber(before.frame.p95FrameMs)} / ${formatNumber(after.frame.p95FrameMs)} | ${before.frame.longTaskCount} / ${after.frame.longTaskCount} | ${formatNumber(before.frame.longTaskMaxMs)} / ${formatNumber(after.frame.longTaskMaxMs)} |`)
}

const steadyScenarios = new Set(['idle', 'scroll'])
const steadyRuns = afterMatched.filter((run) => steadyScenarios.has(run.scenario))
const longTaskOver100 = afterMatched.filter((run) => (run.frame.longTaskMaxMs || 0) > 100)
const enoughData = afterMatched.filter((run) => run.metrics?.layoutCount !== null && run.metrics?.layoutCount !== undefined)
lines.push(
  '',
  '## 验收统计',
  '',
  `- 修复后最低平均 FPS：${formatNumber(Math.min(...afterMatched.map((run) => run.frame.averageFps)))}`,
  `- 稳态与连续滚动记录：${steadyRuns.length} 条，Long Task 合计 ${steadyRuns.reduce((total, run) => total + run.frame.longTaskCount, 0)}`,
  `- 修复后存在超过 100ms Long Task 的记录：${longTaskOver100.length} 条`,
  `- 具有指标记录的样本：${enoughData.length} 条`,
  '',
  '超过 100ms Long Task 明细：',
  '',
  '| 页面 | 场景 | 最长任务(ms) | 平均 FPS | P95(ms) |',
  '| --- | --- | ---: | ---: | ---: |',
  ...afterMatched
    .filter((run) => (run.frame.longTaskMaxMs || 0) > 100)
    .sort((left, right) => right.frame.longTaskMaxMs - left.frame.longTaskMaxMs)
    .map((run) => `| ${run.route} | ${run.scenario} | ${formatNumber(run.frame.longTaskMaxMs)} | ${formatNumber(run.frame.averageFps)} | ${formatNumber(run.frame.p95FrameMs)} |`),
  '',
)

await mkdir(dirname(outputPath), { recursive: true })
await writeFile(outputPath, `${lines.join('\n')}\n`, 'utf8')
console.log(JSON.stringify({ output: outputPath, baseline: baselineRuns.length, after: afterRuns.length, matched: matchedKeys.length }, null, 2))
