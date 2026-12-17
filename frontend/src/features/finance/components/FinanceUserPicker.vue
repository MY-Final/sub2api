<template>
  <div data-test="finance-user-select">
    <Select
      :model-value="selectedUserId"
      :options="userOptions"
      :placeholder="t('admin.finance.form.userSelectPlaceholder')"
      :search-placeholder="t('admin.finance.form.userPlaceholder')"
      :empty-text="t('admin.finance.form.noUserFound')"
      :disabled="disabled"
      :loading="loading"
      :error="Boolean(errorMessage)"
      :clearable="modelValue !== null"
      :aria-label="t('admin.finance.form.user')"
      remote
      @update:model-value="handleSelection"
      @search="searchUsers"
    />
    <p v-if="errorMessage" class="input-error-text" data-test="finance-user-error">
      {{ errorMessage }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Select, { type SelectOption } from '@/components/common/Select.vue'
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

const results = ref<FinanceUserOption[]>([])
const loading = ref(false)
const errorMessage = ref('')
let searchSequence = 0

const selectedUserId = computed(() => props.modelValue?.id ?? null)

const userOptions = computed<SelectOption[]>(() => {
  const options = results.value.map((user) => ({
    value: user.id,
    label: formatUserLabel(user),
  }))
  if (props.modelValue && !results.value.some((user) => user.id === props.modelValue?.id)) {
    options.unshift({
      value: props.modelValue.id,
      label: formatUserLabel(props.modelValue),
    })
  }
  return options
})

function formatUserLabel(user: FinanceUserOption): string {
  const username = user.username ? ` (${user.username})` : ''
  return `#${user.id} ${user.email || '-'}${username}`
}

async function searchUsers(keyword: string) {
  const sequence = ++searchSequence
  loading.value = true
  errorMessage.value = ''
  try {
    const response = await usersAPI.list(1, 20, { search: keyword.trim() })
    if (sequence !== searchSequence) return
    results.value = (response.items || []).map((user) => ({
      id: user.id,
      email: user.email,
      username: user.username,
    }))
  } catch (error) {
    if (sequence !== searchSequence) return
    results.value = []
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

function handleSelection(value: string | number | boolean | null) {
  if (typeof value !== 'number') {
    emit('update:modelValue', null)
    void searchUsers('')
    return
  }
  const user = results.value.find((item) => item.id === value)
  if (!user) {
    emit('update:modelValue', null)
    return
  }
  results.value = [user]
  emit('update:modelValue', user)
}

onMounted(() => {
  void searchUsers('')
})
</script>
