import { SITE_CUSTOMIZATION_UPDATED_EVENT } from '@/types/site'

export function notifySiteCustomizationUpdated(): void {
  if (typeof window === 'undefined') {
    return
  }
  window.dispatchEvent(new CustomEvent(SITE_CUSTOMIZATION_UPDATED_EVENT))
}
