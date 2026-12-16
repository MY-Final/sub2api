import type { TicketScreenshot } from '@/api/tickets'
import { TICKET_LIMITS } from './constants'

export type TicketScreenshotMime = 'image/png' | 'image/jpeg'

export interface SelectedScreenshot extends TicketScreenshot {
  id: string
  mime: TicketScreenshotMime
  size: number
}

export function detectTicketImageMime(bytes: Uint8Array): TicketScreenshotMime | null {
  const pngMagic = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]
  if (bytes.length >= pngMagic.length && pngMagic.every((value, index) => bytes[index] === value)) {
    return 'image/png'
  }
  if (bytes.length >= 3 && bytes[0] === 0xff && bytes[1] === 0xd8 && bytes[2] === 0xff) {
    return 'image/jpeg'
  }
  return null
}

function readFileBytes(file: File): Promise<Uint8Array> {
  if (typeof file.arrayBuffer === 'function') {
    return file.arrayBuffer().then((buffer) => new Uint8Array(buffer))
  }
  return new Promise<Uint8Array>((resolve, reject) => {
    const reader = new FileReader()
    reader.addEventListener(
      'load',
      () => resolve(new Uint8Array(reader.result as ArrayBuffer)),
      { once: true }
    )
    reader.addEventListener('error', () => reject(new Error('读取截图失败。')), { once: true })
    reader.readAsArrayBuffer(file)
  })
}

function bytesToBase64(bytes: Uint8Array): string {
  const chunkSize = 0x8000
  let binary = ''
  for (let offset = 0; offset < bytes.length; offset += chunkSize) {
    const chunk = bytes.subarray(offset, offset + chunkSize)
    binary += String.fromCharCode(...chunk)
  }
  return btoa(binary)
}

function normalizeScreenshotName(rawName: string, mime: TicketScreenshotMime, index: number): string {
  const fallback = `screenshot-${index + 1}.${mime === 'image/png' ? 'png' : 'jpg'}`
  const name = rawName.trim() || fallback
  const characters = Array.from(name)
  if (characters.length <= TICKET_LIMITS.title) return name
  const extension = mime === 'image/png' ? '.png' : '.jpg'
  return `${characters.slice(0, TICKET_LIMITS.title - extension.length).join('')}${extension}`
}

function screenshotId(): string {
  return typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
    ? crypto.randomUUID()
    : `shot-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
}

export function createTicketRequestKey(): string {
  return typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
    ? crypto.randomUUID()
    : `ticket-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`
}

export async function prepareScreenshotFile(
  file: File,
  index = 0
): Promise<SelectedScreenshot> {
  if (file.size > TICKET_LIMITS.maxScreenshotBytes) {
    throw new Error('单张截图不能超过 5 MB。')
  }
  const bytes = await readFileBytes(file)
  if (bytes.length > TICKET_LIMITS.maxScreenshotBytes) {
    throw new Error('单张截图不能超过 5 MB。')
  }
  const mime = detectTicketImageMime(bytes)
  if (!mime) {
    throw new Error('仅支持 PNG 或 JPEG 格式的截图。')
  }
  return {
    id: screenshotId(),
    name: normalizeScreenshotName(file.name, mime, index),
    mime,
    size: bytes.length,
    data: `data:${mime};base64,${bytesToBase64(bytes)}`
  }
}

export async function prepareScreenshotFiles(
  files: File[],
  existingCount = 0
): Promise<SelectedScreenshot[]> {
  if (files.length === 0) return []
  if (existingCount + files.length > TICKET_LIMITS.maxScreenshots) {
    throw new Error(`最多上传 ${TICKET_LIMITS.maxScreenshots} 张截图。`)
  }
  const prepared: SelectedScreenshot[] = []
  for (let index = 0; index < files.length; index += 1) {
    prepared.push(await prepareScreenshotFile(files[index], existingCount + index))
  }
  return prepared
}

function isImageFile(file: File): boolean {
  if (file.type.startsWith('image/')) return true
  return /\.(png|jpe?g)$/i.test(file.name)
}

export function extractClipboardImageFiles(event: ClipboardEvent): File[] {
  const clipboard = event.clipboardData
  if (!clipboard) return []
  const directFiles = Array.from(clipboard.files ?? []).filter(isImageFile)
  if (directFiles.length > 0) return directFiles
  const files: File[] = []
  for (const item of Array.from(clipboard.items ?? [])) {
    if (item.kind !== 'file') continue
    const file = item.getAsFile()
    if (file && isImageFile(file)) files.push(file)
  }
  return files
}

export function extractDroppedFiles(event: DragEvent): File[] {
  return Array.from(event.dataTransfer?.files ?? [])
}
