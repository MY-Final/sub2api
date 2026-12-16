<template>
  <AppLayout>
    <TablePageLayout>
      <template #actions>
        <InviteCodeSummaryCards :summary="summary" :loading="loading" />
      </template>

      <template #filters>
        <div class="flex flex-wrap items-center gap-3">
          <div class="min-w-52 flex-1 sm:max-w-64">
            <input
              id="invite-code-filter-keyword"
              v-model="filters.keyword"
              type="text"
              class="input"
              :aria-label="t('admin.inviteCodes.filters.keywordPlaceholder')"
              :placeholder="t('admin.inviteCodes.filters.keywordPlaceholder')"
              @input="handleTextFilterInput"
            />
          </div>

          <Select
            v-model="filters.enabled"
            :options="enabledFilterOptions"
            class="w-36"
            id="invite-code-filter-enabled"
            :aria-label="t('admin.inviteCodes.filters.status')"
            @change="handleFilterChange"
          />

          <div class="min-w-40 flex-1 sm:max-w-52">
            <input
              id="invite-code-filter-campaign-tag"
              v-model="filters.campaign_tag"
              type="text"
              class="input"
              :aria-label="t('admin.inviteCodes.filters.campaignTag')"
              :placeholder="t('admin.inviteCodes.filters.campaignTagPlaceholder')"
              @input="handleTextFilterInput"
            />
          </div>

          <input
            id="invite-code-filter-start"
            v-model="filters.start_at"
            type="date"
            class="input w-40"
            :aria-label="t('admin.inviteCodes.filters.startDate')"
            :title="t('admin.inviteCodes.filters.startDate')"
            :max="filters.end_at || undefined"
            @change="handleFilterChange"
          />

          <input
            id="invite-code-filter-end"
            v-model="filters.end_at"
            type="date"
            class="input w-40"
            :aria-label="t('admin.inviteCodes.filters.endDate')"
            :title="t('admin.inviteCodes.filters.endDate')"
            :min="filters.start_at || undefined"
            @change="handleFilterChange"
          />

          <button
            v-if="hasActiveFilters"
            type="button"
            class="btn btn-ghost"
            @click="clearFilters"
          >
            {{ t('common.clear') }}
          </button>

          <div class="flex flex-1 flex-wrap items-center justify-end gap-2">
            <button
              type="button"
              class="btn btn-secondary"
              :disabled="loading"
              :title="t('common.refresh')"
              :aria-label="t('common.refresh')"
              @click="loadCodes"
            >
              <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
            </button>
            <button type="button" class="btn btn-primary" @click="openCreateDialog">
              <Icon name="plus" size="md" class="mr-1" />
              {{ t('admin.inviteCodes.actions.create') }}
            </button>
          </div>
        </div>
      </template>

      <template #table>
        <DataTable
          :columns="columns"
          :data="codes"
          :loading="loading"
          row-key="id"
          :actions-count="4"
        >
          <template #cell-code="{ value, row }">
            <div class="flex items-center gap-2">
              <code class="font-mono text-sm text-gray-900 dark:text-gray-100">{{ value }}</code>
              <button
                type="button"
                :class="[
                  'flex items-center transition-colors',
                  copiedCode === value
                    ? 'text-green-500'
                    : 'text-gray-400 hover:text-gray-600 dark:hover:text-gray-300'
                ]"
                :title="copiedCode === value ? t('common.copied') : t('common.copy')"
                :aria-label="t('admin.inviteCodes.actions.copyCode')"
                @click="copyCode(row.code)"
              >
                <Icon v-if="copiedCode !== value" name="copy" size="sm" :stroke-width="2" />
                <Icon v-else name="check" size="sm" :stroke-width="2" />
              </button>
            </div>
          </template>

          <template #cell-name="{ row }">
            <div class="min-w-0 max-w-64">
              <p class="truncate font-medium text-gray-900 dark:text-white">{{ row.name }}</p>
              <p
                v-if="row.remark"
                class="truncate text-xs text-gray-500 dark:text-dark-400"
                :title="row.remark"
              >
                {{ row.remark }}
              </p>
            </div>
          </template>

          <template #cell-campaign_tag="{ value }">
            <span v-if="value" class="badge badge-gray">{{ value }}</span>
            <span v-else class="text-gray-400 dark:text-dark-500">—</span>
          </template>

          <template #cell-usage="{ row }">
            <div class="text-sm">
              <p class="font-medium text-gray-900 dark:text-gray-100">
                {{ row.claimed_count }} /
                {{
                  row.unlimited || row.max_claims === 0
                    ? t('admin.inviteCodes.unlimited')
                    : row.max_claims
                }}
              </p>
              <p
                v-if="!row.unlimited && row.max_claims > 0"
                class="text-xs text-gray-500 dark:text-dark-400"
              >
                {{ t('admin.inviteCodes.table.remaining', { count: row.remaining_claims ?? 0 }) }}
              </p>
            </div>
          </template>

          <template #cell-rewards="{ row }">
            <div class="space-y-0.5 text-xs">
              <p>
                <span class="text-gray-500 dark:text-dark-400">
                  {{ t('admin.inviteCodes.table.inviteeReward') }}:
                </span>
                <span class="ml-1 font-medium text-gray-900 dark:text-gray-100">
                  {{ formatInviteCodeReward(row.invitee_bonus_reward) }}
                </span>
              </p>
              <p>
                <span class="text-gray-500 dark:text-dark-400">
                  {{ t('admin.inviteCodes.table.inviterReward') }}:
                </span>
                <span class="ml-1 font-medium text-gray-900 dark:text-gray-100">
                  {{ formatInviteCodeReward(row.inviter_bonus_reward) }}
                </span>
              </p>
            </div>
          </template>

          <template #cell-enabled="{ value }">
            <span :class="['badge', value ? 'badge-success' : 'badge-gray']">
              {{ value ? t('common.enabled') : t('common.disabled') }}
            </span>
          </template>

          <template #cell-timeRange="{ row }">
            <div class="space-y-0.5 text-xs text-gray-600 dark:text-gray-300">
              <p>
                <span class="text-gray-500 dark:text-dark-400">
                  {{ t('admin.inviteCodes.form.startsAt') }}:
                </span>
                <span class="ml-1">
                  {{
                    row.starts_at
                      ? formatDateTime(row.starts_at)
                      : t('admin.inviteCodes.time.immediate')
                  }}
                </span>
              </p>
              <p>
                <span class="text-gray-500 dark:text-dark-400">
                  {{ t('admin.inviteCodes.form.endsAt') }}:
                </span>
                <span class="ml-1">
                  {{
                    row.ends_at
                      ? formatDateTime(row.ends_at)
                      : t('admin.inviteCodes.time.neverEnds')
                  }}
                </span>
              </p>
            </div>
          </template>

          <template #cell-created_at="{ value }">
            <span class="text-sm text-gray-500 dark:text-dark-400">
              {{ formatDateTime(value) }}
            </span>
          </template>

          <template #cell-actions="{ row }">
            <div class="flex items-center space-x-1">
              <button
                type="button"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-blue-50 hover:text-blue-600 dark:hover:bg-blue-900/20 dark:hover:text-blue-400"
                :title="t('admin.inviteCodes.actions.viewClaims')"
                :aria-label="t('admin.inviteCodes.actions.viewClaims')"
                @click="openClaimsDialog(row)"
              >
                <Icon name="eye" size="sm" />
              </button>
              <button
                type="button"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-amber-50 hover:text-amber-600 disabled:cursor-not-allowed disabled:opacity-50 dark:hover:bg-amber-900/20 dark:hover:text-amber-400"
                :disabled="togglingId === row.id"
                :title="
                  row.enabled
                    ? t('admin.inviteCodes.actions.disable')
                    : t('admin.inviteCodes.actions.enable')
                "
                :aria-label="
                  row.enabled
                    ? t('admin.inviteCodes.actions.disable')
                    : t('admin.inviteCodes.actions.enable')
                "
                @click="toggleEnabled(row)"
              >
                <Icon :name="row.enabled ? 'ban' : 'play'" size="sm" />
              </button>
              <button
                type="button"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-600 dark:hover:text-gray-300"
                :title="t('common.edit')"
                :aria-label="t('common.edit')"
                @click="openEditDialog(row)"
              >
                <Icon name="edit" size="sm" />
              </button>
              <button
                type="button"
                class="flex flex-col items-center gap-0.5 rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/20 dark:hover:text-red-400"
                :title="t('common.delete')"
                :aria-label="t('common.delete')"
                @click="requestDelete(row)"
              >
                <Icon name="trash" size="sm" />
              </button>
            </div>
          </template>

          <template #empty>
            <EmptyState
              :title="t('admin.inviteCodes.empty.title')"
              :description="t('admin.inviteCodes.empty.description')"
              :action-text="t('admin.inviteCodes.actions.create')"
              @action="openCreateDialog"
            />
          </template>
        </DataTable>
      </template>

      <template #pagination>
        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:page-size="handlePageSizeChange"
        />
      </template>
    </TablePageLayout>

    <InviteCodeFormDialog
      :show="showFormDialog"
      :mode="formMode"
      :invite-code="editingCode"
      :submitting="saving"
      @close="closeFormDialog"
      @submit="handleFormSubmit"
    />

    <InviteCodeClaimsDialog
      :show="showClaimsDialog"
      :invite-code="claimsCode"
      @close="closeClaimsDialog"
    />

    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.inviteCodes.actions.delete')"
      :message="deleteConfirmMessage"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDelete"
      @cancel="closeDeleteDialog"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { inviteCodesAPI } from '@/api/admin/inviteCodes'
import { formatDateTime, getBrowserTimeZone } from '@/utils/format'
import type { Column } from '@/components/common/types'
import type {
  CreateInviteCodeRequest,
  InviteCode,
  InviteCodeListFilters,
  InviteCodeSummary,
  UpdateInviteCodeRequest
} from '@/types/inviteCode'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import InviteCodeSummaryCards from '@/features/invite-codes/components/InviteCodeSummaryCards.vue'
import InviteCodeFormDialog from '@/features/invite-codes/components/InviteCodeFormDialog.vue'
import InviteCodeClaimsDialog from '@/features/invite-codes/components/InviteCodeClaimsDialog.vue'
import {
  buildInviteCodeTogglePayload,
  formatInviteCodeReward,
  type InviteCodeFormPayload
} from '@/features/invite-codes/inviteCodeForm'
import { resolveAdminInviteCodeError } from '@/features/invite-codes/inviteCodeErrors'

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const codes = ref<InviteCode[]>([])
const loading = ref(false)
const summary = reactive<InviteCodeSummary>({
  total_codes: 0,
  enabled_count: 0,
  total_claimed: 0,
  unlimited_count: 0
})

const filters = reactive({
  keyword: '',
  enabled: '',
  campaign_tag: '',
  start_at: '',
  end_at: ''
})

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})

const enabledFilterOptions = computed(() => [
  { value: '', label: t('admin.inviteCodes.filters.allStatus') },
  { value: 'true', label: t('common.enabled') },
  { value: 'false', label: t('common.disabled') }
])

const columns = computed<Column[]>(() => [
  { key: 'code', label: t('admin.inviteCodes.table.code') },
  { key: 'name', label: t('admin.inviteCodes.table.name') },
  { key: 'campaign_tag', label: t('admin.inviteCodes.table.campaignTag') },
  { key: 'usage', label: t('admin.inviteCodes.table.usage') },
  { key: 'rewards', label: t('admin.inviteCodes.table.rewards') },
  { key: 'enabled', label: t('common.status') },
  { key: 'timeRange', label: t('admin.inviteCodes.table.timeRange') },
  { key: 'created_at', label: t('admin.inviteCodes.table.createdAt') },
  { key: 'actions', label: t('common.actions') }
])

const hasActiveFilters = computed(
  () =>
    Boolean(filters.keyword.trim()) ||
    Boolean(filters.campaign_tag.trim()) ||
    Boolean(filters.enabled) ||
    Boolean(filters.start_at) ||
    Boolean(filters.end_at)
)

const copiedCode = ref<string | null>(null)
let copiedCodeTimer: ReturnType<typeof setTimeout> | null = null

const showFormDialog = ref(false)
const formMode = ref<'create' | 'edit'>('create')
const editingCode = ref<InviteCode | null>(null)
const saving = ref(false)

const showClaimsDialog = ref(false)
const claimsCode = ref<InviteCode | null>(null)

const showDeleteDialog = ref(false)
const deletingCode = ref<InviteCode | null>(null)
const deleting = ref(false)
const togglingId = ref<number | null>(null)

const deleteConfirmMessage = computed(() => {
  if (!deletingCode.value) {
    return ''
  }
  if (deletingCode.value.claimed_count > 0) {
    return t('admin.inviteCodes.messages.deleteHasClaimsHint', {
      name: deletingCode.value.name || deletingCode.value.code
    })
  }
  return t('admin.inviteCodes.messages.deleteConfirm', {
    name: deletingCode.value.name || deletingCode.value.code
  })
})

let listAbortController: AbortController | null = null
let filterTimeout: ReturnType<typeof setTimeout> | null = null

function buildListFilters(): InviteCodeListFilters {
  return {
    keyword: filters.keyword.trim() || undefined,
    enabled: filters.enabled === '' ? undefined : filters.enabled === 'true',
    campaign_tag: filters.campaign_tag.trim() || undefined,
    start_at: filters.start_at || undefined,
    end_at: filters.end_at || undefined,
    timezone: getBrowserTimeZone()
  }
}

async function loadCodes(): Promise<void> {
  listAbortController?.abort()
  const controller = new AbortController()
  listAbortController = controller
  loading.value = true

  try {
    const response = await inviteCodesAPI.list(
      pagination.page,
      pagination.page_size,
      buildListFilters(),
      { signal: controller.signal }
    )
    if (controller.signal.aborted || listAbortController !== controller) {
      return
    }
    codes.value = response.items
    pagination.total = response.total
    pagination.pages = response.pages
    if (typeof response.page === 'number') {
      pagination.page = response.page
    }
    if (response.summary) {
      Object.assign(summary, response.summary)
    }
  } catch (error: unknown) {
    if (
      controller.signal.aborted ||
      listAbortController !== controller ||
      (error as { code?: string } | null)?.code === 'ERR_CANCELED'
    ) {
      return
    }
    appStore.showError(
      resolveAdminInviteCodeError(error, t, t('admin.inviteCodes.messages.loadFailed'))
    )
  } finally {
    if (listAbortController === controller) {
      loading.value = false
      listAbortController = null
    }
  }
}

function scheduleFilterReload(): void {
  if (filterTimeout) {
    clearTimeout(filterTimeout)
  }
  filterTimeout = setTimeout(() => {
    filterTimeout = null
    pagination.page = 1
    void loadCodes()
  }, 300)
}

function handleTextFilterInput(): void {
  scheduleFilterReload()
}

function handleFilterChange(): void {
  if (filterTimeout) {
    clearTimeout(filterTimeout)
    filterTimeout = null
  }
  pagination.page = 1
  void loadCodes()
}

function clearFilters(): void {
  if (filterTimeout) {
    clearTimeout(filterTimeout)
    filterTimeout = null
  }
  filters.keyword = ''
  filters.enabled = ''
  filters.campaign_tag = ''
  filters.start_at = ''
  filters.end_at = ''
  pagination.page = 1
  void loadCodes()
}

function handlePageChange(page: number): void {
  pagination.page = page
  void loadCodes()
}

function handlePageSizeChange(pageSize: number): void {
  pagination.page_size = pageSize
  pagination.page = 1
  void loadCodes()
}

async function copyCode(code: string): Promise<void> {
  const success = await copyToClipboard(code, t('admin.inviteCodes.messages.codeCopied'))
  if (!success) {
    return
  }
  copiedCode.value = code
  if (copiedCodeTimer) {
    clearTimeout(copiedCodeTimer)
  }
  copiedCodeTimer = setTimeout(() => {
    copiedCode.value = null
    copiedCodeTimer = null
  }, 2000)
}

function openCreateDialog(): void {
  formMode.value = 'create'
  editingCode.value = null
  showFormDialog.value = true
}

function openEditDialog(code: InviteCode): void {
  formMode.value = 'edit'
  editingCode.value = code
  showFormDialog.value = true
}

function closeFormDialog(): void {
  if (saving.value) {
    return
  }
  showFormDialog.value = false
  editingCode.value = null
}

async function handleFormSubmit(payload: InviteCodeFormPayload): Promise<void> {
  if (saving.value) {
    return
  }
  saving.value = true
  try {
    if (formMode.value === 'create') {
      await inviteCodesAPI.create(payload as CreateInviteCodeRequest)
      appStore.showSuccess(t('admin.inviteCodes.messages.created'))
    } else if (editingCode.value) {
      await inviteCodesAPI.update(editingCode.value.id, payload as UpdateInviteCodeRequest)
      appStore.showSuccess(t('admin.inviteCodes.messages.updated'))
    }
    showFormDialog.value = false
    editingCode.value = null
    await loadCodes()
  } catch (error: unknown) {
    appStore.showError(
      resolveAdminInviteCodeError(
        error,
        t,
        formMode.value === 'create'
          ? t('admin.inviteCodes.messages.createFailed')
          : t('admin.inviteCodes.messages.updateFailed')
      )
    )
  } finally {
    saving.value = false
  }
}

async function toggleEnabled(code: InviteCode): Promise<void> {
  if (togglingId.value !== null) {
    return
  }
  togglingId.value = code.id
  try {
    await inviteCodesAPI.update(
      code.id,
      buildInviteCodeTogglePayload(code, !code.enabled)
    )
    appStore.showSuccess(
      code.enabled
        ? t('admin.inviteCodes.messages.disabled')
        : t('admin.inviteCodes.messages.enabled')
    )
    await loadCodes()
  } catch (error: unknown) {
    appStore.showError(
      resolveAdminInviteCodeError(error, t, t('admin.inviteCodes.messages.toggleFailed'))
    )
  } finally {
    togglingId.value = null
  }
}

function openClaimsDialog(code: InviteCode): void {
  claimsCode.value = code
  showClaimsDialog.value = true
}

function closeClaimsDialog(): void {
  showClaimsDialog.value = false
  claimsCode.value = null
}

function requestDelete(code: InviteCode): void {
  deletingCode.value = code
  showDeleteDialog.value = true
}

function closeDeleteDialog(): void {
  if (deleting.value) {
    return
  }
  showDeleteDialog.value = false
  deletingCode.value = null
}

async function confirmDelete(): Promise<void> {
  if (!deletingCode.value || deleting.value) {
    return
  }
  deleting.value = true
  try {
    await inviteCodesAPI.delete(deletingCode.value.id)
    appStore.showSuccess(t('admin.inviteCodes.messages.deleted'))
    showDeleteDialog.value = false
    deletingCode.value = null
    await loadCodes()
  } catch (error: unknown) {
    appStore.showError(
      resolveAdminInviteCodeError(error, t, t('admin.inviteCodes.messages.deleteFailed'))
    )
    showDeleteDialog.value = false
    deletingCode.value = null
  } finally {
    deleting.value = false
  }
}

onMounted(() => {
  void loadCodes()
})

onUnmounted(() => {
  if (filterTimeout) {
    clearTimeout(filterTimeout)
  }
  if (copiedCodeTimer) {
    clearTimeout(copiedCodeTimer)
  }
  listAbortController?.abort()
})
</script>
