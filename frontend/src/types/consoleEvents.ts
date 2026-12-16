export const CONSOLE_EVENT_READY = 'ready' as const
export const CONSOLE_EVENT_TOPICS = ['announcements', 'notice'] as const

export type ConsoleEventTopic = (typeof CONSOLE_EVENT_TOPICS)[number]
export type ConsoleEventName = typeof CONSOLE_EVENT_READY | ConsoleEventTopic

export interface ConsoleEventHandlers {
  onReady?: () => void
  onAnnouncements?: () => void
  onNotice?: () => void
}
