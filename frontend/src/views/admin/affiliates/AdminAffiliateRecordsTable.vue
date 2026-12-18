<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="flex flex-wrap items-center gap-3">
          <div class="relative w-full md:w-80">
            <Icon name="search" size="md" class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
            <input v-model="filters.search" type="text" class="input pl-10" :placeholder="t('admin.affiliates.records.searchPlaceholder')" @input="debounceLoad" />
          </div>
          <input v-model="filters.start_at" type="date" class="input w-full sm:w-44" :title="t('admin.affiliates.records.startAt')" @change="reloadFromFirstPage" />
          <input v-model="filters.end_at" type="date" class="input w-full sm:w-44" :title="t('admin.affiliates.records.endAt')" @change="reloadFromFirstPage" />
          <select
            v-if="props.type === 'rebates'"
            v-model="filters.source_type"
            class="input w-full sm:w-40"
            :title="t('admin.affiliates.records.source')"
            @change="reloadFromFirstPage"
          >
            <option value="">{{ t('admin.affiliates.records.allSources') }}</option>
            <option value="topup">{{ t('admin.affiliates.sources.topup') }}</option>
            <option value="redeem">{{ t('admin.affiliates.sources.redeem') }}</option>
            <option value="admin_credit">{{ t('admin.affiliates.sources.admin_credit') }}</option>
            <option value="legacy">{{ t('admin.affiliates.sources.legacy') }}</option>
          </select>
          <select
            v-if="props.type === 'rebates'"
            v-model="filters.status"
            class="input w-full sm:w-36"
            :title="t('admin.affiliates.records.status')"
            @change="reloadFromFirstPage"
          >
            <option value="">{{ t('admin.affiliates.records.allStatuses') }}</option>
            <option value="frozen">{{ t('affiliate.stats.frozen') }}</option>
            <option value="thawed">{{ t('affiliate.stats.thawed') }}</option>
            <option value="partial">{{ t('affiliate.rebates.statuses.partial') }}</option>
            <option value="active">{{ t('admin.affiliates.records.statusActive') }}</option>
            <option value="reversed">{{ t('admin.affiliates.records.statusReversed') }}</option>
          </select>
          <button class="btn btn-secondary px-2 md:px-3" :disabled="loading" :title="t('common.refresh')" @click="loadRecords">
            <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
          </button>
          <button
            v-if="props.type === 'transfers'"
            type="button"
            class="btn btn-primary ml-auto"
            data-test="affiliate-withdraw-open"
            @click="withdrawDialog = true"
          >
            {{ t('admin.affiliates.withdraw.button') }}
          </button>
        </div>
      </template>

      <template #table>
        <DataTable
          :columns="columns"
          :data="records"
          :loading="loading"
          :server-side-sort="true"
          default-sort-key="created_at"
          default-sort-order="desc"
          :sort-storage-key="sortStorageKey"
          @sort="handleSort"
        >
          <template #cell-inviter="{ row }">
            <UserCell
              :id="row.inviter_id"
              :email="row.inviter_email"
              :username="row.inviter_username"
              :clickable="props.type !== 'transfers'"
              @open="openUserOverview"
            />
          </template>
          <template #cell-invitee="{ row }">
            <span v-if="row.invitee_id == null" class="text-sm text-gray-400 dark:text-dark-500">-</span>
            <UserCell
              v-else
              :id="row.invitee_id"
              :email="row.invitee_email"
              :username="row.invitee_username"
              :clickable="props.type !== 'transfers'"
              @open="openUserOverview"
            />
          </template>
          <template #cell-user="{ row }">
            <UserCell
              :id="row.user_id"
              :email="row.user_email"
              :username="row.username"
              :clickable="true"
              @open="openUserOverview"
            />
          </template>
          <template #cell-aff_code="{ row }">
            <span class="font-mono text-sm text-gray-700 dark:text-gray-300">{{ row.aff_code || '-' }}</span>
          </template>
          <template #cell-order="{ row }">
            <span v-if="row.order_id == null" class="text-sm text-gray-400 dark:text-dark-500">-</span>
            <div v-else class="space-y-0.5">
              <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.order_id }}</div>
              <div class="max-w-56 truncate text-sm text-gray-500 dark:text-dark-400">{{ row.out_trade_no }}</div>
            </div>
          </template>
          <template #cell-payment_type="{ row }">
            <template v-if="row.payment_type">{{ t('payment.methods.' + row.payment_type, row.payment_type) }}</template>
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>
          <template #cell-order_status="{ row }">
            <OrderStatusBadge v-if="row.order_status" :status="row.order_status" />
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>
          <template #cell-total_rebate="{ row }">
            <AmountText :value="row.total_rebate" />
          </template>
          <template #cell-order_amount="{ row }">
            <NullableAmountText :value="row.order_amount" />
          </template>
          <template #cell-pay_amount="{ row }">
            <span v-if="row.pay_amount == null" class="text-sm text-gray-400 dark:text-dark-500">-</span>
            <span v-else class="text-sm text-gray-900 dark:text-white">¥{{ formatAmount(row.pay_amount) }}</span>
          </template>
          <template #cell-rebate_amount="{ row }">
            <AmountText :value="row.rebate_amount" strong />
          </template>
          <template #cell-source_type="{ row }">
            <span class="badge whitespace-nowrap" :class="sourceBadgeClass(row.source_type)">
              {{ sourceLabel(row.source_type) }}
            </span>
          </template>
          <template #cell-base_amount="{ row }">
            <AmountText :value="row.base_amount" />
          </template>
          <template #cell-rate_percent="{ row }">
            <span class="text-sm text-gray-700 dark:text-gray-300">
              {{ row.source_type === 'legacy' ? '-' : formatPercent(row.rate_percent) }}
            </span>
          </template>
          <template #cell-reversed_amount="{ row }">
            <AmountText v-if="row.reversed_amount > 0" :value="row.reversed_amount" />
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>
          <template #cell-status="{ row }">
            <span class="badge whitespace-nowrap" :class="statusBadgeClass(row)">
              {{ statusLabel(row) }}
            </span>
            <AffiliateSettlement :record="row" />
          </template>
          <template #cell-actions="{ row }">
            <button
              v-if="canReverse(row)"
              type="button"
              class="btn btn-danger btn-sm whitespace-nowrap"
              @click="openReverse(row)"
            >
              {{ t('admin.affiliates.reverse.button') }}
            </button>
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>
          <template #cell-action="{ row }">
            <span :class="['badge whitespace-nowrap', row.action === 'withdraw' ? 'badge-warning' : 'badge-primary']">
              {{ outflowTypeLabel(row.action) }}
            </span>
          </template>
          <template #cell-amount="{ row }">
            <AmountText :value="row.amount" strong />
          </template>
          <template #cell-balance_after="{ row }">
            <NullableAmountText :value="row.balance_after" />
          </template>
          <template #cell-available_quota_after="{ row }">
            <NullableAmountText :value="row.available_quota_after" />
          </template>
          <template #cell-frozen_quota_after="{ row }">
            <NullableAmountText :value="row.frozen_quota_after" />
          </template>
          <template #cell-history_quota_after="{ row }">
            <NullableAmountText :value="row.history_quota_after" />
          </template>
          <template #cell-created_at="{ row }">
            <span class="text-sm text-gray-700 dark:text-gray-300">{{ formatDateTime(row.created_at) }}</span>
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
      </template>
    </TablePageLayout>

    <AffiliateOfflineWithdrawDialog
      v-if="props.type === 'transfers'"
      :show="withdrawDialog"
      @close="withdrawDialog = false"
      @success="handleWithdrawSuccess"
    />

    <BaseDialog
      :show="overviewDialog"
      :title="t('admin.affiliates.overview.title')"
      width="normal"
      @close="overviewDialog = false"
    >
      <div v-if="overviewLoading" class="flex justify-center py-8">
        <div class="h-6 w-6 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"></div>
      </div>
      <div v-else-if="selectedOverview" class="space-y-4">
        <div class="rounded-lg border border-gray-100 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-800">
          <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ selectedOverview.user_id }}</div>
          <div class="mt-1 text-sm font-medium text-gray-900 dark:text-white">{{ selectedOverview.email || '-' }}</div>
          <div class="mt-0.5 text-sm text-gray-500 dark:text-dark-400">{{ selectedOverview.username || '-' }}</div>
        </div>
        <div class="grid gap-3 sm:grid-cols-2">
          <OverviewStat :label="t('admin.affiliates.overview.affCode')" :value="selectedOverview.aff_code || '-'" mono />
          <OverviewStat :label="t('admin.affiliates.overview.rebateRate')" :value="formatPercent(selectedOverview.rebate_rate_percent)" />
          <OverviewStat :label="t('admin.affiliates.overview.invitedCount')" :value="String(selectedOverview.invited_count)" />
          <OverviewStat :label="t('admin.affiliates.overview.rebatedInviteeCount')" :value="String(selectedOverview.rebated_invitee_count)" />
          <OverviewStat :label="t('admin.affiliates.overview.availableQuota')" :value="'$' + formatAmount(selectedOverview.available_quota)" />
          <OverviewStat :label="t('admin.affiliates.overview.historyQuota')" :value="'$' + formatAmount(selectedOverview.history_quota)" />
        </div>
      </div>
    </BaseDialog>

    <BaseDialog
      :show="reverseDialog"
      :title="t('admin.affiliates.reverse.title')"
      width="normal"
      @close="closeReverse"
    >
      <div v-if="reverseTarget" class="space-y-4">
        <div class="rounded-lg border border-gray-100 bg-gray-50 p-4 dark:border-dark-700 dark:bg-dark-800">
          <div class="flex items-center gap-2">
            <span class="font-mono text-sm text-gray-900 dark:text-white">#{{ reverseTarget.rebate_id }}</span>
            <span class="badge" :class="sourceBadgeClass(reverseTarget.source_type)">{{ sourceLabel(reverseTarget.source_type) }}</span>
          </div>
          <div class="mt-1 text-sm text-gray-700 dark:text-gray-300">
            {{ reverseTarget.inviter_email || reverseTarget.inviter_username || `#${reverseTarget.inviter_id}` }}
            <span class="mx-1 text-gray-400">→</span>
            {{ reverseTarget.invitee_email || reverseTarget.invitee_username || (reverseTarget.invitee_id ? `#${reverseTarget.invitee_id}` : '-') }}
          </div>
        </div>

        <div class="grid gap-3 sm:grid-cols-3">
          <OverviewStat :label="t('admin.affiliates.reverse.rebateAmount')" :value="'$' + formatAmount(reverseTarget.rebate_amount)" />
          <OverviewStat :label="t('admin.affiliates.reverse.reversedAmount')" :value="'$' + formatAmount(reverseTarget.reversed_amount)" />
          <OverviewStat :label="t('admin.affiliates.reverse.pendingAmount')" :value="'$' + formatAmount(reverseTarget.rebate_amount - reverseTarget.reversed_amount)" />
        </div>

        <div v-if="reverseOverviewLoading" class="flex justify-center py-3">
          <div class="h-5 w-5 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"></div>
        </div>
        <div v-else-if="reverseOverview" class="grid gap-3 sm:grid-cols-2">
          <OverviewStat :label="t('admin.affiliates.reverse.currentAvailable')" :value="'$' + formatAmount(reverseOverview.available_quota)" />
          <OverviewStat :label="t('admin.affiliates.reverse.currentFrozen')" :value="'$' + formatAmount(reverseOverview.frozen_quota)" />
          <OverviewStat :label="t('admin.affiliates.reverse.currentBalance')" :value="'$' + formatAmount(reverseOverview.balance)" />
          <OverviewStat :label="t('admin.affiliates.reverse.currentDebt')" :value="'$' + formatAmount(reverseOverview.debt_quota)" />
        </div>

        <div v-if="reverseResult" class="rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm text-amber-800 dark:border-amber-900/40 dark:bg-amber-900/20 dark:text-amber-200">
          <p class="font-medium">
            {{ reverseResult.replayed ? t('admin.affiliates.reverse.replayed') : t('admin.affiliates.reverse.success') }}
          </p>
          <ul class="mt-2 space-y-1">
            <li>{{ t('admin.affiliates.reverse.deductedFrozen') }}: {{ formatCurrency(reverseResult.deducted_frozen) }}</li>
            <li>{{ t('admin.affiliates.reverse.deductedAvailable') }}: {{ formatCurrency(reverseResult.deducted_available) }}</li>
            <li>{{ t('admin.affiliates.reverse.deductedBalance') }}: {{ formatCurrency(reverseResult.deducted_balance) }}</li>
            <li>{{ t('admin.affiliates.reverse.addedDebt') }}: {{ formatCurrency(reverseResult.added_debt) }}</li>
          </ul>
        </div>

        <template v-else>
          <p class="text-sm text-amber-600 dark:text-amber-400">{{ t('admin.affiliates.reverse.hint') }}</p>
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('admin.affiliates.reverse.reason') }}</label>
            <textarea
              v-model="reverseReason"
              rows="3"
              class="input w-full"
              :placeholder="t('admin.affiliates.reverse.reasonPlaceholder')"
            ></textarea>
          </div>
          <div class="flex justify-end gap-2">
            <button type="button" class="btn btn-secondary" :disabled="reverseSubmitting" @click="closeReverse">
              {{ t('common.cancel') }}
            </button>
            <button
              type="button"
              class="btn btn-danger"
              :disabled="reverseSubmitting || !reverseReason.trim()"
              @click="submitReverse"
            >
              {{ reverseSubmitting ? t('admin.affiliates.reverse.submitting') : t('admin.affiliates.reverse.submit') }}
            </button>
          </div>
        </template>

        <div v-if="reverseResult" class="flex justify-end">
          <button type="button" class="btn btn-secondary" @click="closeReverse">{{ t('common.close') }}</button>
        </div>
      </div>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import AffiliateSettlement from '@/components/AffiliateSettlement.vue'
import { computed, defineComponent, h, onMounted, reactive, ref, type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import OrderStatusBadge from '@/components/payment/OrderStatusBadge.vue'
import AffiliateOfflineWithdrawDialog from './AffiliateOfflineWithdrawDialog.vue'
import type { Column } from '@/components/common/types'
import { useAppStore } from '@/stores/app'
import { affiliatesAPI, type AffiliateInviteRecord, type AffiliateRebateRecord, type AffiliateReverseResult, type AffiliateTransferRecord, type AffiliateUserOverview, type ListAffiliateRecordsParams } from '@/api/admin/affiliates'
import type { PaginatedResponse } from '@/types'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatCurrency, formatDateTime as formatDisplayDateTime } from '@/utils/format'

type RecordType = 'invites' | 'rebates' | 'transfers'
type AffiliateRecord = AffiliateInviteRecord | AffiliateRebateRecord | AffiliateTransferRecord

const props = defineProps<{
  type: RecordType
}>()

const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(false)
const records = ref<AffiliateRecord[]>([])
const filters = reactive({ search: '', start_at: '', end_at: '', source_type: '', status: '' })
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
const overviewDialog = ref(false)
const overviewLoading = ref(false)
const selectedOverview = ref<AffiliateUserOverview | null>(null)
const withdrawDialog = ref(false)
const reverseDialog = ref(false)
const reverseTarget = ref<AffiliateRebateRecord | null>(null)
const reverseReason = ref('')
const reverseSubmitting = ref(false)
const reverseResult = ref<AffiliateReverseResult | null>(null)
const reverseOverview = ref<AffiliateUserOverview | null>(null)
const reverseOverviewLoading = ref(false)
const reverseIdempotencyKey = ref('')
let debounceTimer: ReturnType<typeof setTimeout> | null = null

const columns = computed<Column[]>(() => {
  if (props.type === 'invites') {
    return [
      { key: 'inviter', label: t('admin.affiliates.records.inviter'), sortable: true },
      { key: 'invitee', label: t('admin.affiliates.records.invitee'), sortable: true },
      { key: 'aff_code', label: t('admin.affiliates.records.affCode'), sortable: true },
      { key: 'total_rebate', label: t('admin.affiliates.records.totalRebate'), sortable: true },
      { key: 'created_at', label: t('admin.affiliates.records.invitedAt'), sortable: true },
    ]
  }
  if (props.type === 'rebates') {
    return [
      { key: 'order', label: t('admin.affiliates.records.order'), sortable: true },
      { key: 'source_type', label: t('admin.affiliates.records.source'), sortable: true },
      { key: 'inviter', label: t('admin.affiliates.records.inviter'), sortable: true },
      { key: 'invitee', label: t('admin.affiliates.records.invitee'), sortable: true },
      { key: 'base_amount', label: t('admin.affiliates.records.baseAmount'), sortable: true },
      { key: 'rate_percent', label: t('admin.affiliates.records.ratePercent') },
      { key: 'rebate_amount', label: t('admin.affiliates.records.rebateAmount') },
      { key: 'reversed_amount', label: t('admin.affiliates.records.reversedAmount'), sortable: true },
      { key: 'status', label: t('admin.affiliates.records.status'), sortable: true },
      { key: 'created_at', label: t('admin.affiliates.records.rebatedAt'), sortable: true },
      { key: 'actions', label: t('admin.affiliates.records.actions') },
    ]
  }
  return [
    { key: 'user', label: t('admin.affiliates.records.user'), sortable: true },
    { key: 'action', label: t('admin.affiliates.records.outflowType'), sortable: true },
    { key: 'amount', label: t('admin.affiliates.records.transferAmount'), sortable: true },
    { key: 'balance_after', label: t('admin.affiliates.records.balanceAfter'), sortable: true },
    { key: 'available_quota_after', label: t('admin.affiliates.records.availableQuotaAfter'), sortable: true },
    { key: 'frozen_quota_after', label: t('admin.affiliates.records.frozenQuotaAfter'), sortable: true },
    { key: 'history_quota_after', label: t('admin.affiliates.records.historyQuotaAfter'), sortable: true },
    { key: 'created_at', label: t('admin.affiliates.records.transferredAt'), sortable: true },
  ]
})

const sortStorageKey = computed(() => `admin-affiliate-${props.type}-table-sort`)

function loadInitialSortState(): { sort_by: string; sort_order: 'asc' | 'desc' } {
  const fallback = { sort_by: 'created_at', sort_order: 'desc' as 'asc' | 'desc' }
  try {
    const raw = localStorage.getItem(sortStorageKey.value)
    if (!raw) return fallback
    const parsed = JSON.parse(raw) as { key?: string; order?: string }
    const key = typeof parsed.key === 'string' ? parsed.key : ''
    if (!columns.value.some((column) => column.key === key && column.sortable)) return fallback
    return {
      sort_by: key,
      sort_order: parsed.order === 'asc' ? 'asc' : 'desc',
    }
  } catch {
    return fallback
  }
}

const sortState = reactive(loadInitialSortState())

function userTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone
  } catch {
    return 'UTC'
  }
}

function buildParams(): ListAffiliateRecordsParams {
  return {
    page: pagination.page,
    page_size: pagination.page_size,
    search: filters.search.trim() || undefined,
    start_at: filters.start_at || undefined,
    end_at: filters.end_at || undefined,
    sort_by: sortState.sort_by,
    sort_order: sortState.sort_order,
    timezone: userTimezone(),
    source_type: filters.source_type || undefined,
    status: filters.status || undefined,
  }
}

async function fetchRecords(params: ListAffiliateRecordsParams): Promise<PaginatedResponse<AffiliateRecord>> {
  if (props.type === 'invites') {
    return affiliatesAPI.listInviteRecords(params)
  }
  if (props.type === 'rebates') {
    return affiliatesAPI.listRebateRecords(params)
  }
  return affiliatesAPI.listTransferRecords(params)
}

async function loadRecords() {
  loading.value = true
  try {
    const res = await fetchRecords(buildParams())
    records.value = res.items || []
    pagination.total = res.total || 0
  } catch (error) {
    appStore.showError(extractI18nErrorMessage(error, t, 'admin.affiliates.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

function debounceLoad() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => reloadFromFirstPage(), 300)
}

function reloadFromFirstPage() {
  pagination.page = 1
  void loadRecords()
}

function handlePageChange(page: number) {
  pagination.page = page
  void loadRecords()
}

function handlePageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  void loadRecords()
}

function handleSort(key: string, order: 'asc' | 'desc') {
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  void loadRecords()
}

function handleWithdrawSuccess() {
  withdrawDialog.value = false
  reloadFromFirstPage()
}

function sourceLabel(sourceType: string | null | undefined): string {
  switch (sourceType) {
    case 'topup':
      return t('admin.affiliates.sources.topup')
    case 'redeem':
      return t('admin.affiliates.sources.redeem')
    case 'admin_credit':
      return t('admin.affiliates.sources.admin_credit')
    default:
      return t('admin.affiliates.sources.legacy')
  }
}

function sourceBadgeClass(sourceType: string | null | undefined): string {
  switch (sourceType) {
    case 'topup':
      return 'badge-primary'
    case 'redeem':
      return 'badge-success'
    case 'admin_credit':
      return 'badge-warning'
    default:
      return 'badge-gray'
  }
}

function statusLabel(row: AffiliateRebateRecord): string {
  if (row.status === 'reversed') return t('admin.affiliates.records.statusReversed')
  if (row.reversed_amount > 0) return t('admin.affiliates.records.statusPartial')
  return t('admin.affiliates.records.statusActive')
}

function statusBadgeClass(row: AffiliateRebateRecord): string {
  if (row.status === 'reversed') return 'badge-gray'
  if (row.reversed_amount > 0) return 'badge-warning'
  return 'badge-primary'
}

function canReverse(row: AffiliateRebateRecord): boolean {
  return row.rebate_id != null && row.status !== 'reversed' && row.rebate_amount - row.reversed_amount > 0.000000001
}

function newIdempotencyKey(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2)}`
}

function closeReverse() {
  if (reverseSubmitting.value) return
  reverseDialog.value = false
  reverseTarget.value = null
  reverseReason.value = ''
  reverseResult.value = null
  reverseOverview.value = null
  reverseOverviewLoading.value = false
  reverseIdempotencyKey.value = ''
}

async function openReverse(row: AffiliateRebateRecord) {
  if (!canReverse(row)) return
  reverseTarget.value = row
  reverseReason.value = ''
  reverseResult.value = null
  reverseOverview.value = null
  reverseIdempotencyKey.value = newIdempotencyKey()
  reverseDialog.value = true
  reverseOverviewLoading.value = true
  try {
    reverseOverview.value = await affiliatesAPI.getUserOverview(row.inviter_id)
  } catch {
    reverseOverview.value = null
  } finally {
    reverseOverviewLoading.value = false
  }
}

async function submitReverse() {
  const target = reverseTarget.value
  const reason = reverseReason.value.trim()
  if (!target || target.rebate_id == null || !reason || reverseSubmitting.value) return
  reverseSubmitting.value = true
  try {
    reverseResult.value = await affiliatesAPI.reverseRebate(target.rebate_id, reason, reverseIdempotencyKey.value)
    appStore.showSuccess(
      reverseResult.value.replayed
        ? t('admin.affiliates.reverse.replayed')
        : t('admin.affiliates.reverse.success'),
    )
    reloadFromFirstPage()
  } catch (error) {
    appStore.showError(extractI18nErrorMessage(error, t, 'admin.affiliates.errors', t('common.error')))
  } finally {
    reverseSubmitting.value = false
  }
}

function outflowTypeLabel(action: string | null | undefined): string {
  return action === 'withdraw'
    ? t('admin.affiliates.outflowTypes.withdraw')
    : t('admin.affiliates.outflowTypes.transfer')
}

function formatAmount(value: number | null | undefined): string {
  return Number(value || 0).toFixed(2)
}

function formatPercent(value: number | null | undefined): string {
  const rounded = Math.round(Number(value || 0) * 100) / 100
  return `${Number.isInteger(rounded) ? rounded.toString() : rounded.toString()}%`
}

function formatDateTime(value: string | null | undefined): string {
  return value ? formatDisplayDateTime(value) : '-'
}

async function openUserOverview(userId: number) {
  if (!userId) return
  overviewDialog.value = true
  overviewLoading.value = true
  selectedOverview.value = null
  try {
    selectedOverview.value = await affiliatesAPI.getUserOverview(userId)
  } catch (error) {
    overviewDialog.value = false
    appStore.showError(extractI18nErrorMessage(error, t, 'admin.affiliates.errors', t('common.error')))
  } finally {
    overviewLoading.value = false
  }
}

const UserCell = defineComponent({
  props: {
    id: { type: Number, required: true },
    email: { type: String, default: '' },
    username: { type: String, default: '' },
    clickable: { type: Boolean, default: false },
  },
  emits: ['open'],
  setup(cellProps, { emit }) {
    return () => h('div', { class: 'space-y-0.5' }, [
      h('div', { class: 'font-mono text-sm text-gray-900 dark:text-white' }, `#${cellProps.id}`),
      h(cellProps.clickable ? 'button' : 'div', {
        class: cellProps.clickable
          ? 'max-w-56 truncate text-left text-sm font-medium text-primary-600 hover:text-primary-700 hover:underline dark:text-primary-400 dark:hover:text-primary-300'
          : 'max-w-56 truncate text-sm text-gray-700 dark:text-gray-300',
        type: cellProps.clickable ? 'button' : undefined,
        onClick: cellProps.clickable ? () => emit('open', cellProps.id) : undefined,
      }, cellProps.email || '-'),
      h('div', { class: 'max-w-56 truncate text-sm text-gray-500 dark:text-dark-400' }, cellProps.username || '-'),
    ])
  },
})

const AmountText = defineComponent({
  props: {
    value: { type: Number, default: 0 },
    strong: { type: Boolean, default: false },
  },
  setup(amountProps) {
    return () => h('span', {
      class: amountProps.strong
        ? 'text-sm font-semibold text-emerald-600 dark:text-emerald-400'
        : 'text-sm text-gray-900 dark:text-white',
    }, `$${formatAmount(amountProps.value)}`)
  },
})

const NullableAmountText = defineComponent({
  props: {
    value: { type: Number as PropType<number | null | undefined>, default: null },
  },
  setup(amountProps) {
    return () => {
      const value = amountProps.value
      if (value === null || value === undefined) {
        return h('span', { class: 'text-sm text-gray-400 dark:text-dark-500' }, '-')
      }
      return h(AmountText, { value })
    }
  },
})

const OverviewStat = defineComponent({
  props: {
    label: { type: String, required: true },
    value: { type: String, required: true },
    mono: { type: Boolean, default: false },
  },
  setup(statProps) {
    return () => h('div', { class: 'rounded-lg border border-gray-100 bg-white p-3 dark:border-dark-700 dark:bg-dark-900' }, [
      h('div', { class: 'text-sm text-gray-500 dark:text-dark-400' }, statProps.label),
      h('div', {
        class: statProps.mono
          ? 'mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white'
          : 'mt-1 text-base font-semibold text-gray-900 dark:text-white',
      }, statProps.value),
    ])
  },
})

onMounted(() => {
  void loadRecords()
})
</script>
