import { apiClient } from './client'
import type {
  EmailBindingPromptState,
  EmailReminderAction,
  NotificationPreferences,
} from '@/features/usage-report/types'

export async function getNotificationPreferences(): Promise<NotificationPreferences> {
  const { data } = await apiClient.get<NotificationPreferences>('/user/notification-preferences')
  return data
}

export async function updateUsageReportEnabled(enabled: boolean): Promise<NotificationPreferences> {
  const { data } = await apiClient.put<NotificationPreferences>(
    '/user/notification-preferences/usage-report',
    { enabled },
  )
  return data
}

export async function getEmailBindingPrompt(): Promise<EmailBindingPromptState> {
  const { data } = await apiClient.get<EmailBindingPromptState>('/user/email-binding-prompt')
  return data
}

export async function updateEmailBindingPrompt(
  action: EmailReminderAction,
): Promise<EmailBindingPromptState> {
  const { data } = await apiClient.post<EmailBindingPromptState>(
    '/user/email-binding-prompt/action',
    { action },
  )
  return data
}
