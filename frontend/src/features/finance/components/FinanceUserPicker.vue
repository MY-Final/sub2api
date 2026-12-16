<template>
  <div class="relative">
    <div
      v-if="modelValue"
      class="flex items-center justify-between gap-3 rounded-md border border-primary-200 bg-primary-50 px-3 py-2 dark:border-primary-700/50 dark:bg-primary-900/20"
      data-test="finance-selected-user"
    >
      <div class="min-w-0 truncate text-sm">
        <span class="font-mono text-gray-500 dark:text-dark-400">#{{ modelValue.id }}</span>
        <span class="ml-2 font-medium text-gray-900 dark:text-white">{{ modelValue.email || '-' }}</span>
        <span v-if="modelValue.username" class="ml-1 text-xs text-gray-500 dark:text-dark-400">
          ({{ modelValue.username }})
        </span>
      </div>
      <button
        type="button"
        class="text-lg leading-none text-gray-400 hover:text-red-600 disabled:opacity-50"
        :title="t('admin.finance.form.changeUser')"
        :disabled="disabled"
        data-test="finance-clear-user"
        @click="clearSelection"
      >
        ×
      </button>
    </div>

    <template v-else>
      <input
        v-model="query"
        type="text"
        class="input"
        :disabled="disabled"
        :placeholder="t('admin.finance.form.userPlaceholder')"
        data-test="finance-user-search"
        @input="onQueryInput"
      />
      <div
        v-if="loading"
        class="mt-1 px-1 text-xs text-gray-500 dark:text-dark-400"
        data-test="finance-user-loading"
      >
        {{ t('common.loading') }}
      </div>
      <div
        v-else-if="results.length > 0"
        class="mt-1 max-h-44 overflow-y-auto rounded border border-gray-200 dark:border-dark-700"
        data-test="finance-user-results"
      >
        <button
          v-for="user in results"
          :key="user.id"
          type="button"
          class="w-full px-3 py-1.5 text-left text-sm text-gray-900 hover:bg-gray-100 dark:text-white dark:hover:bg-dark-800"
          data-test="finance-user-option"
          @click="selectUser(user)"
        >
          <span class="font-mono text-xs text-gray-500 dark:text-dark-400">#{{ user.id }}</span>
          <span class="ml-2">{{ user.email }}</span>
          <span v-if="user.username" class="ml-1 text-xs text-gray-500 dark:text-dark-400">
            ({{ user.username }})
          </span>
        </button>
      </div>
      <p v-else-if="errorMessage" class="input-error-text" data-test="finance-user-error">
        {{ errorMessage }}
      </p>
      <p
        v-else-if="searched && trimmedQuery"
        class="input-hint"
        data-test="finance-user-empty"
      >
        {{ t('admin.finance.form.noUserFound') }}
      </p>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { usersAPI } from '@/api/admin/users'
import { extractI18nErrorMessage } from '@/utils/apiError'
import type { FinanceUserOption } from '@/types/finance'

const props = withDefaults(defineProps<{
  modelValue: FinanceUserOption | null
  disabled?: boolean
}>(), {
  disabled: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: FinanceUserOption | null]
}>()

const { t } = useI18n()

const query = ref('')
const results = ref<FinanceUserOption[]>([])
const loading = ref(false)
const searched = ref(false)
const errorMessage = ref('')
let debounceTimer: ReturnType<typeof setTimeout> | null = null
let searchSequence = 0

const trimmedQuery = computed(() => query.value.trim())

function clearPendingSearch() {
  if (debounceTimer) {
    clearTimeout(debounceTimer)
    debounceTimer = null
  }
}

function onQueryInput() {
  clearPendingSearch()
  errorMessage.value = ''
  if (!trimmedQuery.value) {
    searchSequence += 1
    loading.value = false
    results.value = []
    searched.value = false
    return
  }
  debounceTimer = setTimeout(() => {
    void searchUsers(trimmedQuery.value)
  }, 300)
}

async function searchUsers(keyword: string) {
  const sequence = ++searchSequence
  loading.value = true
  errorMessage.value = ''
  try {
    const response = await usersAPI.list(1, 20, { search: keyword })
    if (sequence !== searchSequence) return
    results.value = (response.items || []).map((user) => ({
      id: user.id,
      email: user.email,
      username: user.username,
    }))
    searched.value = true
  } catch (error) {
    if (sequence !== searchSequence) return
    results.value = []
    searched.value = true
    errorMessage.value = extractI18nErrorMessage(
      error,
      t,
      'admin.finance.errors',
      t('admin.finance.form.userSearchFailed'),
    )
  } finally {
    if (sequence === searchSequence) {
      loading.value = false
    }
  }
}

function selectUser(user: FinanceUserOption) {
  if (props.disabled) return
  clearPendingSearch()
  searchSequence += 1
  query.value = ''
  results.value = []
  searched.value = false
  errorMessage.value = ''
  loading.value = false
  emit('update:modelValue', user)
}

function clearSelection() {
  if (props.disabled) return
  clearPendingSearch()
  searchSequence += 1
  query.value = ''
  results.value = []
  searched.value = false
  errorMessage.value = ''
  loading.value = false
  emit('update:modelValue', null)
}

onBeforeUnmount(clearPendingSearch)
</script>
