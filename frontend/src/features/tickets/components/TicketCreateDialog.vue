<template>
  <BaseDialog
    :show="show"
    title="提交工单"
    width="wide"
    :close-on-click-outside="false"
    @close="requestClose"
  >
    <form
      :id="formId"
      class="space-y-4"
      data-testid="ticket-create-form"
      @submit.prevent="submit"
      @paste="handlePaste"
      @dragover.prevent
      @drop="handleDrop"
    >
      <div class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-900/70 dark:bg-amber-950/30 dark:text-amber-200">
        请勿填写密码、完整 API Key 或验证码，截图中的敏感信息请先遮挡。
      </div>

      <div>
        <label class="input-label mb-1.5 block" for="ticket-create-category">
          工单分类 <span class="text-red-500">*</span>
        </label>
        <select
          id="ticket-create-category"
          v-model="form.category"
          class="input"
          :disabled="submitting"
        >
          <option v-for="category in TICKET_CATEGORY_VALUES" :key="category" :value="category">
            {{ TICKET_CATEGORY_LABELS[category] }}
          </option>
        </select>
      </div>

      <div>
        <div class="mb-1.5 flex items-center justify-between gap-3">
          <label class="input-label" for="ticket-create-title">
            工单标题 <span class="text-red-500">*</span>
          </label>
          <span
            class="text-xs"
            :class="titleLength > TICKET_LIMITS.title
              ? 'text-red-600 dark:text-red-400'
              : 'text-gray-500 dark:text-dark-400'"
          >
            {{ titleLength }} / {{ TICKET_LIMITS.title }}
          </span>
        </div>
        <input
          id="ticket-create-title"
          v-model="form.title"
          class="input"
          type="text"
          :maxlength="TICKET_LIMITS.title"
          :disabled="submitting"
          placeholder="简要描述问题"
        />
      </div>

      <div>
        <div class="mb-1.5 flex items-center justify-between gap-3">
          <label class="input-label" for="ticket-create-content">
            问题描述 <span class="text-red-500">*</span>
          </label>
          <span
            class="text-xs"
            :class="contentLength > TICKET_LIMITS.content
              ? 'text-red-600 dark:text-red-400'
              : 'text-gray-500 dark:text-dark-400'"
          >
            {{ contentLength }} / {{ TICKET_LIMITS.content }}
          </span>
        </div>
        <textarea
          id="ticket-create-content"
          v-model="form.content"
          class="input min-h-[140px] resize-y"
          rows="6"
          :maxlength="TICKET_LIMITS.content"
          :disabled="submitting"
          placeholder="说明问题现象、复现步骤与期望结果"
        ></textarea>
      </div>

      <div v-if="form.category === 'api'" class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="input-label mb-1.5 block" for="ticket-create-request-id">Request ID</label>
          <input
            id="ticket-create-request-id"
            v-model="form.requestId"
            class="input"
            type="text"
            :maxlength="TICKET_LIMITS.relatedField"
            :disabled="submitting"
          />
        </div>
        <div>
          <label class="input-label mb-1.5 block" for="ticket-create-model">模型名称</label>
          <input
            id="ticket-create-model"
            v-model="form.modelName"
            class="input"
            type="text"
            :maxlength="TICKET_LIMITS.relatedField"
            :disabled="submitting"
          />
        </div>
      </div>

      <div v-if="form.category === 'payment'">
        <label class="input-label mb-1.5 block" for="ticket-create-order">订单号</label>
        <input
          id="ticket-create-order"
          v-model="form.orderNumber"
          class="input"
          type="text"
          :maxlength="TICKET_LIMITS.relatedField"
          :disabled="submitting"
        />
      </div>

      <div>
        <label class="input-label mb-1.5 block" for="ticket-create-occurred-at">发生时间</label>
        <input
          id="ticket-create-occurred-at"
          v-model="form.occurredAt"
          class="input"
          type="datetime-local"
          :disabled="submitting"
        />
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">可选，用于定位问题发生时间。</p>
      </div>

      <ScreenshotInput
        :key="screenshotGeneration"
        ref="screenshotInputRef"
        v-model="screenshots"
        input-id="ticket-create-screenshots"
        :disabled="submitting"
      />

      <p
        v-if="errorMessage"
        class="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700 dark:bg-red-950/30 dark:text-red-300"
        role="alert"
      >
        {{ errorMessage }}
      </p>
    </form>

    <template #footer>
      <button
        type="button"
        class="btn btn-secondary"
        :disabled="submitting"
        @click="requestClose"
      >
        取消
      </button>
      <button
        type="submit"
        :form="formId"
        class="btn btn-primary"
        :disabled="submitting"
        data-testid="ticket-create-submit"
      >
        {{ submitting ? '提交中…' : '提交工单' }}
      </button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import {
  userTicketsAPI,
  type TicketCategory,
  type TicketCreateInput
} from '@/api/tickets'
import ScreenshotInput from './ScreenshotInput.vue'
import {
  TICKET_CATEGORY_LABELS,
  TICKET_CATEGORY_VALUES,
  TICKET_LIMITS
} from '../constants'
import {
  ticketErrorMessage,
  ticketTextLength,
  validateTicketDraft
} from '../viewModel'
import {
  createTicketRequestKey,
  extractClipboardImageFiles,
  extractDroppedFiles,
  type SelectedScreenshot
} from '../screenshotUtils'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (event: 'close'): void
  (event: 'created', ticketId: number): void
}>()

const formId = 'ticket-create-form'
const form = reactive({
  title: '',
  category: 'api' as TicketCategory,
  content: '',
  requestId: '',
  orderNumber: '',
  modelName: '',
  occurredAt: ''
})
const screenshots = ref<SelectedScreenshot[]>([])
const submitting = ref(false)
const errorMessage = ref('')
const screenshotGeneration = ref(0)
const screenshotInputRef = ref<{ addFiles: (files: File[]) => Promise<void> } | null>(null)
let attemptSignature = ''
let attemptKey = createTicketRequestKey()

const titleLength = computed(() => ticketTextLength(form.title.trim()))
const contentLength = computed(() => ticketTextLength(form.content.trim()))

function resetForm() {
  form.title = ''
  form.category = 'api'
  form.content = ''
  form.requestId = ''
  form.orderNumber = ''
  form.modelName = ''
  form.occurredAt = ''
  screenshots.value = []
  errorMessage.value = ''
  attemptSignature = ''
  attemptKey = createTicketRequestKey()
  screenshotGeneration.value += 1
}

function requestClose() {
  if (submitting.value) return
  emit('close')
}

function parseOccurredAt(): { seconds: number; error: string } {
  const raw = form.occurredAt.trim()
  if (!raw) return { seconds: 0, error: '' }
  const timestamp = Date.parse(raw)
  if (!Number.isFinite(timestamp) || timestamp < 0) {
    return { seconds: 0, error: '发生时间格式无效。' }
  }
  return { seconds: Math.floor(timestamp / 1000), error: '' }
}

function validateRelatedFields(): string {
  const fields = [
    { label: 'Request ID', value: form.category === 'api' ? form.requestId : '' },
    { label: '模型名称', value: form.category === 'api' ? form.modelName : '' },
    { label: '订单号', value: form.category === 'payment' ? form.orderNumber : '' }
  ]
  for (const field of fields) {
    if (ticketTextLength(field.value.trim()) > TICKET_LIMITS.relatedField) {
      return `${field.label}不能超过 ${TICKET_LIMITS.relatedField} 个字符。`
    }
  }
  return ''
}

function nextRequestKey(signature: string): string {
  if (signature !== attemptSignature) {
    attemptSignature = signature
    attemptKey = createTicketRequestKey()
  }
  return attemptKey
}

async function submit() {
  if (submitting.value) return
  const draftError = validateTicketDraft({
    title: form.title,
    content: form.content,
    category: form.category
  })
  if (draftError) {
    errorMessage.value = draftError
    return
  }
  const relatedError = validateRelatedFields()
  if (relatedError) {
    errorMessage.value = relatedError
    return
  }
  const occurred = parseOccurredAt()
  if (occurred.error) {
    errorMessage.value = occurred.error
    return
  }

  const requestId = form.category === 'api' ? form.requestId.trim() : ''
  const modelName = form.category === 'api' ? form.modelName.trim() : ''
  const orderNumber = form.category === 'payment' ? form.orderNumber.trim() : ''
  const signature = JSON.stringify({
    title: form.title.trim(),
    category: form.category,
    content: form.content.trim(),
    requestId,
    orderNumber,
    modelName,
    occurredAt: occurred.seconds,
    screenshots: screenshots.value.map((item) => item.id)
  })
  const payload: TicketCreateInput = {
    title: form.title.trim(),
    category: form.category,
    content: form.content.trim(),
    request_id: requestId,
    order_number: orderNumber,
    model_name: modelName,
    occurred_at: occurred.seconds,
    request_key: nextRequestKey(signature),
    screenshots: screenshots.value.map(({ name, data }) => ({ name, data }))
  }

  submitting.value = true
  errorMessage.value = ''
  try {
    const result = await userTicketsAPI.create(payload)
    resetForm()
    emit('created', result.id)
  } catch (error) {
    errorMessage.value = ticketErrorMessage(error, '提交工单失败，请稍后重试。')
  } finally {
    submitting.value = false
  }
}

function handlePaste(event: ClipboardEvent) {
  if (event.defaultPrevented) return
  const files = extractClipboardImageFiles(event)
  if (files.length === 0) return
  event.preventDefault()
  void screenshotInputRef.value?.addFiles(files)
}

function handleDrop(event: DragEvent) {
  if (event.defaultPrevented) return
  event.preventDefault()
  const files = extractDroppedFiles(event)
  if (files.length === 0) return
  void screenshotInputRef.value?.addFiles(files)
}

watch(
  () => props.show,
  (visible) => {
    if (visible) resetForm()
  },
  { immediate: true }
)
</script>
