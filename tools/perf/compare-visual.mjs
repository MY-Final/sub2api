#!/usr/bin/env node

import { readFile, writeFile, mkdir } from 'node:fs/promises'
import { basename, dirname, resolve } from 'node:path'
import { inflateSync } from 'node:zlib'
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
const baselineDir = resolve(repoRoot, String(args.baseline || 'tools/perf/results/visual-baseline'))
const afterDir = resolve(repoRoot, String(args.after || 'tools/perf/results/visual-after'))
const outputJson = resolve(repoRoot, String(args.output || 'tools/perf/results/visual-diff.json'))
const threshold = Number(args.threshold || 16)

const PNG_SIGNATURE = Buffer.from([137, 80, 78, 71, 13, 10, 26, 10])

function paeth(left, above, upperLeft) {
  const estimate = left + above - upperLeft
  const leftDistance = Math.abs(estimate - left)
  const aboveDistance = Math.abs(estimate - above)
  const upperLeftDistance = Math.abs(estimate - upperLeft)
  if (leftDistance <= aboveDistance && leftDistance <= upperLeftDistance) return left
  if (aboveDistance <= upperLeftDistance) return above
  return upperLeft
}

function decodePng(buffer) {
  if (!buffer.subarray(0, 8).equals(PNG_SIGNATURE)) throw new Error('Invalid PNG signature')
  let offset = 8
  let width = 0
  let height = 0
  let colorType = 0
  let bitDepth = 0
  let interlace = 0
  const imageDataChunks = []
  while (offset < buffer.length) {
    const length = buffer.readUInt32BE(offset)
    const type = buffer.toString('ascii', offset + 4, offset + 8)
    const data = buffer.subarray(offset + 8, offset + 8 + length)
    offset += 12 + length
    if (type === 'IHDR') {
      width = data.readUInt32BE(0)
      height = data.readUInt32BE(4)
      bitDepth = data[8]
      colorType = data[9]
      interlace = data[12]
    } else if (type === 'IDAT') {
      imageDataChunks.push(data)
    } else if (type === 'IEND') {
      break
    }
  }
  if (bitDepth !== 8 || interlace !== 0 || ![2, 6].includes(colorType)) {
    throw new Error(`Unsupported PNG format: depth=${bitDepth}, color=${colorType}, interlace=${interlace}`)
  }
  const channels = colorType === 6 ? 4 : 3
  const bytesPerPixel = channels
  const stride = width * channels
  const raw = inflateSync(Buffer.concat(imageDataChunks))
  const pixels = Buffer.alloc(stride * height)
  let rawOffset = 0
  let previous = Buffer.alloc(stride)
  for (let rowIndex = 0; rowIndex < height; rowIndex += 1) {
    const filter = raw[rawOffset]
    rawOffset += 1
    const row = Buffer.from(raw.subarray(rawOffset, rawOffset + stride))
    rawOffset += stride
    for (let index = 0; index < stride; index += 1) {
      const left = index >= bytesPerPixel ? row[index - bytesPerPixel] : 0
      const above = previous[index]
      const upperLeft = index >= bytesPerPixel ? previous[index - bytesPerPixel] : 0
      if (filter === 1) row[index] = (row[index] + left) & 0xff
      else if (filter === 2) row[index] = (row[index] + above) & 0xff
      else if (filter === 3) row[index] = (row[index] + ((left + above) >> 1)) & 0xff
      else if (filter === 4) row[index] = (row[index] + paeth(left, above, upperLeft)) & 0xff
      else if (filter !== 0) throw new Error(`Unsupported PNG filter ${filter}`)
    }
    row.copy(pixels, rowIndex * stride)
    previous = row
  }
  return { width, height, channels, pixels }
}

function comparePng(baseline, after) {
  if (baseline.width !== after.width || baseline.height !== after.height || baseline.channels !== after.channels) {
    throw new Error('Image dimensions differ')
  }
  const pixelCount = baseline.width * baseline.height
  let differentPixels = 0
  let totalAbsoluteDifference = 0
  let maximumChannelDifference = 0
  for (let pixelIndex = 0; pixelIndex < pixelCount; pixelIndex += 1) {
    const baseOffset = pixelIndex * baseline.channels
    let pixelExceedsThreshold = false
    for (let channel = 0; channel < 3; channel += 1) {
      const difference = Math.abs(baseline.pixels[baseOffset + channel] - after.pixels[baseOffset + channel])
      totalAbsoluteDifference += difference
      maximumChannelDifference = Math.max(maximumChannelDifference, difference)
      if (difference > threshold) pixelExceedsThreshold = true
    }
    if (pixelExceedsThreshold) differentPixels += 1
  }
  return {
    width: baseline.width,
    height: baseline.height,
    differentPixels,
    differentPixelRatio: Number((differentPixels / pixelCount).toFixed(6)),
    meanAbsoluteDifference: Number((totalAbsoluteDifference / (pixelCount * 3)).toFixed(4)),
    maximumChannelDifference,
  }
}

async function main() {
  const baselineManifest = JSON.parse(await readFile(resolve(baselineDir, 'manifest.json'), 'utf8'))
  const afterManifest = JSON.parse(await readFile(resolve(afterDir, 'manifest.json'), 'utf8'))
  const afterByName = new Map(afterManifest.captures.map((capture) => [basename(capture.file), capture]))
  const rows = []
  for (const baselineCapture of baselineManifest.captures) {
    const name = basename(baselineCapture.file)
    const afterCapture = afterByName.get(name)
    if (!afterCapture) {
      rows.push({ name, missing: true })
      continue
    }
    const baselineImage = decodePng(await readFile(baselineCapture.file))
    const afterImage = decodePng(await readFile(afterCapture.file))
    rows.push({
      name,
      route: baselineCapture.route,
      viewport: baselineCapture.viewport,
      theme: baselineCapture.theme,
      baselineNodes: baselineCapture.nodes,
      afterNodes: afterCapture.nodes,
      ...comparePng(baselineImage, afterImage),
    })
  }
  const matched = rows.filter((row) => !row.missing)
  const summary = {
    threshold,
    images: matched.length,
    missingImages: rows.length - matched.length,
    totalPixels: matched.reduce((total, row) => total + row.width * row.height, 0),
    differentPixels: matched.reduce((total, row) => total + row.differentPixels, 0),
    meanAbsoluteDifference: matched.length
      ? Number((matched.reduce((total, row) => total + row.meanAbsoluteDifference, 0) / matched.length).toFixed(4))
      : 0,
    maximumChannelDifference: matched.reduce((maximum, row) => Math.max(maximum, row.maximumChannelDifference), 0),
    changedImages: matched.filter((row) => row.differentPixels > 0).length,
  }
  await mkdir(dirname(outputJson), { recursive: true })
  await writeFile(outputJson, `${JSON.stringify({ summary, rows }, null, 2)}\n`, 'utf8')
  console.log(JSON.stringify(summary, null, 2))
}

main().catch((error) => {
  console.error(error.stack || error.message)
  process.exit(1)
})
