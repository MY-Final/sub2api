<template>
  <div class="mx-auto w-full max-w-[1600px] space-y-4 pb-8" data-testid="ticket-inbox">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="text-xs font-semibold uppercase tracking-[0.16em] text-primary-600 dark:text-primary-400">
          工单管理
        </p>
        <h1 class="mt-1 text-2xl font-semibold tracking-tight text-gray-950 dark:text-white">
          工单收件箱
        </h1>
        <p class="mt-2 max-w-3xl text-sm text-gray-500 dark:text-dark-300">
          查看用户工单、分配处理人、回复用户或记录仅管理员可见的内部备注。
        </p>
      </div>
      <div v-if="canManage" class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="loadingList || loadingStats"
          data-testid="ticket-inbox-refresh"
          @click="refreshAll"
        >
          <Icon name="refresh" size="sm" :class="loadingList || loadingStats ? 'animate-spin' : ''" />
          刷新
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          data-testid="ticket-open-storage"
          @click="storageOpen = true"
        >
          <Icon name="database" size="sm" />
          存储设置
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          data-testid="ticket-open-cleanup"
          @click="cleanupOpen = true"
        >
          <Icon name="trash" size="sm" />
          归档清理
        </button>
      </div>
    </header>

    <div
      v-if="!canManage"
      class="card p-8 text-center"
      role="alert"
      data-testid="ticket-admin-required"
    >
      <div class="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-gray-100 text-gray-500 dark:bg-dark-800 dark:text-dark-300">
        <Icon name="lock" size="lg" />
      </div>
      <h2 class="mt-4 text-base font-semibold text-gray-900 dark:text-white">需要管理员权限</h2>
      <p class="mt-2 text-sm text-gray-500 dark:text-dark-400">
        工单管理仅对管理员角色开放，权限由服务端校验。
      </p>
    </div>

    <template v-else>
      <p
        v-if="notice"
        class="rounded-xl bg-emerald-50 px-4 py-3 text-sm text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-300"
        role="status"
      >
        {{ notice }}
      </p>
      <p
        v-if="assigneesError"
        class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-amber-50 px-4 py-2.5 text-sm text-amber-800 dark:bg-amber-950/30 dark:text-amber-200"
        role="status"
      >
        <span>{{ assigneesError }}</span>
        <button type="button" class="btn btn-secondary btn-sm" @click="loadAssignees">重试</button>
      </p>

      <div class="card flex min-h-[640px] overflow-hidden lg:grid lg:h-[calc(100vh-250px)] lg:max-h-[920px] lg:grid-cols-[200px_minmax(280px,0.9fr)_minmax(0,1.45fr)]">
        <aside
          class="min-w-0 flex-col border-b border-gray-200 bg-gray-50/60 p-3 dark:border-dark-700 dark:bg-dark-900/30 lg:flex lg:border-b-0 lg:border-r"
          :class="selectedId !== null ? 'hidden lg:flex' : 'flex'"
          aria-label="工单状态文件夹"
        >
          <div class="flex items-center justify-between px-2 pb-2">
            <h2 class="text-xs font-semibold uppercase tracking-wide text-gray-500 dark:text-dark-400">
              状态
            </h2>
            <span class="text-xs text-gray-400 dark:text-dark-500">共 {{ stats.all }} 条</span>
          </div>

          <p
            v-if="statsError"
            class="mb-2 rounded-lg bg-red-50 px-2.5 py-2 text-xs text-red-700 dark:bg-red-950/30 dark:text-red-300"
            role="alert"
          >
            {{ statsError }}
            <button type="button" class="ml-1 underline" @click="loadStats">重试</button>
          </p>

          <nav class="space-y-1">
            <button
              v-for="item in folders"
              :key="item.value"
              type="button"
              class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-sm transition-colors"
              :class="folder === item.value
                ? 'bg-white font-medium text-gray-950 shadow-sm ring-1 ring-gray-200 dark:bg-dark-800 dark:text-white dark:ring-dark-600'
                : 'text-gray-600 hover:bg-white/70 dark:text-dark-300 dark:hover:bg-dark-800/70'"
              :aria-current="folder === item.value ? 'page' : undefined"
              :data-testid="`ticket-folder-${item.value}`"
              @click="selectFolder(item.value)"
            >
              <TicketStatusBadge v-if="item.status" :status="item.status" />
              <span v-else class="flex min-w-0 items-center gap-2">
                <span
                  v-if="item.value === 'unread'"
                  class="h-2 w-2 rounded-full bg-primary-500"
                  aria-hidden="true"
                ></span>
                <span class="truncate">{{ item.label }}</span>
              </span>
              <span
                class="min-w-6 rounded-full px-1.5 py-0.5 text-center text-xs tabular-nums"
                :class="item.value === 'unread' && item.count > 0
                  ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/40 dark:text-primary-300'
                  : 'bg-gray-200/70 text-gray-600 dark:bg-dark-700 dark:text-dark-300'"
              >
                {{ item.count }}
              </span>
            </button>
          </nav>

          <div class="mt-auto pt-4 text-xs text-gray-400 dark:text-dark-500">
            每页 {{ pageSize }} 条
          </div>
        </aside>

        <section
          class="min-h-0 min-w-0 flex-col border-b border-gray-200 dark:border-dark-700 lg:flex lg:border-b-0 lg:border-r"
          :class="selectedId !== null ? 'hidden lg:flex' : 'flex'"
          aria-label="工单列表"
        >
          <div class="space-y-2 border-b border-gray-200 p-3 dark:border-dark-700">
            <form class="flex gap-2" @submit.prevent="applyFilters">
              <div class="relative min-w-0 flex-1">
                <span class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-gray-400">
                  <Icon name="search" size="sm" />
                </span>
                <input
                  v-model="keywordInput"
                  class="input pl-9"
                  type="search"
                  :maxlength="TICKET_LIMITS.keyword"
                  placeholder="搜索工单标题、内容或用户"
                  aria-label="搜索工单"
                  data-testid="ticket-search-input"
                />
              </div>
              <button type="submit" class="btn btn-primary btn-sm shrink-0">搜索</button>
            </form>
            <div class="flex items-center gap-2">
              <select
                class="input py-2 text-xs"
                :value="category"
                aria-label="按分类筛选"
                data-testid="ticket-category-filter"
                @change="selectCategory"
              >
                <option value="all">全部分类</option>
                <option v-for="value in TICKET_CATEGORY_VALUES" :key="value" :value="value">
                  {{ TICKET_CATEGORY_LABELS[value] }}
                </option>
              </select>
              <button
                v-if="hasActiveFilters"
                type="button"
                class="btn btn-ghost btn-sm shrink-0"
                @click="resetFilters"
              >
                重置筛选
              </button>
              <span class="ml-auto shrink-0 text-xs text-gray-500 dark:text-dark-400">
                筛选结果 {{ list.total }} 条
              </span>
            </div>
          </div>

          <div class="min-h-0 flex-1 space-y-2 overflow-y-auto p-2">
            <div
              v-if="listError"
              class="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700 dark:border-red-900/70 dark:bg-red-950/30 dark:text-red-300"
              role="alert"
            >
              <p>{{ listError }}</p>
              <button type="button" class="btn btn-secondary btn-sm mt-3" @click="loadList">
                重试
              </button>
            </div>

            <div
              v-else-if="loadingList && list.items.length === 0"
              class="py-12 text-center text-sm text-gray-500 dark:text-dark-400"
              role="status"
            >
              正在加载工单…
            </div>

            <div
              v-else-if="list.items.length === 0"
              class="rounded-xl border border-dashed border-gray-200 px-4 py-12 text-center text-sm text-gray-500 dark:border-dark-700 dark:text-dark-400"
            >
              {{ hasActiveFilters ? '没有符合条件的工单。' : '当前文件夹暂无工单。' }}
            </div>

            <button
              v-for="ticket in list.items"
              :key="ticket.id"
              type="button"
              class="w-full rounded-xl border p-3 text-left transition-colors"
              :class="selectedId === ticket.id
                ? 'border-primary-300 bg-primary-50/60 ring-1 ring-primary-200 dark:border-primary-700 dark:bg-primary-950/30 dark:ring-primary-900'
                : 'border-gray-200 bg-white hover:border-gray-300 hover:bg-gray-50/70 dark:border-dark-700 dark:bg-dark-800/40 dark:hover:border-dark-600 dark:hover:bg-dark-800'"
              :aria-current="selectedId === ticket.id ? 'true' : undefined"
              :data-testid="`ticket-item-${ticket.id}`"
              @click="selectTicket(ticket.id)"
            >
              <div class="flex min-w-0 items-start gap-2">
                <span class="min-w-0 flex-1 truncate text-sm font-medium text-gray-900 dark:text-white">
                  #{{ ticket.id }} · {{ ticket.title }}
                </span>
                <span v-if="ticket.unread" class="badge badge-primary shrink-0">未读</span>
              </div>
              <div class="mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-gray-500 dark:text-dark-400">
                <TicketStatusBadge :status="ticket.status" />
                <span class="badge badge-gray">{{ ticketCategoryLabel(ticket.category) }}</span>
                <span v-if="ticket.user_name">{{ ticket.user_name }} (#{{ ticket.user_id }})</span>
                <span v-else>用户 #{{ ticket.user_id }}</span>
                <span class="ml-auto">{{ formatTicketTimestamp(ticket.updated_at) }}</span>
              </div>
              <p
                v-if="ticket.preview"
                class="mt-2 line-clamp-2 text-xs leading-5 text-gray-600 dark:text-dark-300"
              >
                <span class="font-medium text-gray-700 dark:text-dark-200">
                  {{ previewSenderLabel(ticket) }}：
                </span>
                {{ ticket.preview }}
              </p>
              <p v-if="ticket.assignee_name" class="mt-1 text-xs text-gray-400 dark:text-dark-500">
                处理人：{{ ticket.assignee_name }}
              </p>
            </button>
          </div>

          <div class="flex items-center justify-between gap-2 border-t border-gray-200 px-3 py-2 text-xs dark:border-dark-700">
            <span class="text-gray-500 dark:text-dark-400">
              共 {{ list.total }} 条
            </span>
            <div class="flex items-center gap-1.5">
              <button
                type="button"
                class="btn btn-secondary btn-sm px-2 py-1"
                :disabled="page <= 1 || loadingList"
                aria-label="上一页"
                @click="goToPage(page - 1)"
              >
                <Icon name="chevronLeft" size="sm" />
              </button>
              <span class="min-w-12 text-center tabular-nums text-gray-600 dark:text-dark-300">
                {{ page }} / {{ pages }}
              </span>
              <button
                type="button"
                class="btn btn-secondary btn-sm px-2 py-1"
                :disabled="page >= pages || loadingList"
                aria-label="下一页"
                @click="goToPage(page + 1)"
              >
                <Icon name="chevronRight" size="sm" />
              </button>
            </div>
          </div>
        </section>

        <section
          class="min-h-0 min-w-0 flex-col bg-white dark:bg-dark-800/30 lg:flex"
          :class="selectedId === null ? 'hidden lg:flex' : 'flex'"
          aria-label="工单详情"
        >
          <div v-if="selectedId !== null" class="min-h-0 flex-1 overflow-y-auto p-4">
            <TicketDetailPanel
              :key="selectedId"
              :ticket-id="selectedId"
              scope="admin"
              :actor-role="resolvedRole"
              :assignees="assignees"
              show-back
              @back="closeDetail"
              @changed="handleDetailChanged"
            />
          </div>
          <div
            v-else
            class="flex h-full min-h-56 flex-col items-center justify-center p-6 text-center text-sm text-gray-500 dark:text-dark-400"
            data-testid="ticket-detail-placeholder"
          >
            <div class="flex h-14 w-14 items-center justify-center rounded-2xl bg-gray-100 dark:bg-dark-800">
              <Icon name="inbox" size="lg" />
            </div>
            <p class="mt-3">选择左侧工单查看消息流与处理信息。</p>
          </div>
        </section>
      </div>
    </template>

    <TicketStorageSettingsDialog
      v-if="canManage"
      :show="storageOpen"
      @close="storageOpen = false"
      @saved="handleStorageSaved"
    />
    <TicketCleanupDialog
      v-if="canManage"
      :show="cleanupOpen"
      @close="cleanupOpen = false"
      @cleaned="handleCleaned"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore } from '@/stores/auth'
import {
  adminTicketsAPI,
  type TicketActorRole,
  type TicketAssignee,
  type TicketCategory,
  type TicketPage,
  type TicketStats,
  type TicketStorageSettings
} from '@/api/tickets'
import TicketCleanupDialog from './TicketCleanupDialog.vue'
import TicketDetailPanel from './TicketDetailPanel.vue'
import TicketStatusBadge from './TicketStatusBadge.vue'
import TicketStorageSettingsDialog from './TicketStorageSettingsDialog.vue'
import {
  TICKET_CATEGORY_LABELS,
  TICKET_CATEGORY_VALUES,
  TICKET_LIMITS,
  type TicketFilterFolder
} from '../constants'
import {
  buildTicketFolders,
  buildTicketListParams,
  formatTicketTimestamp,
  normalizeTicketRole,
  previewSenderLabel,
  ticketCategoryLabel,
  ticketErrorMessage
} from '../viewModel'

const props = withDefaults(
  defineProps<{
    role?: string | null
    pageSize?: number
  }>(),
  {
    pageSize: 20
  }
)

function emptyStats(): TicketStats {
  return {
    pending: 0,
    processing: 0,
    waiting: 0,
    resolved: 0,
    closed: 0,
    all: 0,
    unread: 0
  }
}

function emptyPage(size: number): TicketPage {
  return {
    items: [],
    total: 0,
    page: 1,
    page_size: size,
    pages: 0
  }
}

function resolveFallbackRole(): TicketActorRole {
  try {
    return normalizeTicketRole(useAuthStore().user?.role)
  } catch {
    return 'user'
  }
}

const resolvedRole = computed<TicketActorRole>(() => {
  if (props.role === 'admin' || props.role === 'user') return props.role
  return resolveFallbackRole()
})
const canManage = computed(() => resolvedRole.value === 'admin')
const pageSize = computed(() =>
  Number.isFinite(props.pageSize) ? Math.min(100, Math.max(1, Math.floor(props.pageSize))) : 20
)

const folder = ref<TicketFilterFolder>('pending')
const category = ref<TicketCategory | 'all'>('all')
const keywordInput = ref('')
const appliedKeyword = ref('')
const page = ref(1)
const stats = ref<TicketStats>(emptyStats())
const list = ref<TicketPage>(emptyPage(pageSize.value))
const selectedId = ref<number | null>(null)
const assignees = ref<TicketAssignee[]>([])
const loadingList = ref(false)
const loadingStats = ref(false)
const listError = ref('')
const statsError = ref('')
const assigneesError = ref('')
const notice = ref('')
const storageOpen = ref(false)
const cleanupOpen = ref(false)
let listSequence = 0
let statsSequence = 0

const folders = computed(() => buildTicketFolders(stats.value))
const pages = computed(() => {
  const fromServer = list.value.pages
  if (Number.isFinite(fromServer) && fromServer > 0) return fromServer
  return Math.max(1, Math.ceil(list.value.total / pageSize.value))
})
const hasActiveFilters = computed(
  () => category.value !== 'all' || appliedKeyword.value.length > 0
)
const listParams = computed(() =>
  buildTicketListParams({
    folder: folder.value,
    category: category.value,
    keyword: appliedKeyword.value,
    page: page.value,
    pageSize: pageSize.value
  })
)

async function loadStats() {
  if (!canManage.value) return
  const sequence = ++statsSequence
  loadingStats.value = true
  statsError.value = ''
  try {
    const result = await adminTicketsAPI.stats()
    if (sequence !== statsSequence) return
    stats.value = result
  } catch (error) {
    if (sequence !== statsSequence) return
    statsError.value = ticketErrorMessage(error, '加载工单统计失败。')
  } finally {
    if (sequence === statsSequence) loadingStats.value = false
  }
}

async function loadList() {
  if (!canManage.value) return
  const sequence = ++listSequence
  loadingList.value = true
  listError.value = ''
  try {
    const result = await adminTicketsAPI.list(listParams.value)
    if (sequence !== listSequence) return
    list.value = result
    if (result.pages > 0 && page.value > result.pages) {
      page.value = result.pages
    }
  } catch (error) {
    if (sequence !== listSequence) return
    listError.value = ticketErrorMessage(error, '加载工单列表失败。')
  } finally {
    if (sequence === listSequence) loadingList.value = false
  }
}

async function loadAssignees() {
  if (!canManage.value) return
  assigneesError.value = ''
  try {
    assignees.value = await adminTicketsAPI.listAssignees()
  } catch (error) {
    assigneesError.value = ticketErrorMessage(error, '加载管理员列表失败。')
  }
}

function refreshAll() {
  void loadStats()
  void loadList()
  void loadAssignees()
}

function selectFolder(next: TicketFilterFolder) {
  if (folder.value === next) return
  folder.value = next
  page.value = 1
  selectedId.value = null
  notice.value = ''
}

function selectCategory(event: Event) {
  category.value = (event.target as HTMLSelectElement).value as TicketCategory | 'all'
  page.value = 1
  selectedId.value = null
  notice.value = ''
}

function applyFilters() {
  appliedKeyword.value = keywordInput.value.trim()
  page.value = 1
  selectedId.value = null
  notice.value = ''
}

function resetFilters() {
  keywordInput.value = ''
  appliedKeyword.value = ''
  category.value = 'all'
  page.value = 1
  selectedId.value = null
}

function goToPage(next: number) {
  page.value = Math.min(pages.value, Math.max(1, next))
}

function selectTicket(id: number) {
  selectedId.value = id
  notice.value = ''
}

function closeDetail() {
  selectedId.value = null
  void loadStats()
  void loadList()
}

function handleDetailChanged() {
  void loadStats()
  void loadList()
}

function handleStorageSaved(_settings: TicketStorageSettings) {
  notice.value = '工单与截图存储设置已保存。'
}

function handleCleaned(deleted: number) {
  cleanupOpen.value = false
  selectedId.value = null
  notice.value = `本次已永久删除 ${deleted} 个已关闭工单。`
  refreshAll()
}

watch(
  canManage,
  (allowed) => {
    if (!allowed) return
    list.value = emptyPage(pageSize.value)
    refreshAll()
  },
  { immediate: true }
)

watch(
  () => [folder.value, category.value, appliedKeyword.value, page.value, pageSize.value] as const,
  () => {
    if (canManage.value) void loadList()
  }
)
</script>
