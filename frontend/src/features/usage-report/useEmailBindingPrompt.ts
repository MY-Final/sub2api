import { ref } from 'vue'
import {
  getEmailBindingPrompt,
  updateEmailBindingPrompt,
} from '@/api/userNotifications'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { EmailBindingPromptState, EmailReminderAction } from './types'

export function useEmailBindingPrompt() {
  const state = ref<EmailBindingPromptState | null>(null)
  const loading = ref(true)
  const acting = ref(false)
  const error = ref('')

  async function load() {
    loading.value = true
    error.value = ''
    try {
      state.value = await getEmailBindingPrompt()
    } catch (err) {
      error.value = extractApiErrorMessage(err)
    } finally {
      loading.value = false
    }
  }

  async function act(action: EmailReminderAction): Promise<boolean> {
    if (acting.value) return false
    acting.value = true
    error.value = ''
    try {
      state.value = await updateEmailBindingPrompt(action)
      return true
    } catch (err) {
      error.value = extractApiErrorMessage(err)
      return false
    } finally {
      acting.value = false
    }
  }

  return { state, loading, acting, error, load, act }
}
