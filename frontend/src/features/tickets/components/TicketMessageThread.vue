<template>
  <section class="space-y-3" aria-label="工单消息">
    <div v-if="before > 0 || hasMore" class="flex flex-wrap items-center gap-2">
      <button
        v-if="hasMore && messages.length > 0"
        type="button"
        class="btn btn-secondary btn-sm"
        :disabled="loading"
        data-testid="ticket-load-older"
        @click="emit('load-older', messages[0].id)"
      >
        {{ loading ? '加载中…' : '加载更早消息' }}
      </button>
      <button
        v-if="before > 0"
        type="button"
        class="btn btn-secondary btn-sm"
        :disabled="loading"
        data-testid="ticket-load-latest"
        @click="emit('load-latest')"
      >
        返回最新消息
      </button>
      <span v-if="before > 0" class="text-xs text-amber-700 dark:text-amber-300">
        当前显示历史消息
      </span>
    </div>

    <div v-if="messages.length === 0" class="rounded-xl border border-dashed border-gray-200 p-6 text-center text-sm text-gray-500 dark:border-dark-700 dark:text-dark-400">
      暂无消息。
    </div>

    <article
      v-for="message in messages"
      :key="message.id"
      class="rounded-2xl border p-4"
      :class="messageClass(message.sender_type)"
      data-testid="ticket-message"
      :data-sender-type="message.sender_type"
    >
      <header class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex min-w-0 items-center gap-2">
          <span
            class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-xs font-semibold"
            :class="avatarClass(message.sender_type)"
            aria-hidden="true"
          >
            {{ avatarText(message) }}
          </span>
          <span class="min-w-0 truncate text-sm font-medium text-gray-900 dark:text-white">
            {{ senderLabel(message) }}
          </span>
          <span
            v-if="message.sender_type === 'note'"
            class="badge badge-warning"
          >
            仅管理员可见
          </span>
        </div>
        <time class="shrink-0 text-xs text-gray-500 dark:text-dark-400">
          {{ formatTicketTimestamp(message.created_at) }}
        </time>
      </header>

      <p class="mt-3 whitespace-pre-wrap break-words text-sm leading-6 text-gray-800 [overflow-wrap:anywhere] dark:text-gray-100">
        {{ message.content }}
      </p>

      <div
        v-if="message.attachments && message.attachments.length > 0"
        class="mt-3 flex flex-wrap gap-2"
      >
        <TicketAttachment
          v-for="attachment in message.attachments"
          :key="attachment.id"
          :ticket-id="ticketId"
          :attachment="attachment"
          :scope="scope"
        />
      </div>
    </article>
  </section>
</template>

<script setup lang="ts">
import type { TicketMessage, TicketSenderType } from '@/api/tickets'
import TicketAttachment from './TicketAttachment.vue'
import { formatTicketTimestamp, ticketSenderLabel } from '../viewModel'

const props = withDefaults(
  defineProps<{
    messages: TicketMessage[]
    ticketId: number
    scope: 'user' | 'admin'
    hasMore?: boolean
    before?: number
    loading?: boolean
  }>(),
  {
    hasMore: false,
    before: 0,
    loading: false
  }
)

const emit = defineEmits<{
  (event: 'load-older', beforeId: number): void
  (event: 'load-latest'): void
}>()

function senderLabel(message: TicketMessage): string {
  if (message.sender_type === 'note') {
    const name = message.sender_name || '管理员'
    return `${name} (#${message.sender_id}) · 内部备注`
  }
  if (props.scope === 'admin') {
    if (message.sender_name) return `${message.sender_name} (#${message.sender_id})`
    return `${ticketSenderLabel(message.sender_type)} #${message.sender_id}`
  }
  return message.sender_type === 'admin' ? '客服回复' : '我的回复'
}

function avatarText(message: TicketMessage): string {
  if (message.sender_type === 'note') return '备'
  if (message.sender_type === 'admin') return '客'
  return '我'
}

function messageClass(senderType: TicketSenderType): string {
  if (senderType === 'note') {
    return 'border-amber-200 bg-amber-50/80 dark:border-amber-900/70 dark:bg-amber-950/25'
  }
  if (senderType === 'admin') {
    return 'border-primary-100 bg-primary-50/50 dark:border-primary-900/50 dark:bg-primary-950/20'
  }
  return 'border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-900/50'
}

function avatarClass(senderType: TicketSenderType): string {
  if (senderType === 'note') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/50 dark:text-amber-300'
  if (senderType === 'admin') return 'bg-primary-100 text-primary-700 dark:bg-primary-900/50 dark:text-primary-300'
  return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-dark-200'
}
</script>
