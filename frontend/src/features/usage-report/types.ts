export type EmailReminderPolicy = 'normal' | 'snooze' | 'off'

export type EmailReminderAction = 'snooze_today' | 'snooze_week' | 'off' | 'reset'

export interface EmailBindingPromptState {
  needs_binding: boolean
  verified_emails: string[]
  email_reminder_policy: EmailReminderPolicy
  email_reminder_until: number
  should_prompt: boolean
}

export interface NotificationPreferences {
  usage_report_enabled: boolean
  usage_report_disabled: boolean
  email_reminder_policy: EmailReminderPolicy
  email_reminder_until: number
  updated_at: string
  email_binding_prompt: EmailBindingPromptState
}
