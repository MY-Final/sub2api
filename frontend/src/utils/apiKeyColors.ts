export const API_KEY_COLORS = [
  { value: 'blue', hex: '#3b82f6' },
  { value: 'green', hex: '#22c55e' },
  { value: 'purple', hex: '#a855f7' },
  { value: 'orange', hex: '#f97316' },
  { value: 'pink', hex: '#ec4899' },
  { value: 'slate', hex: '#64748b' },
  { value: 'red', hex: '#ef4444' },
  { value: 'amber', hex: '#f59e0b' },
  { value: 'cyan', hex: '#06b6d4' },
  { value: 'teal', hex: '#14b8a6' },
  { value: 'indigo', hex: '#6366f1' },
  { value: 'yellow', hex: '#eab308' }
] as const

const HEX_COLOR_PATTERN = /^#[0-9a-f]{6}$/
const PRESET_COLOR_MAP = new Map<string, string>(
  API_KEY_COLORS.map((color) => [color.value, color.hex])
)

export const apiKeyColorHex = (color?: string | null): string | undefined => {
  if (!color) return undefined
  const normalized = color.trim().toLowerCase()
  if (HEX_COLOR_PATTERN.test(normalized)) return normalized
  return PRESET_COLOR_MAP.get(normalized)
}
