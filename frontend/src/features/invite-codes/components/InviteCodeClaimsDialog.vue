<template>
  <BaseDialog
    :show="show"
    :title="
      t('admin.inviteCodes.claims.title', {
        name: inviteCode?.name || inviteCode?.code || ''
      })
    "
    width="wide"
    @close="emit('close')"
  >
    <DataTable
      data-testid="invite-code-claims-dialog"
      :columns="columns"
      :data="claims"
      :loading="loading"
      row-key="id"
      :actions-count="0"
    >
      <template #cell-user="{ row }">
        <div>
          <p class="font-medium text-gray-900 dark:text-white">
            {{ row.username || t('admin.inviteCodes.claims.userPrefix', { id: row.user_id }) }}
          </p>
          <p class="text-xs text-gray-500 dark:text-dark-400">
            #{{ row.user_id }} · {{ row.email }}
          </p>
        </div>
      </template>

      <template #cell-inviter="{ row }">
        <div v-if="row.inviter_user_id">
          <p class="text-gray-800 dark:text-gray-200">
            {{
              row.inviter_username ||
              t('admin.inviteCodes.claims.inviterPrefix', { id: row.inviter_user_id })
            }}
          </p>
          <p class="text-xs text-gray-500 dark:text-dark-400">#{{ row.inviter_user_id }}</p>
        </div>
        <span v-else class="text-gray-400 dark:text-dark-500">
          {{ t('admin.inviteCodes.claims.noInviter') }}
        </span>
      </template>

      <template #cell-claimed_at="{ value }">
        <span class="text-sm text-gray-600 dark:text-gray-300">{{ formatDateTime(value) }}</span>
      </template>

      <template #cell-rewards="{ row }">
        <div class="space-y-0.5 text-sm">
          <p>
            <span class="text-gray-500 dark:text-dark-400">
              {{ t('admin.inviteCodes.form.inviteeReward') }}:
            </span>
            <span class="ml-1 font-medium text-gray-900 dark:text-gray-100">
              {{ formatInviteCodeReward(row.invitee_reward_amount) }}
            </span>
          </p>
          <p>
            <span class="text-gray-500 dark:text-dark-400">
              {{ t('admin.inviteCodes.form.inviterReward') }}:
            </span>
            <span class="ml-1 font-medium text-gray-900 dark:text-gray-100">
              {{ formatInviteCodeReward(row.inviter_reward_amount) }}
            </span>
          </p>
        </div>
      </template>

      <template #cell-reward_status="{ row }">
        <div class="space-y-1">
          <span
            :class="[
              'badge',
              row.reward_status === 'credited' ? 'badge-success' : 'badge-gray'
            ]"
          >
            {{
              row.reward_status === 'credited'
                ? t('admin.inviteCodes.claims.rewardStatus.credited')
                : t('admin.inviteCodes.claims.rewardStatus.noReward')
            }}
          </span>
          <p v-if="row.failure_reason" class="text-xs text-red-500">{{ row.failure_reason }}</p>
        </div>
      </template>

      <template #empty>
        <EmptyState
          :title="t('admin.inviteCodes.claims.empty')"
          :description="t('admin.inviteCodes.claims.emptyDescription')"
        />
      </template>
    </DataTable>

    <div v-if="total > 0" class="mt-4">
      <Pagination
        :page="page"
        :total="total"
        :page-size="pageSize"
        @update:page="handlePageChange"
        @update:page-size="handlePageSizeChange"
      />
    </div>

    <template #footer>
      <div class="flex justify-end">
        <button type="button" class="btn btn-secondary" @click="emit('close')">
          {{ t('common.close') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { inviteCodesAPI } from '@/api/admin/inviteCodes'
import { formatDateTime } from '@/utils/format'
import type { Column } from '@/components/common/types'
import type { InviteCode, InviteCodeClaim } from '@/types/inviteCode'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import { formatInviteCodeReward } from '../inviteCodeForm'
import { resolveAdminInviteCodeError } from '../inviteCodeErrors'

interface Props {
  show: boolean
  inviteCode: InviteCode | null
}

const props = defineProps<Props>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

const claims = ref<InviteCodeClaim[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(getPersistedPageSize())
const total = ref(0)

const paginationState = reactive({ requestId: 0 })
let abortController: AbortController | null = null

const columns = computed<Column[]>(() => [
  { key: 'user', label: t('admin.inviteCodes.claims.columns.user') },
  { key: 'inviter', label: t('admin.inviteCodes.claims.columns.inviter') },
  { key: 'claimed_at', label: t('admin.inviteCodes.claims.columns.claimedAt') },
  { key: 'rewards', label: t('admin.inviteCodes.claims.columns.rewards') },
  { key: 'reward_status', label: t('admin.inviteCodes.claims.columns.rewardStatus') }
])

async function loadClaims(): Promise<void> {
  if (!props.inviteCode) {
    return
  }
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  const requestId = ++paginationState.requestId
  loading.value = true
  try {
    const response = await inviteCodesAPI.listClaims(
      props.inviteCode.id,
      page.value,
      pageSize.value,
      { signal: controller.signal }
    )
    if (controller.signal.aborted || requestId !== paginationState.requestId) {
      return
    }
    claims.value = response.items
    total.value = response.total
  } catch (error: unknown) {
    if (
      controller.signal.aborted ||
      requestId !== paginationState.requestId ||
      (error as { code?: string } | null)?.code === 'ERR_CANCELED'
    ) {
      return
    }
    appStore.showError(
      resolveAdminInviteCodeError(
        error,
        t,
        t('admin.inviteCodes.messages.claimsLoadFailed')
      )
    )
  } finally {
    if (requestId === paginationState.requestId) {
      loading.value = false
    }
  }
}

function handlePageChange(nextPage: number): void {
  page.value = nextPage
  void loadClaims()
}

function handlePageSizeChange(nextPageSize: number): void {
  pageSize.value = nextPageSize
  page.value = 1
  void loadClaims()
}

function resetClaims(): void {
  abortController?.abort()
  abortController = null
  paginationState.requestId += 1
  loading.value = false
  claims.value = []
  total.value = 0
  page.value = 1
}

watch(
  [() => props.show, () => props.inviteCode?.id],
  ([show]) => {
    if (show) {
      page.value = 1
      void loadClaims()
    } else {
      resetClaims()
    }
  },
  { immediate: true }
)

onUnmounted(() => {
  abortController?.abort()
})
</script>
