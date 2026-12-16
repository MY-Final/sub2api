import { ref } from 'vue'
import {
  getNotificationPreferences,
  updateUsageReportEnabled,
} from '@/api/userNotifications'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { NotificationPreferences } from './types'

export function useDailyUsageReportPreference() {
  const preferences = ref<NotificationPreferences | null>(null)
  const loading = ref(true)
  const saving = ref(false)
  const error = ref('')

  async function load() {
    loading.value = true
    error.value = ''
    try {
      preferences.value = await getNotificationPreferences()
    } catch (err) {
      error.value = extractApiErrorMessage(err)
    } finally {
      loading.value = false
    }
  }

  async function setEnabled(enabled: boolean): Promise<boolean> {
    if (saving.value) return false
    saving.value = true
    error.value = ''
    try {
      preferences.value = await updateUsageReportEnabled(enabled)
      return true
    } catch (err) {
      error.value = extractApiErrorMessage(err)
      return false
    } finally {
      saving.value = false
    }
  }

  return { preferences, loading, saving, error, load, setEnabled }
}
