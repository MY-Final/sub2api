<template>
  <form
    v-if="canUseComposer"
    class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-700"
    data-testid="ticket-composer"
    @submit.prevent="handleSubmit(false)"
    @paste="handleFormPaste"
    @dragover.prevent
    @drop="handleFormDrop"
  >
    <div
      v-if="canUseAdminMode"
      class="flex flex-wrap items-center justify-between gap-2"
      role="group"
      aria-label="发送模式"
    >
      <div class="inline-flex rounded-xl bg-gray-100 p-1 dark:bg-dark-800">
        <button
          type="button"
          class="rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
          :class="effectiveMode === 'reply'
            ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
            : 'text-gray-500 hover:text-gray-700 dark:text-dark-300 dark:hover:text-white'"
          :aria-pressed="effectiveMode === 'reply'"
          :disabled="submitting"
          data-testid="composer-mode-reply"
          @click="mode = 'reply'"
        >
          回复用户
        </button>
        <button
          type="button"
          class="rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
          :class="effectiveMode === 'note'
            ? 'bg-amber-100 text-amber-800 shadow-sm dark:bg-amber-900/50 dark:text-amber-200'
            : 'text-gray-500 hover:text-gray-700 dark:text-dark-300 dark:hover:text-white'"
          :aria-pressed="effectiveMode === 'note'"
          :disabled="submitting"
          data-testid="composer-mode-note"
          @click="mode = 'note'"
        >
          内部备注
        </button>
      </div>
      <span class="text-xs text-gray-500 dark:text-dark-400">
        {{ effectiveMode === 'note' ? '仅管理员可见，不改变状态与版本' : '回复将发送给工单提交人' }}
      </span>
    </div>

    <div>
      <div class="mb-1.5 flex items-center justify-between gap-3">
        <label class="input-label" :for="textareaId">
          {{ effectiveMode === 'note' ? '备注内容' : '回复内容' }}
        </label>
        <span
          class="text-xs"
          :class="replyLength > TICKET_LIMITS.content
            ? 'text-red-600 dark:text-red-400'
            : 'text-gray-500 dark:text-dark-400'"
        >
          {{ replyLength }} / {{ TICKET_LIMITS.content }}
        </span>
      </div>
      <textarea
        :id="textareaId"
        v-model="content"
        class="input min-h-[110px] resize-y"
        :class="effectiveMode === 'note' ? 'border-amber-300 dark:border-amber-800' : ''"
        rows="4"
        :maxlength="TICKET_LIMITS.content"
        :placeholder="effectiveMode === 'note' ? '记录内部处理信息，用户端不可见…' : '输入回复内容…'"
        :disabled="submitting"
        aria-label="回复内容"
        data-testid="composer-textarea"
        @keydown.ctrl.enter.prevent="handleSubmit(false)"
        @keydown.meta.enter.prevent="handleSubmit(false)"
      ></textarea>
      <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400">
        {{ statusHint }}
      </p>
    </div>

    <ScreenshotInput
      :key="generation"
      ref="screenshotInputRef"
      v-model="screenshots"
      :input-id="`ticket-reply-screenshots-${ticketId}`"
      :disabled="submitting"
    />

    <p v-if="errorMessage" class="rounded-xl bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-950/30 dark:text-red-300" role="alert">
      {{ errorMessage }}
    </p>

    <div class="flex flex-wrap items-center justify-end gap-2">
      <button
        v-if="canUseAdminMode && effectiveMode === 'reply'"
        type="button"
        class="btn btn-secondary"
        :disabled="!canSubmit"
        data-testid="composer-resolve"
        @click="handleSubmit(true)"
      >
        回复并标记已解决
      </button>
      <button
        type="submit"
        class="btn btn-primary"
        :disabled="!canSubmit"
        data-testid="composer-submit"
      >
        {{ submitting ? '发送中…' : submitLabel }}
      </button>
    </div>
  </form>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  adminTicketsAPI,
  userTicketsAPI,
  type TicketActorRole,
  type TicketReplyInput,
  type TicketReplyResult,
  type TicketStatus
} from '@/api/tickets'
import ScreenshotInput from './ScreenshotInput.vue'
import { TICKET_LIMITS } from '../constants'
import {
  adminReplyStatusHint,
  isTicketConflictError,
  ticketErrorMessage,
  ticketTextLength,
  userReplyStatusHint,
  validateReplyDraft
} from '../viewModel'
import {
  createTicketRequestKey,
  extractClipboardImageFiles,
  extractDroppedFiles,
  type SelectedScreenshot
} from '../screenshotUtils'

const props = withDefaults(
  defineProps<{
    ticketId: number
    scope: 'user' | 'admin'
    ticketStatus: TicketStatus
    actorRole?: TicketActorRole
  }>(),
  {
    actorRole: 'user'
  }
)

const emit = defineEmits<{
  (event: 'sent', result: TicketReplyResult, mode: 'reply' | 'note'): void
  (event: 'conflict'): void
}>()

const textareaId = computed(() => `ticket-composer-${props.scope}-${props.ticketId}`)
const mode = ref<'reply' | 'note'>('reply')
const content = ref('')
const screenshots = ref<SelectedScreenshot[]>([])
const submitting = ref(false)
const errorMessage = ref('')
const generation = ref(0)
const screenshotInputRef = ref<{ addFiles: (files: File[]) => Promise<void> } | null>(null)
let attemptSignature = ''
let attemptKey = createTicketRequestKey()

const canUseAdminMode = computed(() => props.scope === 'admin' && props.actorRole === 'admin')
const canUseComposer = computed(() => props.scope === 'user' || canUseAdminMode.value)
const effectiveMode = computed<'reply' | 'note'>(() =>
  canUseAdminMode.value && mode.value === 'note' ? 'note' : 'reply'
)
const replyLength = computed(() => ticketTextLength(content.value.trim()))
const canSubmit = computed(
  () => !submitting.value && replyLength.value > 0 && replyLength.value <= TICKET_LIMITS.content
)
const submitLabel = computed(() => {
  if (effectiveMode.value === 'note') return '保存备注'
  return '发送回复'
})
const statusHint = computed(() => {
  if (effectiveMode.value === 'note') {
    return '内部备注仅调用备注接口，不改变工单状态与版本，用户端不可见。'
  }
  if (canUseAdminMode.value) {
    return adminReplyStatusHint(props.ticketStatus, false)
  }
  return userReplyStatusHint(props.ticketStatus)
})

function nextRequestKey(signature: string): string {
  if (signature !== attemptSignature) {
    attemptSignature = signature
    attemptKey = createTicketRequestKey()
  }
  return attemptKey
}

async function handleSubmit(resolve: boolean) {
  if (!canSubmit.value) return
  if (effectiveMode.value === 'note' && resolve) return
  const validationError = validateReplyDraft(content.value)
  if (validationError) {
    errorMessage.value = validationError
    return
  }
  const trimmed = content.value.trim()
  const uploads = screenshots.value.map(({ name, data }) => ({ name, data }))
  const shouldResolve = resolve && canUseAdminMode.value && effectiveMode.value === 'reply'
  const signature = JSON.stringify({
    ticketId: props.ticketId,
    scope: props.scope,
    mode: effectiveMode.value,
    content: trimmed,
    screenshots: screenshots.value.map((item) => item.id),
    resolve: shouldResolve
  })
  const requestKey = nextRequestKey(signature)
  const input: TicketReplyInput = {
    content: trimmed,
    request_key: requestKey,
    screenshots: uploads
  }
  if (shouldResolve) input.resolve = true

  submitting.value = true
  errorMessage.value = ''
  try {
    let result: TicketReplyResult
    if (effectiveMode.value === 'note') {
      result = await adminTicketsAPI.addNote(props.ticketId, input)
    } else if (props.scope === 'admin') {
      result = await adminTicketsAPI.reply(props.ticketId, input)
    } else {
      result = await userTicketsAPI.reply(props.ticketId, input)
    }
    const sentMode = effectiveMode.value
    content.value = ''
    screenshots.value = []
    mode.value = 'reply'
    attemptSignature = ''
    attemptKey = createTicketRequestKey()
    generation.value += 1
    emit('sent', result, sentMode)
  } catch (error) {
    errorMessage.value = ticketErrorMessage(error)
    if (isTicketConflictError(error)) emit('conflict')
  } finally {
    submitting.value = false
  }
}

function handleFormPaste(event: ClipboardEvent) {
  if (event.defaultPrevented) return
  const files = extractClipboardImageFiles(event)
  if (files.length === 0) return
  event.preventDefault()
  void screenshotInputRef.value?.addFiles(files)
}

function handleFormDrop(event: DragEvent) {
  if (event.defaultPrevented) return
  event.preventDefault()
  const files = extractDroppedFiles(event)
  if (files.length === 0) return
  void screenshotInputRef.value?.addFiles(files)
}
</script>
