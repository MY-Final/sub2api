<template>
  <div class="grid grid-cols-2 gap-3 xl:grid-cols-4" :aria-busy="loading">
    <div v-for="item in items" :key="item.key" class="stat-card">
      <div :class="['stat-icon', item.iconClass]">
        <Icon :name="item.icon" size="lg" />
      </div>
      <div class="min-w-0 flex-1">
        <p class="stat-label truncate">{{ item.label }}</p>
        <p class="stat-value">{{ loading ? '—' : formatNumber(item.value) }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { formatNumber } from '@/utils/format'
import type { InviteCodeSummary } from '@/types/inviteCode'

interface Props {
  summary: InviteCodeSummary
  loading?: boolean
}

interface SummaryItem {
  key: string
  label: string
  value: number
  icon: 'key' | 'checkCircle' | 'users' | 'gift'
  iconClass: string
}

const props = withDefaults(defineProps<Props>(), {
  loading: false
})

const { t } = useI18n()

const items = computed<SummaryItem[]>(() => [
  {
    key: 'total_codes',
    label: t('admin.inviteCodes.summary.totalCodes'),
    value: props.summary.total_codes,
    icon: 'key',
    iconClass: 'stat-icon-primary'
  },
  {
    key: 'enabled_count',
    label: t('admin.inviteCodes.summary.enabled'),
    value: props.summary.enabled_count,
    icon: 'checkCircle',
    iconClass: 'stat-icon-success'
  },
  {
    key: 'total_claimed',
    label: t('admin.inviteCodes.summary.totalClaimed'),
    value: props.summary.total_claimed,
    icon: 'users',
    iconClass: 'stat-icon-warning'
  },
  {
    key: 'unlimited_count',
    label: t('admin.inviteCodes.summary.unlimited'),
    value: props.summary.unlimited_count,
    icon: 'gift',
    iconClass: 'stat-icon-primary'
  }
])
</script>
