<template>
  <div class="flex min-h-0 min-w-0 flex-col gap-4" data-testid="ticket-detail-panel">
    <header class="flex items-start gap-2">
      <button
        v-if="showBack"
        type="button"
        class="btn btn-ghost btn-icon shrink-0 lg:hidden"
        aria-label="返回工单列表"
        @click="emit('back')"
      >
        <Icon name="arrowLeft" size="md" />
      </button>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="min-w-0 break-words text-base font-semibold text-gray-950 [overflow-wrap:anywhere] dark:text-white">
            {{ ticket ? `#${ticket.id} · ${ticket.title}` : '工单详情' }}
          </h2>
          <TicketStatusBadge v-if="ticket" :status="ticket.status" />
        </div>
        <p v-if="ticket" class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          最后更新：{{ formatTicketTimestamp(ticket.updated_at) }}
        </p>
      </div>
      <button
        type="button"
        class="btn btn-secondary btn-sm shrink-0"
        :disabled="loading || refreshing || actionPending"
        data-testid="ticket-detail-refresh"
        @click="refreshPanel"
      >
        <Icon name="refresh" size="sm" :class="refreshing ? 'animate-spin' : ''" />
        刷新
      </button>
    </header>

    <div
      v-if="conflict"
      class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-900/70 dark:bg-amber-950/30 dark:text-amber-200"
      role="alert"
      data-testid="ticket-conflict-banner"
    >
      <span>工单已被其他操作更新，版本已变化，请刷新后重试。</span>
      <button type="button" class="btn btn-secondary btn-sm" @click="refreshPanel">
        刷新工单
      </button>
    </div>

    <div
      v-if="actionMessage"
      class="rounded-xl bg-emerald-50 px-4 py-2.5 text-sm text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-300"
      role="status"
    >
      {{ actionMessage }}
    </div>

    <div
      v-if="actionError"
      class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-red-50 px-4 py-2.5 text-sm text-red-700 dark:bg-red-950/30 dark:text-red-300"
      role="alert"
    >
      <span>{{ actionError }}</span>
      <button
        v-if="conflict"
        type="button"
        class="btn btn-secondary btn-sm"
        @click="refreshPanel"
      >
        刷新工单
      </button>
    </div>

    <div
      v-if="loading && !detail"
      class="flex min-h-56 items-center justify-center rounded-2xl border border-gray-200 text-sm text-gray-500 dark:border-dark-700 dark:text-dark-400"
      role="status"
    >
      正在加载工单…
    </div>

    <div
      v-else-if="loadError && !detail"
      class="rounded-2xl border border-red-200 bg-red-50 p-5 dark:border-red-900/70 dark:bg-red-950/30"
      role="alert"
    >
      <p class="text-sm text-red-700 dark:text-red-300">{{ loadError }}</p>
      <button type="button" class="btn btn-secondary btn-sm mt-3" @click="refreshPanel">
        重新加载
      </button>
    </div>

    <div
      v-else-if="detail && ticket"
      class="grid min-h-0 gap-4 xl:grid-cols-[minmax(0,1fr)_230px]"
    >
      <div class="min-w-0 space-y-4">
        <TicketMessageThread
          :messages="detail.messages"
          :ticket-id="ticket.id"
          :scope="scope"
          :has-more="detail.has_more"
          :before="before"
          :loading="loadingMessages"
          @load-older="loadOlder"
          @load-latest="loadLatest"
        />

        <TicketComposer
          v-if="showComposer"
          :ticket-id="ticket.id"
          :scope="scope"
          :actor-role="actorRole"
          :ticket-status="ticket.status"
          @sent="handleSent"
          @conflict="handleConflict"
        />
      </div>

      <aside
        class="min-w-0 space-y-4 rounded-2xl border border-gray-200 bg-gray-50/60 p-4 text-sm dark:border-dark-700 dark:bg-dark-900/40"
        aria-label="工单信息"
      >
        <dl class="space-y-3 break-words [overflow-wrap:anywhere]">
          <div>
            <dt class="text-xs text-gray-500 dark:text-dark-400">分类</dt>
            <dd class="mt-0.5 text-gray-800 dark:text-dark-100">
              {{ ticketCategoryLabel(ticket.category) }}
            </dd>
          </div>

          <template v-if="scope === 'admin'">
            <div>
              <dt class="text-xs text-gray-500 dark:text-dark-400">提交人</dt>
              <dd class="mt-0.5 text-gray-800 dark:text-dark-100">
                {{
                  detail.requester
                    ? `${detail.requester.username} (#${detail.requester.id})`
                    : `用户 #${ticket.user_id}`
                }}
              </dd>
            </div>
            <div v-if="detail.requester?.email">
              <dt class="text-xs text-gray-500 dark:text-dark-400">邮箱</dt>
              <dd class="mt-0.5 text-gray-800 dark:text-dark-100">
                {{ detail.requester.email }}
              </dd>
            </div>
          </template>

          <div>
            <dt class="text-xs text-gray-500 dark:text-dark-400">创建时间</dt>
            <dd class="mt-0.5 text-gray-800 dark:text-dark-100">
              {{ formatTicketTimestamp(ticket.created_at) }}
            </dd>
          </div>

          <div v-if="ticket.closed_at > 0">
            <dt class="text-xs text-gray-500 dark:text-dark-400">关闭时间</dt>
            <dd class="mt-0.5 text-gray-800 dark:text-dark-100">
              {{ formatTicketTimestamp(ticket.closed_at) }}
            </dd>
          </div>

          <div v-if="ticket.request_id">
            <dt class="text-xs text-gray-500 dark:text-dark-400">Request ID</dt>
            <dd class="mt-0.5 font-mono text-xs text-gray-800 dark:text-dark-100">
              {{ ticket.request_id }}
            </dd>
          </div>

          <div v-if="ticket.order_number">
            <dt class="text-xs text-gray-500 dark:text-dark-400">订单号</dt>
            <dd class="mt-0.5 font-mono text-xs text-gray-800 dark:text-dark-100">
              {{ ticket.order_number }}
            </dd>
          </div>

          <div v-if="ticket.model_name">
            <dt class="text-xs text-gray-500 dark:text-dark-400">模型</dt>
            <dd class="mt-0.5 text-gray-800 dark:text-dark-100">{{ ticket.model_name }}</dd>
          </div>

          <div v-if="ticket.occurred_at > 0">
            <dt class="text-xs text-gray-500 dark:text-dark-400">发生时间</dt>
            <dd class="mt-0.5 text-gray-800 dark:text-dark-100">
              {{ formatTicketTimestamp(ticket.occurred_at) }}
            </dd>
          </div>

          <div v-if="scope === 'admin'">
            <dt class="text-xs text-gray-500 dark:text-dark-400">当前处理人</dt>
            <dd class="mt-0.5 text-gray-800 dark:text-dark-100">
              {{ ticket.assignee_name || (ticket.assignee_id > 0 ? `#${ticket.assignee_id}` : '未分配') }}
            </dd>
          </div>
        </dl>

        <div
          v-if="canManageAdmin"
          class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-700"
          data-testid="ticket-admin-controls"
        >
          <div>
            <label class="input-label mb-1.5 block" for="ticket-status-select">工单状态</label>
            <select
              id="ticket-status-select"
              class="input"
              :value="ticket.status"
              :disabled="actionPending"
              @change="handleStatusChange"
            >
              <option v-for="status in TICKET_STATUS_VALUES" :key="status" :value="status">
                {{ TICKET_STATUS_LABELS[status] }}
              </option>
            </select>
          </div>

          <div>
            <label class="input-label mb-1.5 block" for="ticket-assignee-select">处理人</label>
            <select
              id="ticket-assignee-select"
              class="input"
              :value="ticket.assignee_id"
              :disabled="actionPending"
              @change="handleAssigneeChange"
            >
              <option :value="0">未分配</option>
              <option v-for="assignee in assigneeOptions" :key="assignee.id" :value="assignee.id">
                {{ assignee.username }} (#{{ assignee.id }})
              </option>
            </select>
          </div>
        </div>

        <div
          v-if="scope === 'user'"
          class="space-y-2 border-t border-gray-200 pt-4 dark:border-dark-700"
        >
          <button
            v-if="canUserCloseTicket(ticket)"
            type="button"
            class="btn btn-secondary w-full"
            :disabled="actionPending"
            data-testid="ticket-user-close"
            @click="showCloseConfirm = true"
          >
            关闭工单
          </button>
          <button
            v-if="canUserReopenTicket(ticket)"
            type="button"
            class="btn btn-secondary w-full"
            :disabled="actionPending"
            data-testid="ticket-user-reopen"
            @click="userReopenTicket"
          >
            重新打开工单
          </button>
          <p class="text-xs text-gray-500 dark:text-dark-400">
            关闭后仍可回复，回复或重新打开会将工单恢复为待处理。
          </p>
        </div>

        <div class="border-t border-gray-200 pt-4 dark:border-dark-700">
          <h3 class="text-sm font-medium text-gray-900 dark:text-white">处理记录</h3>
          <p v-if="detail.events.length === 0" class="mt-2 text-xs text-gray-500 dark:text-dark-400">
            暂无处理记录。
          </p>
          <ol v-else class="mt-3 space-y-3">
            <li
              v-for="event in detail.events"
              :key="event.id"
              class="border-l-2 border-gray-200 pl-3 text-xs dark:border-dark-600"
            >
              <p class="text-gray-700 dark:text-dark-200">
                {{ describeTicketEvent(event, assignees) }}
              </p>
              <time class="mt-0.5 block text-gray-400 dark:text-dark-500">
                {{ formatTicketTimestamp(event.created_at) }}
              </time>
            </li>
          </ol>
        </div>
      </aside>
    </div>

    <BaseDialog
      :show="showCloseConfirm"
      title="关闭工单"
      width="narrow"
      @close="showCloseConfirm = false"
    >
      <p class="text-sm text-gray-600 dark:text-dark-300">
        关闭后仍可回复或重新打开该工单，确认关闭吗？
      </p>
      <template #footer>
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="actionPending"
          @click="showCloseConfirm = false"
        >
          取消
        </button>
        <button
          type="button"
          class="btn btn-primary"
          :disabled="actionPending"
          data-testid="ticket-confirm-close"
          @click="closeTicket"
        >
          {{ actionPending ? '处理中…' : '确认关闭' }}
        </button>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import {
  adminTicketsAPI,
  userTicketsAPI,
  type Ticket,
  type TicketActorRole,
  type TicketAssignee,
  type TicketChangeInput,
  type TicketDetail,
  type TicketReplyResult,
  type TicketStatus
} from '@/api/tickets'
import TicketComposer from './TicketComposer.vue'
import TicketMessageThread from './TicketMessageThread.vue'
import TicketStatusBadge from './TicketStatusBadge.vue'
import {
  TICKET_STATUS_LABELS,
  TICKET_STATUS_VALUES
} from '../constants'
import {
  canUserCloseTicket,
  canUserReopenTicket,
  describeTicketEvent,
  formatTicketTimestamp,
  isTicketConflictError,
  ticketCategoryLabel,
  ticketErrorMessage
} from '../viewModel'

const props = withDefaults(
  defineProps<{
    ticketId: number
    scope: 'user' | 'admin'
    actorRole?: TicketActorRole
    assignees?: TicketAssignee[]
    showBack?: boolean
  }>(),
  {
    actorRole: 'user',
    assignees: () => [],
    showBack: false
  }
)

const emit = defineEmits<{
  (event: 'back'): void
  (event: 'changed'): void
}>()

const detail = ref<TicketDetail | null>(null)
const loading = ref(false)
const refreshing = ref(false)
const loadingMessages = ref(false)
const loadError = ref('')
const actionError = ref('')
const actionMessage = ref('')
const conflict = ref(false)
const actionPending = ref(false)
const before = ref(0)
const showCloseConfirm = ref(false)
const lastReadVersion = ref(0)
let requestSequence = 0

const ticket = computed(() => detail.value?.ticket ?? null)
const canManageAdmin = computed(
  () => props.scope === 'admin' && props.actorRole === 'admin'
)
const showComposer = computed(() => props.scope === 'user' || canManageAdmin.value)
const assigneeOptions = computed<TicketAssignee[]>(() => {
  const options = [...props.assignees]
  const current = ticket.value
  if (
    current &&
    current.assignee_id > 0 &&
    !options.some((item) => item.id === current.assignee_id)
  ) {
    options.push({
      id: current.assignee_id,
      username: current.assignee_name || `管理员 #${current.assignee_id}`
    })
  }
  return options
})

async function markReadIfNeeded(data: TicketDetail) {
  if (!data.ticket.unread || data.ticket.version <= lastReadVersion.value) return
  const version = data.ticket.version
  lastReadVersion.value = version
  try {
    if (props.scope === 'admin') {
      await adminTicketsAPI.markRead(props.ticketId, version)
    } else {
      await userTicketsAPI.markRead(props.ticketId, version)
    }
    if (detail.value?.ticket.version === version) {
      detail.value.ticket.unread = false
    }
    emit('changed')
  } catch {
    // 已读状态写入失败不影响详情阅读。
  }
}

async function loadDetail(
  beforeId: number,
  mode: 'initial' | 'refresh' | 'older'
): Promise<boolean> {
  const sequence = ++requestSequence
  if (mode === 'initial' && !detail.value) loading.value = true
  if (mode === 'refresh') refreshing.value = true
  if (mode === 'older') loadingMessages.value = true
  if (mode !== 'older') loadError.value = ''
  try {
    const result =
      props.scope === 'admin'
        ? await adminTicketsAPI.get(props.ticketId, beforeId)
        : await userTicketsAPI.get(props.ticketId, beforeId)
    if (sequence !== requestSequence) return false
    detail.value = result
    before.value = beforeId
    actionError.value = ''
    if (mode !== 'older' && beforeId === 0) void markReadIfNeeded(result)
    return true
  } catch (error) {
    if (sequence !== requestSequence) return false
    const message = ticketErrorMessage(error, '加载工单失败，请稍后重试。')
    if (!detail.value || mode === 'initial') {
      loadError.value = message
    } else {
      actionError.value = message
    }
    if (isTicketConflictError(error)) conflict.value = true
    return false
  } finally {
    if (sequence === requestSequence) {
      loading.value = false
      refreshing.value = false
      loadingMessages.value = false
    }
  }
}

async function refreshPanel() {
  conflict.value = false
  actionError.value = ''
  actionMessage.value = ''
  const ok = await loadDetail(before.value, 'refresh')
  if (ok) emit('changed')
}

async function loadOlder(beforeId: number) {
  actionError.value = ''
  await loadDetail(beforeId, 'older')
}

async function loadLatest() {
  conflict.value = false
  actionError.value = ''
  const ok = await loadDetail(0, 'refresh')
  if (ok) emit('changed')
}

async function applyTicketChange(
  input: Omit<TicketChangeInput, 'version'>,
  successMessage: string
) {
  if (!ticket.value || actionPending.value) return
  actionPending.value = true
  actionError.value = ''
  actionMessage.value = ''
  conflict.value = false
  try {
    const request: TicketChangeInput = {
      ...input,
      version: ticket.value.version
    }
    const updated: Ticket =
      props.scope === 'admin'
        ? await adminTicketsAPI.change(props.ticketId, request)
        : await userTicketsAPI.change(props.ticketId, request)
    if (detail.value) detail.value.ticket = updated
    actionMessage.value = successMessage
    emit('changed')
    await loadDetail(0, 'refresh')
  } catch (error) {
    actionError.value = ticketErrorMessage(error)
    if (isTicketConflictError(error)) {
      conflict.value = true
    }
  } finally {
    actionPending.value = false
  }
}

async function handleStatusChange(event: Event) {
  const select = event.target as HTMLSelectElement
  const nextStatus = select.value as TicketStatus
  const currentStatus = ticket.value?.status
  if (!currentStatus || nextStatus === currentStatus) return
  await applyTicketChange({ status: nextStatus }, '工单状态已更新。')
  if (ticket.value && ticket.value.status !== nextStatus) {
    select.value = ticket.value.status
  }
}

async function handleAssigneeChange(event: Event) {
  const select = event.target as HTMLSelectElement
  const nextAssignee = Number(select.value)
  const currentAssignee = ticket.value?.assignee_id
  if (!Number.isInteger(nextAssignee) || nextAssignee < 0) {
    select.value = String(currentAssignee ?? 0)
    return
  }
  if (currentAssignee === nextAssignee) return
  await applyTicketChange(
    { assignee_id: nextAssignee },
    nextAssignee > 0 ? '处理人已更新。' : '已清空处理人。'
  )
  if (ticket.value && ticket.value.assignee_id !== nextAssignee) {
    select.value = String(ticket.value.assignee_id)
  }
}

async function closeTicket() {
  showCloseConfirm.value = false
  await applyTicketChange({ status: 'closed' }, '工单已关闭。')
}

async function userReopenTicket() {
  await applyTicketChange({ status: 'pending' }, '工单已重新打开。')
}

async function handleSent(result: TicketReplyResult, mode: 'reply' | 'note') {
  conflict.value = false
  actionError.value = ''
  if (mode === 'note') {
    actionMessage.value = '内部备注已保存。'
  } else if (result.ticket_status === 'resolved') {
    actionMessage.value = '回复已发送，工单已标记为已解决。'
  } else {
    actionMessage.value = '回复已发送。'
  }
  emit('changed')
  await loadDetail(0, 'refresh')
}

function handleConflict() {
  conflict.value = true
  actionMessage.value = ''
}

watch(
  () => [props.ticketId, props.scope] as const,
  () => {
    detail.value = null
    before.value = 0
    lastReadVersion.value = 0
    conflict.value = false
    actionError.value = ''
    actionMessage.value = ''
    loadError.value = ''
    void loadDetail(0, 'initial')
  },
  { immediate: true }
)

onBeforeUnmount(() => {
  requestSequence += 1
})
</script>
