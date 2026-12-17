<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="space-y-3">
          <div class="flex flex-wrap items-center gap-3">
            <div class="flex-1 sm:max-w-64">
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="t('admin.redeem.searchCodes')"
                class="input"
                @input="handleSearch"
              />
            </div>
            <Select
              v-model="filters.type"
              :options="filterTypeOptions"
              class="w-36"
              @change="handleFilterChange"
            />
            <Select
              v-model="filters.status"
              :options="filterStatusOptions"
              class="w-36"
              @change="handleFilterChange"
            />

            <div class="flex flex-1 flex-wrap items-center justify-end gap-2">
              <button
                type="button"
                class="btn btn-secondary"
                :disabled="loading"
                :title="t('common.refresh')"
                @click="reloadData"
              >
                <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
              </button>
              <button type="button" class="btn btn-secondary" @click="handleExportCodes">
                {{ t('admin.redeem.exportCsv') }}
              </button>
              <button
                type="button"
                class="btn btn-primary"
                data-test="generate-codes-open"
                @click="showGenerateDialog = true"
              >
                {{ t('admin.redeem.generateCodes') }}
              </button>
            </div>
          </div>

          <RedeemCodeStatsCards :stats="stats" :loading="statsLoading" />
        </div>
      </template>

      <template #table>
        <DataTable
          :columns="columns"
          :data="codes"
          :loading="loading"
          row-key="id"
          selectable
          :selected-keys="selectedIds"
          :selection-label="getRedeemCodeSelectionLabel"
          :server-side-sort="true"
          default-sort-key="id"
          default-sort-order="desc"
          @sort="handleSort"
          @update:selected-keys="handleSelectedKeysUpdate"
        >
          <template #cell-code="{ value }">
            <div class="flex items-center space-x-2">
              <code class="font-mono text-sm text-gray-900 dark:text-gray-100">{{ value }}</code>
              <button
                type="button"
                :class="[
                  'flex items-center transition-colors',
                  copiedCode === value
                    ? 'text-green-500'
                    : 'text-gray-400 hover:text-gray-600 dark:hover:text-gray-300'
                ]"
                :title="copiedCode === value ? t('admin.redeem.copied') : t('keys.copyToClipboard')"
                @click="copyToClipboard(value)"
              >
                <Icon v-if="copiedCode !== value" name="copy" size="sm" :stroke-width="2" />
                <svg v-else class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M5 13l4 4L19 7"
                  />
                </svg>
              </button>
            </div>
          </template>

          <template #cell-type="{ value }">
            <span
              :class="[
                'badge',
                value === 'balance'
                  ? 'badge-success'
                  : value === 'subscription'
                    ? 'badge-warning'
                    : 'badge-primary'
              ]"
            >
              {{ t('admin.redeem.types.' + value) }}
            </span>
          </template>

          <template #cell-value="{ value, row }">
            <span class="text-sm font-medium text-gray-900 dark:text-white">
              <template v-if="isBalanceType(row.type)">{{ formatBalanceAmount(value) }}</template>
              <template v-else-if="row.type === 'subscription'">
                {{ row.validity_days || 30 }} {{ t('admin.redeem.days') }}
                <span v-if="row.group" class="ml-1 text-xs text-gray-500 dark:text-gray-400"
                  >({{ row.group.name }})</span
                >
              </template>
              <template v-else>{{ value }}</template>
            </span>
            <BalanceBreakdown
              v-if="hasBalanceAllocation(row.type)"
              :paid="row.paid_amount"
              :bonus="row.bonus_amount"
              class="mt-1"
            />
          </template>

          <template #cell-status="{ value }">
            <span
              :class="[
                'badge',
                value === 'unused'
                  ? 'badge-success'
                  : value === 'used'
                    ? 'badge-gray'
                    : value === 'disabled'
                      ? 'badge-warning'
                      : 'badge-danger'
              ]"
            >
              {{ t('admin.redeem.status.' + value) }}
            </span>
          </template>

          <template #cell-notes="{ value }">
            <span
              v-if="value"
              class="block max-w-[220px] truncate text-sm text-gray-500 dark:text-dark-400"
              :title="value"
            >
              {{ value }}
            </span>
            <span v-else class="text-gray-400 dark:text-dark-500">-</span>
          </template>

          <template #cell-used_by="{ value, row }">
            <span class="text-sm text-gray-500 dark:text-dark-400">
              {{ row.user?.email || (value ? t('admin.redeem.userPrefix', { id: value }) : '-') }}
            </span>
          </template>

          <template #cell-used_at="{ value }">
            <span class="text-sm text-gray-500 dark:text-dark-400">{{
              value ? formatDateTime(value) : '-'
            }}</span>
          </template>

          <template #cell-expires_at="{ value, row }">
            <span
              :class="[
                'text-sm',
                row.status === 'expired'
                  ? 'text-red-600 dark:text-red-400'
                  : 'text-gray-500 dark:text-dark-400'
              ]"
            >
              {{ value ? formatDateTime(value) : t('admin.redeem.neverExpires') }}
            </span>
          </template>

          <template #cell-actions="{ row }">
            <div v-if="canEditCode(row) || canDeleteCode(row)" class="flex items-center gap-1">
              <button
                v-if="canEditCode(row)"
                type="button"
                data-test="edit-code"
                class="rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-700 dark:hover:text-gray-200"
                :title="t('admin.redeem.editCode')"
                :aria-label="t('admin.redeem.editCode')"
                @click="openEditDialog(row)"
              >
                <Icon name="edit" size="sm" />
              </button>
              <button
                v-if="canToggleCode(row)"
                type="button"
                data-test="toggle-code-status"
                class="rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-primary-50 hover:text-primary-600 disabled:cursor-not-allowed disabled:opacity-50 dark:hover:bg-primary-900/20 dark:hover:text-primary-300"
                :disabled="rowActionBusyId === row.id"
                :title="row.status === 'disabled' ? t('admin.redeem.enableCode') : t('admin.redeem.disableCode')"
                :aria-label="row.status === 'disabled' ? t('admin.redeem.enableCode') : t('admin.redeem.disableCode')"
                @click="handleToggleCodeStatus(row)"
              >
                <Icon :name="row.status === 'disabled' ? 'play' : 'ban'" size="sm" />
              </button>
              <button
                v-if="canDeleteCode(row)"
                type="button"
                data-test="delete-code"
                class="rounded-lg p-1.5 text-gray-500 transition-colors hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/20 dark:hover:text-red-400"
                :title="t('common.delete')"
                :aria-label="t('common.delete')"
                @click="handleDelete(row)"
              >
                <Icon name="trash" size="sm" />
              </button>
            </div>
            <span v-else class="text-gray-400 dark:text-dark-500">-</span>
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
          @update:pageSize="handlePageSizeChange"
        />

        <div v-if="filters.status === 'unused'" class="flex justify-end">
          <button type="button" class="btn btn-danger" @click="showDeleteUnusedDialog = true">
            {{ t('admin.redeem.deleteAllUnused') }}
          </button>
        </div>
      </template>
    </TablePageLayout>

    <BulkActionsBar
      :count="selectedCount"
      :label="t('admin.redeem.selectedUnit')"
      :clear-label="t('admin.redeem.clearSelection')"
      data-test="redeem-bulk-actions"
      @clear="clearSelectedCodes"
    >
      <button
        type="button"
        class="btn btn-secondary btn-sm"
        data-test="bulk-copy-codes"
        @click="copySelectedCodes"
      >
        <Icon name="copy" size="sm" class="mr-1.5" />
        {{ t('admin.redeem.copySelectedCodes') }}
      </button>
      <button
        type="button"
        class="btn btn-secondary btn-sm"
        data-test="batch-update-open"
        :disabled="batchUpdating || hasUsedSelection"
        :title="hasUsedSelection ? t('admin.redeem.usedSelectionBlocked') : undefined"
        @click="openBatchUpdateDialog"
      >
        <Icon name="edit" size="sm" class="mr-1.5" />
        {{ t('admin.redeem.batchUpdate') }}
      </button>
      <button
        type="button"
        class="btn btn-danger btn-sm"
        data-test="bulk-delete-codes"
        :disabled="batchDeleting || hasUsedSelection"
        :title="hasUsedSelection ? t('admin.redeem.usedSelectionBlocked') : undefined"
        @click="openBulkDeleteDialog"
      >
        <Icon name="trash" size="sm" class="mr-1.5" />
        {{ t('admin.redeem.bulkDelete') }}
      </button>
    </BulkActionsBar>

    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.redeem.deleteCode')"
      :message="t('admin.redeem.deleteCodeConfirm')"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDelete"
      @cancel="showDeleteDialog = false"
    />

    <ConfirmDialog
      :show="showDeleteUnusedDialog"
      :title="t('admin.redeem.deleteAllUnused')"
      :message="t('admin.redeem.deleteAllUnusedConfirm')"
      :confirm-text="t('admin.redeem.deleteAll')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDeleteUnused"
      @cancel="showDeleteUnusedDialog = false"
    />

    <ConfirmDialog
      :show="showBatchDeleteDialog"
      :title="t('admin.redeem.deleteSelectedTitle')"
      :message="t('admin.redeem.deleteSelectedConfirm', { count: batchDeleteIds.length })"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmBatchDelete"
      @cancel="showBatchDeleteDialog = false"
    />

    <BaseDialog
      :show="showGenerateDialog"
      :title="t('admin.redeem.generateCodesTitle')"
      width="normal"
      @close="closeGenerateDialog"
    >
      <form id="redeem-generate-form" class="space-y-4" @submit.prevent="handleGenerateCodes">
        <div>
          <label class="input-label">{{ t('admin.redeem.codeType') }}</label>
          <Select v-model="generateForm.type" :options="typeOptions" />
        </div>
        <div v-if="generateForm.type === 'balance'" class="space-y-2">
          <BalanceAmountInputs
            v-model:paid="generateForm.paid"
            v-model:bonus="generateForm.bonus"
            step="0.01"
          />
          <p class="text-sm text-gray-600 dark:text-gray-300">
            {{ t('admin.redeem.amount') }}: {{ formatBalanceAmount(codeAmount) }}
          </p>
        </div>
        <div v-else-if="generateForm.type === 'concurrency'">
          <label for="redeem-concurrency" class="input-label">
            {{ t('admin.redeem.columns.value') }}
          </label>
          <input
            id="redeem-concurrency"
            v-model.number="generateForm.value"
            type="number"
            step="1"
            min="1"
            required
            class="input"
          />
        </div>
        <div
          v-if="generateForm.type === 'invitation'"
          class="rounded-lg bg-blue-50 p-3 dark:bg-blue-900/20"
        >
          <p class="text-sm text-blue-700 dark:text-blue-300">
            {{ t('admin.redeem.invitationHint') }}
          </p>
        </div>
        <template v-if="generateForm.type === 'subscription'">
          <div>
            <label class="input-label">{{ t('admin.redeem.selectGroup') }}</label>
            <Select
              v-model="generateForm.group_id"
              :options="subscriptionGroupOptions"
              :placeholder="t('admin.redeem.selectGroupPlaceholder')"
            >
              <template #selected="{ option }">
                <GroupBadge
                  v-if="option"
                  :name="(option as unknown as GroupOption).label"
                  :platform="(option as unknown as GroupOption).platform"
                  :subscription-type="(option as unknown as GroupOption).subscriptionType"
                  :rate-multiplier="(option as unknown as GroupOption).rate"
                />
                <span v-else class="text-gray-400">{{
                  t('admin.redeem.selectGroupPlaceholder')
                }}</span>
              </template>
              <template #option="{ option, selected }">
                <GroupOptionItem
                  :name="(option as unknown as GroupOption).label"
                  :platform="(option as unknown as GroupOption).platform"
                  :subscription-type="(option as unknown as GroupOption).subscriptionType"
                  :rate-multiplier="(option as unknown as GroupOption).rate"
                  :description="(option as unknown as GroupOption).description"
                  :selected="selected"
                />
              </template>
            </Select>
          </div>
          <div>
            <label class="input-label">{{ t('admin.redeem.validityDays') }}</label>
            <input
              v-model.number="generateForm.validity_days"
              type="number"
              min="1"
              max="36500"
              required
              class="input"
            />
          </div>
        </template>
        <div>
          <label class="input-label">{{ t('admin.redeem.codeExpiry') }}</label>
          <div class="grid grid-cols-2 gap-2 sm:grid-cols-5">
            <button
              v-for="option in redeemCodeExpiryOptions"
              :key="option.value"
              type="button"
              :class="[
                'rounded-lg border px-3 py-2 text-sm transition-colors',
                generateForm.expiry_option === option.value
                  ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/20 dark:text-primary-300'
                  : 'border-gray-200 text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:text-gray-300 dark:hover:bg-dark-700'
              ]"
              @click="generateForm.expiry_option = option.value"
            >
              {{ option.label }}
            </button>
          </div>
          <input
            v-if="generateForm.expiry_option === 'custom'"
            v-model.number="generateForm.custom_expiry_days"
            type="number"
            min="1"
            max="3650"
            required
            class="input mt-2"
            :placeholder="t('admin.redeem.customExpiryDays')"
          />
        </div>
        <div>
          <label class="input-label">{{ t('admin.redeem.count') }}</label>
          <input
            v-model.number="generateForm.count"
            type="number"
            min="1"
            max="100"
            required
            class="input"
          />
        </div>
      </form>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="generating"
            @click="closeGenerateDialog"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="submit"
            form="redeem-generate-form"
            data-test="generate-codes-submit"
            :disabled="generating || (generateForm.type === 'balance' && !codeAmount)"
            class="btn btn-primary"
          >
            {{ generating ? t('admin.redeem.generating') : t('admin.redeem.generate') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showBatchUpdateDialog"
      :title="batchDialogTitle"
      width="normal"
      @close="closeBatchUpdateDialog"
    >
      <p class="mb-4 text-sm text-gray-500 dark:text-gray-400">
        {{ t('admin.redeem.selectedCount', { count: batchTargetIds.length }) }}
      </p>

      <form
        id="redeem-batch-update-form"
        data-test="batch-update-form"
        class="space-y-4"
        @submit.prevent="handleBatchUpdate"
      >
        <div class="space-y-2">
          <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
            <input
              data-test="batch-field-status"
              v-model="batchUpdateForm.update_status"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            {{ t('admin.redeem.batchFields.status') }}
          </label>
          <Select
            v-if="batchUpdateForm.update_status"
            v-model="batchUpdateForm.status"
            data-test="batch-status-select"
            :options="batchStatusOptions"
          />
        </div>

        <div class="space-y-2">
          <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
            <input
              v-model="batchUpdateForm.update_expires_at"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            {{ t('admin.redeem.batchFields.expiresAt') }}
          </label>
          <template v-if="batchUpdateForm.update_expires_at">
            <Select v-model="batchUpdateForm.expires_mode" :options="batchExpiryModeOptions" />
            <input
              v-if="batchUpdateForm.expires_mode === 'custom'"
              v-model="batchUpdateForm.expires_at_local"
              type="datetime-local"
              class="input"
            />
            <p v-if="batchUpdateForm.expires_mode === 'custom'" class="input-hint">
              {{ t('admin.redeem.localTimeZoneHint', { timezone: browserTimeZone }) }}
            </p>
          </template>
        </div>

        <div class="space-y-2">
          <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
            <input
              data-test="batch-field-notes"
              v-model="batchUpdateForm.update_notes"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            {{ t('admin.redeem.batchFields.notes') }}
          </label>
          <textarea
            v-if="batchUpdateForm.update_notes"
            data-test="batch-notes-input"
            v-model="batchUpdateForm.notes"
            rows="3"
            class="input"
            :placeholder="t('admin.redeem.batchNotesPlaceholder')"
          ></textarea>
        </div>

        <div class="space-y-2">
          <label class="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-300">
            <input
              v-model="batchUpdateForm.update_group_id"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            {{ t('admin.redeem.batchFields.group') }}
          </label>
          <Select
            v-if="batchUpdateForm.update_group_id"
            v-model="batchUpdateForm.group_id"
            :options="batchGroupOptions"
            :placeholder="t('admin.redeem.selectGroupPlaceholder')"
          />
        </div>
      </form>

      <template #footer>
        <div class="flex justify-end gap-3">
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="batchUpdating"
            @click="closeBatchUpdateDialog"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            data-test="batch-update-submit"
            type="submit"
            form="redeem-batch-update-form"
            :disabled="batchUpdating"
            class="btn btn-primary"
          >
            {{
              batchUpdating
                ? t('common.submitting')
                : batchDialogMode === 'single'
                  ? t('common.save')
                  : t('admin.redeem.batchUpdate')
            }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog
      :show="showResultDialog"
      :title="t('admin.redeem.generatedSuccessfully')"
      width="normal"
      @close="closeResultDialog"
    >
      <div class="space-y-4">
        <div class="flex items-start gap-3">
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-green-100 dark:bg-green-900/30"
          >
            <svg
              class="h-5 w-5 text-green-600 dark:text-green-400"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M5 13l4 4L19 7"
              />
            </svg>
          </div>
          <div class="min-w-0">
            <p class="text-sm text-gray-500 dark:text-gray-400">
              {{ t('admin.redeem.codesCreated', { count: generatedCodes.length }) }}
            </p>
            <BalanceBreakdown
              v-if="generatedCodes[0]?.type === 'balance'"
              :paid="generatedCodes[0].paid_amount"
              :bonus="generatedCodes[0].bonus_amount"
              class="mt-1"
            />
          </div>
        </div>

        <textarea
          readonly
          :value="generatedCodesText"
          :style="{ height: textareaHeight }"
          class="w-full resize-none rounded-lg border border-gray-200 bg-gray-50 p-3 font-mono text-sm text-gray-800 focus:outline-none dark:border-dark-600 dark:bg-dark-700 dark:text-gray-200"
        ></textarea>

        <div class="flex flex-wrap items-end gap-4">
          <label class="flex items-center gap-2 pb-2 text-sm text-gray-700 dark:text-gray-300">
            <input
              v-model="resultIncludeValue"
              type="checkbox"
              data-test="result-include-value"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            {{ t('admin.redeem.includeValueInDownload') }}
          </label>
          <div class="min-w-44 flex-1">
            <label class="input-label">{{ t('admin.redeem.downloadFormat') }}</label>
            <Select
              v-model="resultExportFormat"
              :options="resultExportFormatOptions"
              data-test="result-format-select"
            />
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex flex-wrap justify-end gap-2">
          <button
            type="button"
            :class="[
              'btn flex items-center gap-2 transition-all',
              copiedAll ? 'btn-success' : 'btn-secondary'
            ]"
            @click="copyGeneratedCodes"
          >
            <Icon v-if="!copiedAll" name="copy" size="sm" :stroke-width="2" />
            <svg v-else class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M5 13l4 4L19 7"
              />
            </svg>
            {{ copiedAll ? t('admin.redeem.copied') : t('admin.redeem.copyAll') }}
          </button>
          <button
            type="button"
            class="btn btn-primary flex items-center gap-2"
            @click="downloadGeneratedCodes"
          >
            <Icon name="download" size="sm" :stroke-width="2" />
            {{ t('admin.redeem.download') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { useTableSelection } from '@/composables/useTableSelection'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { adminAPI } from '@/api/admin'
import { PayloadBoundIdempotencyKey } from '@/api/idempotency'
import { extractApiErrorCode } from '@/utils/apiError'
import {
  formatDateTime,
  getBrowserTimeZone,
  parseDateTimeLocalInput
} from '@/utils/format'
import { balanceTotal, formatBalanceAmount, hasBalanceAllocation, isBalanceType } from '@/utils/balance'
import type {
  RedeemCode,
  RedeemCodeStats,
  RedeemCodeType,
  Group,
  GroupPlatform,
  SubscriptionType,
  BatchUpdateRedeemCodeFields
} from '@/types'
import type { Column } from '@/components/common/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import BalanceBreakdown from '@/components/common/BalanceBreakdown.vue'
import BalanceAmountInputs from '@/components/admin/BalanceAmountInputs.vue'
import RedeemCodeStatsCards from '@/components/admin/redeem/RedeemCodeStatsCards.vue'
import Pagination from '@/components/common/Pagination.vue'
import BulkActionsBar from '@/components/common/BulkActionsBar.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupOptionItem from '@/components/common/GroupOptionItem.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard: clipboardCopy } = useClipboard()
const browserTimeZone = getBrowserTimeZone()

interface GroupOption {
  value: number
  label: string
  description: string | null
  platform: GroupPlatform
  subscriptionType: SubscriptionType
  rate: number
}

const showGenerateDialog = ref(false)
const showResultDialog = ref(false)
const generatedCodes = ref<RedeemCode[]>([])
const subscriptionGroups = ref<Group[]>([])
const generateIdempotencyKey = new PayloadBoundIdempotencyKey()

const subscriptionGroupOptions = computed(() => {
  return subscriptionGroups.value
    .filter((group) => group.subscription_type === 'subscription')
    .map((group) => ({
      value: group.id,
      label: group.name,
      description: group.description,
      platform: group.platform,
      subscriptionType: group.subscription_type,
      rate: group.rate_multiplier
    }))
})

const batchGroupOptions = computed(() => [
  { value: null, label: t('admin.redeem.clearGroup') },
  ...subscriptionGroupOptions.value
])

const generatedCodesText = computed(() => generatedCodes.value.map((code) => code.code).join('\n'))

const textareaHeight = computed(() => {
  const lineCount = generatedCodes.value.length
  const lineHeight = 24
  const padding = 24
  const minHeight = 60
  const maxHeight = 240
  return `${Math.min(Math.max(lineCount * lineHeight + padding, minHeight), maxHeight)}px`
})

const copiedAll = ref(false)
const resultIncludeValue = ref(true)
const resultExportFormat = ref<'txt' | 'markdown'>('txt')

const resultExportFormatOptions = computed(() => [
  { value: 'txt', label: t('admin.redeem.exportFormats.txt') },
  { value: 'markdown', label: t('admin.redeem.exportFormats.markdown') }
])

const formatGeneratedValue = (code: RedeemCode) => {
  if (isBalanceType(code.type)) return formatBalanceAmount(code.value)
  if (code.type === 'subscription') {
    return `${code.validity_days || 30} ${t('admin.redeem.days')}`
  }
  return String(code.value)
}

const escapeMarkdownCell = (value: string) => value.replace(/[|\r\n]+/g, ' ')

const generatedDownloadContent = computed(() => {
  if (!resultIncludeValue.value) {
    return generatedCodesText.value ? `${generatedCodesText.value}\n` : ''
  }
  if (resultExportFormat.value === 'markdown') {
    const codeHeader = t('admin.redeem.columns.code')
    const valueHeader = t('admin.redeem.columns.value')
    const rows = generatedCodes.value.map(
      (code) =>
        `| ${escapeMarkdownCell(code.code)} | ${escapeMarkdownCell(formatGeneratedValue(code))} |`
    )
    return [`| ${codeHeader} | ${valueHeader} |`, '| --- | --- |', ...rows].join('\n') + '\n'
  }
  return (
    generatedCodes.value
      .map((code) => `${code.code}\t${formatGeneratedValue(code)}`)
      .join('\n') + '\n'
  )
})

const closeResultDialog = () => {
  showResultDialog.value = false
  generatedCodes.value = []
  copiedAll.value = false
  resultIncludeValue.value = true
  resultExportFormat.value = 'txt'
}

const copyGeneratedCodes = async () => {
  const success = await clipboardCopy(generatedCodesText.value, t('admin.redeem.copied'))
  if (success) {
    copiedAll.value = true
    setTimeout(() => {
      copiedAll.value = false
    }, 2000)
  }
}

const downloadGeneratedCodes = () => {
  const extension = resultExportFormat.value === 'markdown' ? 'md' : 'txt'
  const mimeType =
    resultExportFormat.value === 'markdown'
      ? 'text/markdown;charset=utf-8'
      : 'text/plain;charset=utf-8'
  const blob = new Blob([generatedDownloadContent.value], { type: mimeType })
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `redeem-codes-${new Date().toISOString().split('T')[0]}.${extension}`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)
}

const columns = computed<Column[]>(() => [
  { key: 'code', label: t('admin.redeem.columns.code') },
  { key: 'type', label: t('admin.redeem.columns.type'), sortable: true },
  { key: 'value', label: t('admin.redeem.columns.value'), sortable: true },
  { key: 'status', label: t('admin.redeem.columns.status'), sortable: true },
  { key: 'notes', label: t('admin.redeem.columns.notes') },
  { key: 'used_by', label: t('admin.redeem.columns.usedBy') },
  { key: 'used_at', label: t('admin.redeem.columns.usedAt'), sortable: true },
  { key: 'expires_at', label: t('admin.redeem.columns.expiresAt'), sortable: true },
  { key: 'actions', label: t('admin.redeem.columns.actions') }
])

const typeOptions = computed(() => [
  { value: 'balance', label: t('admin.redeem.balance') },
  { value: 'concurrency', label: t('admin.redeem.concurrency') },
  { value: 'subscription', label: t('admin.redeem.subscription') },
  { value: 'invitation', label: t('admin.redeem.invitation') }
])

const filterTypeOptions = computed(() => [
  { value: '', label: t('admin.redeem.allTypes') },
  { value: 'balance', label: t('admin.redeem.balance') },
  { value: 'concurrency', label: t('admin.redeem.concurrency') },
  { value: 'subscription', label: t('admin.redeem.subscription') },
  { value: 'invitation', label: t('admin.redeem.invitation') }
])

const filterStatusOptions = computed(() => [
  { value: '', label: t('admin.redeem.allStatus') },
  { value: 'unused', label: t('admin.redeem.unused') },
  { value: 'used', label: t('admin.redeem.used') },
  { value: 'expired', label: t('admin.redeem.status.expired') },
  { value: 'disabled', label: t('admin.redeem.status.disabled') }
])

const batchStatusOptions = computed(() => [
  { value: 'unused', label: t('admin.redeem.status.unused') },
  { value: 'disabled', label: t('admin.redeem.status.disabled') }
])

const batchExpiryModeOptions = computed(() => [
  { value: 'clear', label: t('admin.redeem.neverExpires') },
  { value: 'custom', label: t('admin.redeem.customExpiry') }
])

const codes = ref<RedeemCode[]>([])
const loading = ref(false)
const generating = ref(false)
const batchUpdating = ref(false)
const batchDeleting = ref(false)
const stats = ref<RedeemCodeStats | null>(null)
const statsLoading = ref(false)
const searchQuery = ref('')
const filters = reactive({
  type: '',
  status: ''
})
const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})
const sortState = reactive({
  sort_by: 'id',
  sort_order: 'desc' as 'asc' | 'desc'
})

let abortController: AbortController | null = null
let statsAbortController: AbortController | null = null
let copyResetTimer: ReturnType<typeof setTimeout> | null = null

const showDeleteDialog = ref(false)
const showDeleteUnusedDialog = ref(false)
const showBatchDeleteDialog = ref(false)
const showBatchUpdateDialog = ref(false)
const deletingCode = ref<RedeemCode | null>(null)
const batchDeleteIds = ref<number[]>([])
const batchTargetIds = ref<number[]>([])
const batchDialogMode = ref<'batch' | 'single'>('batch')
const copiedCode = ref<string | null>(null)
const rowActionBusyId = ref<number | null>(null)

const {
  selectedIds,
  selectedCount,
  setSelectedIds,
  clear: clearSelectedCodes,
  removeMany: removeSelectedIds
} = useTableSelection<RedeemCode>({
  rows: codes,
  getId: (code) => code.id
})

const selectedCodes = computed(() =>
  codes.value.filter((code) => selectedIds.value.includes(code.id))
)
const hasUsedSelection = computed(() =>
  selectedCodes.value.some((code) => code.status === 'used')
)

const handleSelectedKeysUpdate = (keys: Array<string | number>) => {
  const visibleIds = new Set(codes.value.map((code) => code.id))
  setSelectedIds(
    keys.filter((key): key is number => typeof key === 'number' && visibleIds.has(key))
  )
}

const getRedeemCodeSelectionLabel = (code: RedeemCode) =>
  t('admin.redeem.selectCode', { code: code.code })

const canEditCode = (code: RedeemCode) => code.status !== 'used'
const canDeleteCode = (code: RedeemCode) => code.status !== 'used'
const canToggleCode = (code: RedeemCode) => {
  if (code.status !== 'unused' && code.status !== 'disabled') return false
  if (!code.expires_at) return true
  return new Date(code.expires_at).getTime() > Date.now()
}

const batchDialogTitle = computed(() =>
  batchDialogMode.value === 'single'
    ? t('admin.redeem.editCode')
    : t('admin.redeem.batchUpdateTitle')
)

const batchUpdateForm = reactive({
  update_status: false,
  status: 'disabled' as 'unused' | 'disabled',
  update_expires_at: false,
  expires_mode: 'clear' as 'clear' | 'custom',
  expires_at_local: '',
  update_notes: false,
  notes: '',
  update_group_id: false,
  group_id: null as number | null
})

type RedeemCodeExpiryOption = 'never' | '1' | '3' | '7' | 'custom'

const redeemCodeExpiryOptions = computed<{ value: RedeemCodeExpiryOption; label: string }[]>(() => [
  { value: 'never', label: t('admin.redeem.neverExpires') },
  { value: '1', label: t('admin.redeem.expiryPresetDays', { days: 1 }) },
  { value: '3', label: t('admin.redeem.expiryPresetDays', { days: 3 }) },
  { value: '7', label: t('admin.redeem.expiryPresetDays', { days: 7 }) },
  { value: 'custom', label: t('admin.redeem.customExpiry') }
])

const generateForm = reactive({
  type: 'balance' as RedeemCodeType,
  paid: 10,
  bonus: 0,
  value: 10,
  count: 1,
  group_id: null as number | null,
  validity_days: 30,
  expiry_option: 'never' as RedeemCodeExpiryOption,
  custom_expiry_days: 7
})

watch(
  () => generateForm.type,
  (newType) => {
    if (newType === 'invitation') {
      generateForm.value = 0
    } else if (generateForm.value === 0) {
      generateForm.value = 10
    }
  }
)

const buildRedeemQueryFilters = () => ({
  type: (filters.type || undefined) as RedeemCodeType | undefined,
  status: (filters.status || undefined) as 'used' | 'expired' | 'unused' | 'disabled' | undefined,
  search: searchQuery.value || undefined,
  sort_by: sortState.sort_by,
  sort_order: sortState.sort_order
})

const buildRedeemStatsFilters = () => ({
  type: (filters.type || undefined) as RedeemCodeType | undefined,
  status: (filters.status || undefined) as 'used' | 'expired' | 'unused' | 'disabled' | undefined,
  search: searchQuery.value || undefined
})

const loadCodes = async () => {
  if (abortController) {
    abortController.abort()
  }
  const currentController = new AbortController()
  abortController = currentController
  loading.value = true
  try {
    const response = await adminAPI.redeem.list(
      pagination.page,
      pagination.page_size,
      buildRedeemQueryFilters(),
      { signal: currentController.signal }
    )
    if (currentController.signal.aborted) {
      return
    }
    codes.value = response.items
    pagination.total = response.total
    pagination.pages = response.pages
  } catch (error: any) {
    if (
      currentController.signal.aborted ||
      error?.name === 'AbortError' ||
      error?.code === 'ERR_CANCELED'
    ) {
      return
    }
    appStore.showError(t('admin.redeem.failedToLoad'))
    console.error('Error loading redeem codes:', error)
  } finally {
    if (abortController === currentController && !currentController.signal.aborted) {
      loading.value = false
      abortController = null
    }
  }
}

const loadStats = async () => {
  if (statsAbortController) {
    statsAbortController.abort()
  }
  const currentController = new AbortController()
  statsAbortController = currentController
  statsLoading.value = true
  try {
    const response = await adminAPI.redeem.getStats(buildRedeemStatsFilters(), {
      signal: currentController.signal
    })
    if (currentController.signal.aborted) {
      return
    }
    stats.value = response
  } catch (error: any) {
    if (
      currentController.signal.aborted ||
      error?.name === 'AbortError' ||
      error?.code === 'ERR_CANCELED'
    ) {
      return
    }
    stats.value = null
    console.error('Error loading redeem code stats:', error)
  } finally {
    if (statsAbortController === currentController && !currentController.signal.aborted) {
      statsLoading.value = false
      statsAbortController = null
    }
  }
}

const reloadData = () => {
  void loadCodes()
  void loadStats()
}

let searchTimeout: ReturnType<typeof setTimeout>
const handleSearch = () => {
  clearSelectedCodes()
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    pagination.page = 1
    reloadData()
  }, 300)
}

const handleFilterChange = () => {
  clearSelectedCodes()
  pagination.page = 1
  reloadData()
}

const handlePageChange = (page: number) => {
  clearSelectedCodes()
  pagination.page = page
  void loadCodes()
}

const handlePageSizeChange = (pageSize: number) => {
  clearSelectedCodes()
  pagination.page_size = pageSize
  pagination.page = 1
  void loadCodes()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  clearSelectedCodes()
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  void loadCodes()
}

const getRedeemCodeExpiresInDays = () => {
  if (generateForm.expiry_option === 'never') {
    return undefined
  }
  if (generateForm.expiry_option === 'custom') {
    if (
      !Number.isFinite(generateForm.custom_expiry_days) ||
      generateForm.custom_expiry_days < 1
    ) {
      return null
    }
    return Math.floor(generateForm.custom_expiry_days)
  }
  return Number(generateForm.expiry_option)
}

const toDatetimeLocalInputValue = (date: Date) => {
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(
    date.getHours()
  )}:${pad(date.getMinutes())}`
}

const resetBatchUpdateForm = () => {
  batchUpdateForm.update_status = false
  batchUpdateForm.status = 'disabled'
  batchUpdateForm.update_expires_at = false
  batchUpdateForm.expires_mode = 'clear'
  batchUpdateForm.expires_at_local = toDatetimeLocalInputValue(
    new Date(Date.now() + 24 * 60 * 60 * 1000)
  )
  batchUpdateForm.update_notes = false
  batchUpdateForm.notes = ''
  batchUpdateForm.update_group_id = false
  batchUpdateForm.group_id = null
}

const openBatchUpdateDialog = () => {
  if (selectedCount.value === 0) {
    appStore.showInfo(t('admin.redeem.selectCodesFirst'))
    return
  }
  if (hasUsedSelection.value) {
    appStore.showError(t('admin.redeem.usedSelectionBlocked'))
    return
  }
  batchDialogMode.value = 'batch'
  batchTargetIds.value = [...selectedIds.value]
  resetBatchUpdateForm()
  showBatchUpdateDialog.value = true
}

const openEditDialog = (code: RedeemCode) => {
  if (code.status === 'used') return
  batchDialogMode.value = 'single'
  batchTargetIds.value = [code.id]
  resetBatchUpdateForm()
  if (code.status === 'unused' || code.status === 'disabled') {
    batchUpdateForm.update_status = true
    batchUpdateForm.status = code.status
  }
  if (code.expires_at && new Date(code.expires_at).getTime() > Date.now()) {
    batchUpdateForm.update_expires_at = true
    batchUpdateForm.expires_mode = 'custom'
    batchUpdateForm.expires_at_local = toDatetimeLocalInputValue(new Date(code.expires_at))
  }
  batchUpdateForm.update_notes = true
  batchUpdateForm.notes = code.notes ?? ''
  if (code.type === 'subscription') {
    batchUpdateForm.update_group_id = true
    batchUpdateForm.group_id = code.group_id ?? null
  }
  showBatchUpdateDialog.value = true
}

const closeBatchUpdateDialog = () => {
  if (batchUpdating.value) return
  showBatchUpdateDialog.value = false
  batchTargetIds.value = []
}

const buildBatchUpdateFields = (): BatchUpdateRedeemCodeFields | null => {
  const fields: BatchUpdateRedeemCodeFields = {}

  if (batchUpdateForm.update_status) {
    fields.status = batchUpdateForm.status
  }
  if (batchUpdateForm.update_expires_at) {
    if (batchUpdateForm.expires_mode === 'clear') {
      fields.expires_at = null
    } else {
      const expiresAt = parseDateTimeLocalInput(batchUpdateForm.expires_at_local)
      if (expiresAt === null) {
        appStore.showError(t('admin.redeem.expiryDateRequired'))
        return null
      }
      fields.expires_at = new Date(expiresAt * 1000).toISOString()
    }
  }
  if (batchUpdateForm.update_notes) {
    fields.notes = batchUpdateForm.notes
  }
  if (batchUpdateForm.update_group_id) {
    fields.group_id = batchUpdateForm.group_id == null ? null : Number(batchUpdateForm.group_id)
  }

  return Object.keys(fields).length > 0 ? fields : null
}

const codeAmount = computed(() => balanceTotal(generateForm.paid, generateForm.bonus))

const closeGenerateDialog = () => {
  if (generating.value) return
  showGenerateDialog.value = false
}

const handleGenerateCodes = async () => {
  if (generating.value) return
  const isBalance = generateForm.type === 'balance'
  if (isBalance && !codeAmount.value) {
    appStore.showError(t('admin.users.amountRequired'))
    return
  }
  if (generateForm.type === 'subscription' && !generateForm.group_id) {
    appStore.showError(t('admin.redeem.groupRequired'))
    return
  }

  const expiresInDays = getRedeemCodeExpiresInDays()
  if (expiresInDays === null) {
    appStore.showError(t('admin.redeem.expiryDaysRequired'))
    return
  }

  const value = isBalance ? codeAmount.value : generateForm.value
  const idempotencyKey = generateIdempotencyKey.resolve({
    count: generateForm.count,
    type: generateForm.type,
    value,
    group_id: generateForm.type === 'subscription' ? generateForm.group_id : null,
    validity_days: generateForm.type === 'subscription' ? generateForm.validity_days : null,
    expires_in_days: expiresInDays,
    bonus_amount: isBalance ? generateForm.bonus : null
  })
  generating.value = true
  try {
    const result = await adminAPI.redeem.generate(
      generateForm.count,
      generateForm.type,
      value,
      generateForm.type === 'subscription' ? generateForm.group_id : undefined,
      generateForm.type === 'subscription' ? generateForm.validity_days : undefined,
      expiresInDays,
      isBalance ? generateForm.bonus : undefined,
      idempotencyKey
    )
    generateIdempotencyKey.reset()
    showGenerateDialog.value = false
    generatedCodes.value = result
    resultIncludeValue.value = true
    resultExportFormat.value = 'txt'
    showResultDialog.value = true
    generateForm.group_id = null
    generateForm.validity_days = 30
    generateForm.expiry_option = 'never'
    generateForm.custom_expiry_days = 7
    reloadData()
  } catch (error: any) {
    if (extractApiErrorCode(error) === 'IDEMPOTENCY_KEY_CONFLICT') {
      generateIdempotencyKey.reset()
    }
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToGenerate'))
    console.error('Error generating codes:', error)
  } finally {
    generating.value = false
  }
}

const copySelectedCodes = async () => {
  if (selectedCodes.value.length === 0) {
    appStore.showInfo(t('admin.redeem.selectCodesFirst'))
    return
  }
  const content = selectedCodes.value.map((code) => code.code).join('\n')
  await clipboardCopy(
    content,
    t('admin.redeem.selectedCodesCopied', { count: selectedCodes.value.length })
  )
}

const copyToClipboard = async (text: string) => {
  const success = await clipboardCopy(text, t('admin.redeem.copied'))
  if (success) {
    copiedCode.value = text
    if (copyResetTimer) {
      clearTimeout(copyResetTimer)
    }
    copyResetTimer = setTimeout(() => {
      copiedCode.value = null
      copyResetTimer = null
    }, 2000)
  }
}

const handleExportCodes = async () => {
  try {
    const blob = await adminAPI.redeem.exportCodes(buildRedeemQueryFilters())
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `redeem-codes-${new Date().toISOString().split('T')[0]}.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)

    appStore.showSuccess(t('admin.redeem.codesExported'))
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToExport'))
    console.error('Error exporting codes:', error)
  }
}

const handleDelete = (code: RedeemCode) => {
  if (code.status === 'used') return
  deletingCode.value = code
  showDeleteDialog.value = true
}

const confirmDelete = async () => {
  if (!deletingCode.value) return

  try {
    await adminAPI.redeem.delete(deletingCode.value.id)
    appStore.showSuccess(t('admin.redeem.codeDeleted'))
    showDeleteDialog.value = false
    deletingCode.value = null
    reloadData()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToDelete'))
    console.error('Error deleting code:', error)
  }
}

const openBulkDeleteDialog = () => {
  if (selectedCount.value === 0) {
    appStore.showInfo(t('admin.redeem.selectCodesFirst'))
    return
  }
  if (hasUsedSelection.value) {
    appStore.showError(t('admin.redeem.usedSelectionBlocked'))
    return
  }
  batchDeleteIds.value = [...selectedIds.value]
  showBatchDeleteDialog.value = true
}

const confirmBatchDelete = async () => {
  if (batchDeleteIds.value.length === 0) return
  const ids = [...batchDeleteIds.value]
  batchDeleting.value = true
  try {
    const result = await adminAPI.redeem.batchDelete(ids)
    appStore.showSuccess(t('admin.redeem.deleteSelectedSuccess', { count: result.deleted }))
    showBatchDeleteDialog.value = false
    batchDeleteIds.value = []
    removeSelectedIds(ids)
    reloadData()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToDeleteSelected'))
    console.error('Error batch deleting codes:', error)
  } finally {
    batchDeleting.value = false
  }
}

const confirmDeleteUnused = async () => {
  try {
    const unusedCodesResponse = await adminAPI.redeem.list(1, 1000, { status: 'unused' })
    const unusedCodeIds = unusedCodesResponse.items.map((code) => code.id)

    if (unusedCodeIds.length === 0) {
      appStore.showInfo(t('admin.redeem.noUnusedCodes'))
      showDeleteUnusedDialog.value = false
      return
    }

    const result = await adminAPI.redeem.batchDelete(unusedCodeIds)
    appStore.showSuccess(t('admin.redeem.codesDeleted', { count: result.deleted }))
    showDeleteUnusedDialog.value = false
    clearSelectedCodes()
    reloadData()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToDeleteUnused'))
    console.error('Error deleting unused codes:', error)
  }
}

const handleBatchUpdate = async () => {
  const ids = [...batchTargetIds.value]
  if (ids.length === 0) {
    appStore.showInfo(t('admin.redeem.selectCodesFirst'))
    return
  }

  const hasSelectedFields =
    batchUpdateForm.update_status ||
    batchUpdateForm.update_expires_at ||
    batchUpdateForm.update_notes ||
    batchUpdateForm.update_group_id
  if (!hasSelectedFields) {
    appStore.showError(t('admin.redeem.noBatchFieldsSelected'))
    return
  }

  const fields = buildBatchUpdateFields()
  if (!fields) {
    return
  }

  batchUpdating.value = true
  try {
    const result = await adminAPI.redeem.batchUpdate(ids, fields)
    appStore.showSuccess(t('admin.redeem.batchUpdateSuccess', { count: result.updated }))
    showBatchUpdateDialog.value = false
    batchTargetIds.value = []
    if (batchDialogMode.value === 'batch') {
      clearSelectedCodes()
    } else {
      removeSelectedIds(ids)
    }
    reloadData()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToBatchUpdate'))
    console.error('Error batch updating codes:', error)
  } finally {
    batchUpdating.value = false
  }
}

const handleToggleCodeStatus = async (code: RedeemCode) => {
  if (rowActionBusyId.value !== null) return
  const nextStatus = code.status === 'unused' ? 'disabled' : 'unused'
  rowActionBusyId.value = code.id
  try {
    await adminAPI.redeem.batchUpdate([code.id], { status: nextStatus })
    appStore.showSuccess(
      t(
        nextStatus === 'disabled'
          ? 'admin.redeem.codeDisabledSuccess'
          : 'admin.redeem.codeEnabledSuccess'
      )
    )
    removeSelectedIds([code.id])
    reloadData()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToUpdate'))
    console.error('Error updating redeem code status:', error)
  } finally {
    rowActionBusyId.value = null
  }
}

const loadSubscriptionGroups = async () => {
  try {
    const groups = await adminAPI.groups.getAll()
    subscriptionGroups.value = groups
  } catch (error) {
    console.error('Error loading subscription groups:', error)
  }
}

onMounted(() => {
  reloadData()
  void loadSubscriptionGroups()
})

onUnmounted(() => {
  clearTimeout(searchTimeout)
  if (copyResetTimer) {
    clearTimeout(copyResetTimer)
  }
  abortController?.abort()
  statsAbortController?.abort()
})
</script>
