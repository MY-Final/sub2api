export const CSV_UTF8_BOM = '\uFEFF'

export function guardCsvFormula(value: string): string {
  const trimmed = value.trimStart()
  if (trimmed === '') return value
  const first = trimmed[0]
  if (first === '=' || first === '+' || first === '-' || first === '@') {
    return `'${value}`
  }
  return value
}

function toCsvCellText(value: unknown): string {
  if (value === null || value === undefined) return ''
  if (typeof value === 'string') return guardCsvFormula(value)
  return String(value)
}

export function escapeCsvCell(value: unknown): string {
  const text = toCsvCellText(value)
  if (/[",\r\n]/.test(text)) {
    return `"${text.replace(/"/g, '""')}"`
  }
  return text
}

export function buildCsvContent(
  headers: readonly string[],
  rows: readonly (readonly unknown[])[],
): string {
  const lines = [headers, ...rows].map((row) => row.map(escapeCsvCell).join(','))
  return `${CSV_UTF8_BOM}${lines.join('\r\n')}\r\n`
}

export function buildCsvFilename(listName: string, now: Date = new Date()): string {
  const pad = (value: number) => String(value).padStart(2, '0')
  const stamp = [
    now.getUTCFullYear(),
    pad(now.getUTCMonth() + 1),
    pad(now.getUTCDate()),
    '-',
    pad(now.getUTCHours()),
    pad(now.getUTCMinutes()),
    pad(now.getUTCSeconds()),
  ].join('')
  const safeListName = listName
    .trim()
    .replace(/[^a-zA-Z0-9._-]+/g, '-')
    .replace(/^-+|-+$/g, '') || 'export'
  return `${safeListName}-${stamp}.csv`
}

export function parseContentDispositionFilename(header: string | null | undefined): string {
  if (!header) return ''
  const utf8Match = /filename\*\s*=\s*UTF-8''([^;]+)/i.exec(header)
  if (utf8Match?.[1]) {
    try {
      return decodeURIComponent(utf8Match[1].trim().replace(/^"|"$/g, ''))
    } catch {
      // Fall back to the plain filename parameter when the extended value is malformed.
    }
  }
  const match = /filename\s*=\s*(?:"((?:[^"\\]|\\.)*)"|([^;]+))/i.exec(header)
  const raw = (match?.[1] ?? match?.[2] ?? '').trim()
  if (!raw) return ''
  return raw.replace(/^"|"$/g, '').replace(/\\(.)/g, '$1')
}

export function downloadCsvBlob(filename: string, blob: Blob): void {
  if (typeof document === 'undefined' || typeof URL === 'undefined') return
  if (typeof URL.createObjectURL !== 'function') return
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.style.display = 'none'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}

export function downloadCsvContent(filename: string, content: string): void {
  downloadCsvBlob(filename, new Blob([content], { type: 'text/csv;charset=utf-8;' }))
}
