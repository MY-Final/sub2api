export function createIdempotencyKey(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `finance-${Date.now()}-${Math.random().toString(36).slice(2)}-${Math.random().toString(36).slice(2)}`
}

export class PayloadBoundIdempotencyKey {
  private key = ''
  private fingerprint = ''

  resolve(payload: unknown): string {
    const nextFingerprint = JSON.stringify(payload)
    if (!this.key || this.fingerprint !== nextFingerprint) {
      this.key = createIdempotencyKey()
      this.fingerprint = nextFingerprint
    }
    return this.key
  }

  reset(): void {
    this.key = ''
    this.fingerprint = ''
  }
}
