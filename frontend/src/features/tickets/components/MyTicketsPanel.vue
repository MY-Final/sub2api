<template>
  <div class="mx-auto w-full max-w-[1440px] space-y-5 pb-8" data-testid="my-tickets-panel">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="text-xs font-semibold uppercase tracking-[0.16em] text-primary-600 dark:text-primary-400">
          支持中心
        </p>
        <h1 class="mt-1 text-2xl font-semibold tracking-tight text-gray-950 dark:text-white">
          我的工单
        </h1>
        <p class="mt-2 max-w-3xl text-sm text-gray-500 dark:text-dark-300">
          查看工单处理进度、与客服沟通，并补充问题截图。
        </p>
      </div>
      <button
        type="button"
        class="btn btn-primary"
        data-testid="ticket-open-create"
        @click="createOpen = true"
      >
        <Icon name="plus" size="sm" />
        提交工单
      </button>
    </header>

    <p
      v-if="notice"
      class="rounded-xl bg-emerald-50 px-4 py-3 text-sm text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-300"
      role="status"
    >
      {{ notice }}
    </p>

    <div class="flex flex-wrap gap-2" role="tablist" aria-label="按工单状态筛选">
      <button
        v-for="item in folders"
        :key="item.value"
        type="button"
        role="tab"
        class="inline-flex items-center gap-2 rounded-xl border px-3 py-2 text-sm transition-colors"
        :class="folder === item.value
          ? 'border-primary-300 bg-primary-50 font-medium text-primary-800 dark:border-primary-700 dark:bg-primary-950/40 dark:text-primary-200'
          : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-800/50 dark:text-dark-300 dark:hover:border-dark-600'"
        :aria-selected="folder === item.value"
        :data-testid="`my-ticket-folder-${item.value}`"
        @click="selectFolder(item.value)"
      >
        <span>{{ item.label }}</span>
        <span
          class="rounded-full px-1.5 py-0.5 text-xs tabular-nums"
          :class="folder === item.value
            ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/50 dark:text-primary-200'
            : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-dark-300'"
        >
          {{ item.count }}
        </span>
      </button>
    </div>

    <p
      v-if="statsError"
      class="rounded-xl bg-amber-50 px-4 py-2.5 text-sm text-amber-800 dark:bg-amber-950/30 dark:text-amber-200"
      role="status"
    >
      状态计数加载失败：{{ statsError }}
      <button type="button" class="ml-2 underline" @click="loadStats">重试</button>
    </p>

    <section class="card overflow-hidden" aria-label="工单列表">
      <div class="flex flex-wrap items-center gap-2 border-b border-gray-200 p-4 dark:border-dark-700">
        <form class="flex min-w-[240px] flex-1 gap-2" @submit.prevent="applyFilters">
          <div class="relative min-w-0 flex-1">
            <span class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-gray-400">
              <Icon name="search" size="sm" />
            </span>
            <input
              v-model="keywordInput"
              class="input pl-9"
              type="search"
              :maxlength="TICKET_LIMITS.keyword"
              placeholder="搜索工单标题或编号"
              aria-label="搜索工单"
              data-testid="my-ticket-search"
            />
          </div>
          <button type="submit" class="btn btn-secondary btn-sm shrink-0">搜索</button>
        </form>
        <select
          class="input w-auto min-w-36"
          :value="category"
          aria-label="按分类筛选"
          data-testid="my-ticket-category"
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
          class="btn btn-ghost btn-sm"
          @click="resetFilters"
        >
          重置筛选
        </button>
      </div>

      <div
        v-if="listError"
        class="m-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700 dark:border-red-900/70 dark:bg-red-950/30 dark:text-red-300"
        role="alert"
      >
        <p>{{ listError }}</p>
        <button type="button" class="btn btn-secondary btn-sm mt-3" @click="loadList">重试</button>
      </div>

      <div
        v-else-if="loadingList && list.items.length === 0"
        class="py-16 text-center text-sm text-gray-500 dark:text-dark-400"
        role="status"
      >
        正在加载工单…
      </div>

      <div
        v-else-if="list.items.length === 0"
        class="px-4 py-16 text-center"
      >
        <div class="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-gray-100 text-gray-400 dark:bg-dark-800 dark:text-dark-400">
          <Icon name="chat" size="lg" />
        </div>
        <h2 class="mt-4 text-base font-medium text-gray-900 dark:text-white">
          {{ hasActiveFilters ? '没有符合条件的工单' : '暂无工单' }}
        </h2>
        <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
          {{ hasActiveFilters ? '调整筛选条件后再尝试。' : '遇到问题时可以提交工单，客服会在工单中回复。' }}
        </p>
      </div>

      <div v-else class="divide-y divide-gray-100 dark:divide-dark-700">
        <button
          v-for="ticket in list.items"
          :key="ticket.id"
          type="button"
          class="flex w-full items-start gap-3 px-4 py-4 text-left transition-colors hover:bg-gray-50/80 dark:hover:bg-dark-800/50"
          :data-testid="`my-ticket-item-${ticket.id}`"
          @click="openTicket(ticket.id)"
        >
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="min-w-0 break-words text-sm font-medium text-gray-900 [overflow-wrap:anywhere] dark:text-white">
                #{{ ticket.id }} · {{ ticket.title }}
              </span>
              <span v-if="ticket.unread" class="badge badge-primary">未读</span>
            </div>
            <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-gray-500 dark:text-dark-400">
              <TicketStatusBadge :status="ticket.status" />
              <span class="badge badge-gray">{{ ticketCategoryLabel(ticket.category) }}</span>
              <span>更新于 {{ formatTicketTimestamp(ticket.updated_at) }}</span>
            </div>
          </div>
          <span class="mt-1 shrink-0 text-xs text-primary-600 dark:text-primary-400">查看详情</span>
        </button>
      </div>

      <div
        v-if="!listError"
        class="flex items-center justify-between gap-2 border-t border-gray-200 px-4 py-3 text-xs dark:border-dark-700"
      >
        <span class="text-gray-500 dark:text-dark-400">共 {{ list.total }} 条工单</span>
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

    <TicketCreateDialog
      :show="createOpen"
      @close="createOpen = false"
      @created="handleCreated"
    />

    <BaseDialog
      :show="selectedId !== null"
      title="工单详情"
      width="wide"
      @close="closeDetail"
    >
      <TicketDetailPanel
        v-if="selectedId !== null"
        :key="selectedId"
        :ticket-id="selectedId"
        scope="user"
        actor-role="user"
        @changed="handleDetailChanged"
      />
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import {
  userTicketsAPI,
  type TicketCategory,
  type TicketPage,
  type TicketStats
} from '@/api/tickets'
import TicketCreateDialog from './TicketCreateDialog.vue'
import TicketDetailPanel from './TicketDetailPanel.vue'
import TicketStatusBadge from './TicketStatusBadge.vue'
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
  ticketCategoryLabel,
  ticketErrorMessage
} from '../viewModel'

const pageSize = 20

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

function emptyPage(): TicketPage {
  return {
    items: [],
    total: 0,
    page: 1,
    page_size: pageSize,
    pages: 0
  }
}

const folder = ref<TicketFilterFolder>('all')
const category = ref<TicketCategory | 'all'>('all')
const keywordInput = ref('')
const appliedKeyword = ref('')
const page = ref(1)
const stats = ref<TicketStats>(emptyStats())
const list = ref<TicketPage>(emptyPage())
const loadingList = ref(false)
const listError = ref('')
const statsError = ref('')
const notice = ref('')
const createOpen = ref(false)
const selectedId = ref<number | null>(null)
let listSequence = 0
let statsSequence = 0

const folders = computed(() => buildTicketFolders(stats.value))
const pages = computed(() => {
  const fromServer = list.value.pages
  if (Number.isFinite(fromServer) && fromServer > 0) return fromServer
  return Math.max(1, Math.ceil(list.value.total / pageSize))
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
    pageSize
  })
)

async function loadStats() {
  const sequence = ++statsSequence
  statsError.value = ''
  try {
    const result = await userTicketsAPI.stats()
    if (sequence !== statsSequence) return
    stats.value = result
  } catch (error) {
    if (sequence !== statsSequence) return
    statsError.value = ticketErrorMessage(error, '加载工单统计失败。')
  }
}

async function loadList() {
  const sequence = ++listSequence
  loadingList.value = true
  listError.value = ''
  try {
    const result = await userTicketsAPI.list(listParams.value)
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

function refreshAll() {
  void loadStats()
  void loadList()
}

function selectFolder(next: TicketFilterFolder) {
  if (folder.value === next) return
  folder.value = next
  page.value = 1
  notice.value = ''
}

function selectCategory(event: Event) {
  category.value = (event.target as HTMLSelectElement).value as TicketCategory | 'all'
  page.value = 1
}

function applyFilters() {
  appliedKeyword.value = keywordInput.value.trim()
  page.value = 1
}

function resetFilters() {
  keywordInput.value = ''
  appliedKeyword.value = ''
  category.value = 'all'
  page.value = 1
}

function goToPage(next: number) {
  page.value = Math.min(pages.value, Math.max(1, next))
}

function openTicket(id: number) {
  selectedId.value = id
  notice.value = ''
}

function closeDetail() {
  selectedId.value = null
  refreshAll()
}

function handleCreated(id: number) {
  createOpen.value = false
  notice.value = '工单已提交。'
  selectedId.value = id
  refreshAll()
}

function handleDetailChanged() {
  refreshAll()
}

onMounted(() => {
  refreshAll()
})

watch(
  () => [folder.value, category.value, appliedKeyword.value, page.value] as const,
  () => {
    void loadList()
  }
)
</script>
