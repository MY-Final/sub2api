<template>
  <BaseDialog
    :show="show"
    title="归档清理"
    width="narrow"
    :close-on-click-outside="false"
    @close="requestClose"
  >
    <div class="space-y-4">
      <p class="text-sm leading-6 text-gray-600 dark:text-dark-300">
        永久删除关闭时间早于指定天数的已关闭工单，同时删除其消息与截图。每次最多清理 100 个工单，可重复执行。
      </p>

      <div>
        <label class="input-label mb-1.5 block" for="ticket-cleanup-days">关闭超过天数</label>
        <input
          id="ticket-cleanup-days"
          v-model.number="days"
          class="input"
          type="number"
          :min="TICKET_LIMITS.cleanupMinDays"
          :max="TICKET_LIMITS.cleanupMaxDays"
          step="1"
          :disabled="submitting"
          data-testid="cleanup-days"
        />
        <p
          v-if="!daysValid"
          class="mt-1.5 text-xs text-amber-700 dark:text-amber-300"
          role="status"
        >
          清理天数必须为 {{ TICKET_LIMITS.cleanupMinDays }} 到 {{ TICKET_LIMITS.cleanupMaxDays }} 之间的整数。
        </p>
        <p v-else class="mt-1.5 text-xs text-gray-500 dark:text-dark-400">
          仅已关闭且关闭时间早于 {{ numericDays }} 天前的工单会被删除。
        </p>
      </div>

      <div
        v-if="confirming"
        class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900/70 dark:bg-red-950/30 dark:text-red-300"
        role="alert"
      >
        确认永久清理关闭超过 {{ numericDays }} 天的工单？消息与截图将一并删除，且无法恢复。
      </div>

      <p
        v-if="errorMessage"
        class="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700 dark:bg-red-950/30 dark:text-red-300"
        role="alert"
      >
        {{ errorMessage }}
      </p>
      <p
        v-if="deletedCount !== null"
        class="rounded-xl bg-emerald-50 px-4 py-3 text-sm text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-300"
        role="status"
        data-testid="cleanup-result"
      >
        本次已永久删除 {{ deletedCount }} 个已关闭工单。
      </p>
    </div>

    <template #footer>
      <template v-if="confirming">
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="submitting"
          @click="confirming = false"
        >
          返回
        </button>
        <button
          type="button"
          class="btn btn-danger"
          :disabled="submitting || !daysValid"
          data-testid="cleanup-confirm"
          @click="confirmCleanup"
        >
          {{ submitting ? '清理中…' : '确认永久清理' }}
        </button>
      </template>
      <template v-else>
        <button
          type="button"
          class="btn btn-secondary"
          :disabled="submitting"
          @click="requestClose"
        >
          关闭
        </button>
        <button
          type="button"
          class="btn btn-danger"
          :disabled="submitting || !daysValid"
          data-testid="cleanup-start"
          @click="startConfirmation"
        >
          清理历史工单
        </button>
      </template>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { adminTicketsAPI } from '@/api/tickets'
import { TICKET_LIMITS } from '../constants'
import { ticketErrorMessage } from '../viewModel'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (event: 'close'): void
  (event: 'cleaned', deleted: number): void
}>()

const days = ref<number | string>(180)
const confirming = ref(false)
const submitting = ref(false)
const errorMessage = ref('')
const deletedCount = ref<number | null>(null)

const numericDays = computed(() => Number(days.value))
const daysValid = computed(
  () =>
    Number.isInteger(numericDays.value) &&
    numericDays.value >= TICKET_LIMITS.cleanupMinDays &&
    numericDays.value <= TICKET_LIMITS.cleanupMaxDays
)

function startConfirmation() {
  if (!daysValid.value) return
  errorMessage.value = ''
  deletedCount.value = null
  confirming.value = true
}

async function confirmCleanup() {
  if (!daysValid.value || submitting.value) return
  submitting.value = true
  errorMessage.value = ''
  try {
    const result = await adminTicketsAPI.cleanup(numericDays.value)
    deletedCount.value = result.deleted
    confirming.value = false
    emit('cleaned', result.deleted)
  } catch (error) {
    errorMessage.value = ticketErrorMessage(error, '归档清理失败，请稍后重试。')
  } finally {
    submitting.value = false
  }
}

function requestClose() {
  if (submitting.value) return
  confirming.value = false
  emit('close')
}

watch(
  () => props.show,
  (visible) => {
    if (visible) {
      confirming.value = false
      errorMessage.value = ''
      deletedCount.value = null
    }
  }
)
</script>
