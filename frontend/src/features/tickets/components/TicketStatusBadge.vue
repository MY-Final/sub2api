<template>
  <span
    class="inline-flex shrink-0 items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium"
    :class="TICKET_STATUS_CLASSES[status]"
    data-testid="ticket-status-badge"
  >
    <span class="h-1.5 w-1.5 rounded-full bg-current opacity-80" aria-hidden="true"></span>
    {{ TICKET_STATUS_LABELS[status] }}
  </span>
</template>

<script setup lang="ts">
import type { TicketStatus } from '@/api/tickets'
import { TICKET_STATUS_CLASSES, TICKET_STATUS_LABELS } from '../constants'

defineProps<{
  status: TicketStatus
}>()
</script>
