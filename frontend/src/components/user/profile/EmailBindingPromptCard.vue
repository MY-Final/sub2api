<template>
  <section
    v-if="state?.should_prompt"
    class="card border-amber-200 bg-amber-50/60 dark:border-amber-900/50 dark:bg-amber-950/20"
    data-testid="email-binding-prompt-card"
  >
    <div class="space-y-4 px-6 py-5">
      <div>
        <h2 class="text-lg font-medium text-gray-900 dark:text-white">{{ copy.title }}</h2>
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-300">{{ copy.description }}</p>
      </div>
      <p v-if="error" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-900/20 dark:text-red-400">
        {{ error }}
      </p>
      <div class="flex flex-wrap gap-2">
        <button type="button" class="btn btn-primary btn-sm" :disabled="acting" @click="emit('bind-email')">
          {{ copy.bind }}
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="acting"
          data-testid="email-binding-snooze-today"
          @click="act('snooze_today')"
        >
          {{ copy.snoozeToday }}
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="acting"
          data-testid="email-binding-snooze-week"
          @click="act('snooze_week')"
        >
          {{ copy.snoozeWeek }}
        </button>
        <button
          type="button"
          class="btn btn-ghost btn-sm"
          :disabled="acting"
          data-testid="email-binding-off"
          @click="act('off')"
        >
          {{ copy.off }}
        </button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import type { EmailReminderAction } from '@/features/usage-report/types'
import { useEmailBindingPrompt } from '@/features/usage-report/useEmailBindingPrompt'

const emit = defineEmits<{
  (event: 'bind-email'): void
}>()

const { locale } = useI18n()
const { state, acting, error, load, act: applyAction } = useEmailBindingPrompt()

const isChinese = computed(() => locale.value.toLowerCase().startsWith('zh'))
const copy = computed(() =>
  isChinese.value
    ? {
        title: '绑定通知邮箱',
        description: '当前没有已验证的通知邮箱，绑定后可接收每日用量日报与重要通知。',
        bind: '前往绑定邮箱',
        snoozeToday: '稍后（今日）',
        snoozeWeek: '稍后（本周）',
        off: '不再提示',
      }
    : {
        title: 'Bind a notification email',
        description: 'No verified notification email is available yet. Bind one to receive daily usage reports and important notices.',
        bind: 'Bind email',
        snoozeToday: 'Later today',
        snoozeWeek: 'Later this week',
        off: 'Do not remind me',
      },
)

async function act(action: EmailReminderAction) {
  await applyAction(action)
}

onMounted(load)
</script>
