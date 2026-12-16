<template>
  <AppLayout>
    <div class="mx-auto max-w-5xl space-y-6">
      <h1 class="text-lg font-semibold text-gray-900 lg:hidden dark:text-white">{{ t('checkin.title') }}</h1>
      <div v-if="loading && !status" class="card h-56 animate-pulse" role="status">
        <span class="sr-only">{{ t('common.loading') }}</span>
      </div>
      <EmptyState
        v-else-if="failed"
        class="card"
        :title="t('checkin.loadFailed')"
        :action-text="t('common.tryAgain')"
        :action-icon="false"
        @action="loadStatus"
      />
      <EmptyState v-else-if="!status" class="card" :title="t('checkin.disabled')">
        <template #icon><Icon name="calendar" size="xl" class="text-gray-400" /></template>
      </EmptyState>
      <template v-else>
        <section class="card overflow-hidden">
          <div class="flex flex-wrap items-center justify-between gap-5 bg-primary-50 p-5 sm:p-6 dark:bg-primary-900/20">
            <div class="min-w-0 space-y-2">
              <p class="flex items-center gap-2 text-sm text-gray-600 dark:text-dark-300">
                <Icon name="calendar" size="sm" />
                <time :datetime="status.stats.today">{{ status.stats.today }}</time>
              </p>
              <h2 class="text-xl font-semibold tabular-nums text-gray-900 dark:text-white">
                {{ todayAward === undefined ? t('checkin.reward') : t('checkin.todayReward') }}
                <span class="inline-block text-primary-700 dark:text-primary-300">
                  {{ todayAward === undefined ? rewardRange : `+${formatBalanceAmount(todayAward)}` }}
                </span>
              </h2>
              <p class="text-sm text-gray-600 dark:text-dark-300">
                {{ t('common.availableBalance') }} {{ formatBalanceAmount(authStore.user?.balance ?? 0) }}
              </p>
              <p v-if="todayAward !== undefined" class="text-sm text-gray-600 dark:text-dark-300">
                {{ t('checkin.reward') }} {{ rewardRange }}
              </p>
            </div>
            <button
              type="button"
              class="btn btn-primary w-full gap-2 sm:w-auto"
              :disabled="loading || submitting || status.stats.checked_in_today"
              data-testid="checkin-action"
              @click="handleCheckin"
            >
              <Icon :name="status.stats.checked_in_today ? 'checkCircle' : 'gift'" size="md" />
              {{
                status.stats.checked_in_today
                  ? t('checkin.checkedToday')
                  : submitting
                    ? t('common.submitting')
                    : t('checkin.action')
              }}
            </button>
          </div>
          <dl class="grid grid-cols-2 gap-5 p-5 sm:grid-cols-3 sm:p-6 xl:grid-cols-5">
            <div v-for="stat in stats" :key="stat.label" class="min-w-0">
              <dt class="text-sm text-gray-500 dark:text-dark-400">{{ stat.label }}</dt>
              <dd class="mt-1 break-words text-lg font-semibold tabular-nums text-gray-900 dark:text-white">
                {{ stat.value }}
              </dd>
            </div>
          </dl>
        </section>

        <CheckinCalendar :key="status.stats.today" :current="status.stats" @refresh="loadStatus" />
        <CheckinDialog
          v-if="verificationOpen && captchaRequired && appStore.cachedPublicSettings"
          :settings="appStore.cachedPublicSettings"
          @close="verificationOpen = false"
          @complete="refreshAfterCheckin"
          @refresh="loadStatus"
        />
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { userAPI, type CheckinStatus } from '@/api/user'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import CheckinCalendar from '@/components/user/checkin/CheckinCalendar.vue'
import CheckinDialog from '@/components/user/checkin/CheckinDialog.vue'
import { useAppStore, useAuthStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatBalanceAmount } from '@/utils/balance'
import { isCheckinCaptchaRequired } from '@/components/user/checkin/checkinCaptcha'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const status = ref<CheckinStatus | null>(null)
const loading = ref(true)
const failed = ref(false)
const submitting = ref(false)
const verificationOpen = ref(false)
const captchaRequired = computed(() =>
  isCheckinCaptchaRequired(appStore.cachedPublicSettings)
)

const todayAward = computed(() => {
  const current = status.value?.stats
  return current?.records.find(record => record.checkin_date === current.today)?.amount
})

const rewardRange = computed(() => {
  if (!status.value) return ''
  const { min_amount, max_amount } = status.value
  if (min_amount === max_amount) return formatBalanceAmount(min_amount)
  return `${formatBalanceAmount(min_amount)} – ${formatBalanceAmount(max_amount)}`
})

const stats = computed(() => {
  const current = status.value?.stats
  if (!current) return []
  const monthAmount = current.records.reduce((sum, record) => sum + record.amount, 0)
  return [
    { label: t('checkin.streak'), value: t('checkin.days', current.current_streak) },
    { label: t('checkin.thisMonth'), value: current.checkin_count },
    { label: t('checkin.total'), value: current.total_checkins },
    { label: t('checkin.monthAmount'), value: formatBalanceAmount(monthAmount) },
    { label: t('checkin.totalAmount'), value: formatBalanceAmount(current.total_amount) }
  ]
})

async function loadStatus() {
  verificationOpen.value = false
  loading.value = true
  failed.value = false
  try {
    const result = await userAPI.getCheckinStatus()
    if (result.enabled !== appStore.cachedPublicSettings?.checkin_enabled) {
      await appStore.fetchPublicSettings(true)
    }
    status.value = result.enabled ? result : null
    failed.value = result.enabled && !appStore.cachedPublicSettings
  } catch {
    status.value = null
    failed.value = true
  } finally {
    loading.value = false
  }
}

function refreshAfterCheckin() {
  verificationOpen.value = false
  void loadStatus()
  void authStore.refreshUser().catch(() => appStore.showWarning(t('checkin.refreshFailed')))
}

async function handleCheckin() {
  if (submitting.value || status.value?.stats.checked_in_today) return
  if (captchaRequired.value) {
    verificationOpen.value = true
    return
  }
  submitting.value = true
  try {
    const record = await userAPI.checkin({})
    appStore.showSuccess(t('checkin.success', { amount: formatBalanceAmount(record.amount) }))
    refreshAfterCheckin()
  } catch (failure) {
    const httpStatus = (failure as { status?: number })?.status
    if (httpStatus === 409) {
      appStore.showInfo(t('checkin.checkedToday'))
      refreshAfterCheckin()
      return
    }
    if (httpStatus === 403) {
      verificationOpen.value = false
      void loadStatus()
      return
    }
    const verificationFailed = t('auth.turnstileFailed')
    appStore.showError(extractApiErrorMessage(failure, t('checkin.submitFailed'), {
      TURNSTILE_VERIFICATION_FAILED: verificationFailed,
      TENCENT_CAPTCHA_VERIFICATION_FAILED: verificationFailed,
      ALIYUN_CAPTCHA_VERIFICATION_FAILED: verificationFailed
    }))
  } finally {
    submitting.value = false
  }
}

onMounted(loadStatus)
</script>
