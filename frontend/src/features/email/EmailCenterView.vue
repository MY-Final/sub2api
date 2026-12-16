<script setup lang="ts">
import { ref } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import EmailTemplateEditor from './components/EmailTemplateEditor.vue'
import NotificationTemplateEditor from './components/NotificationTemplateEditor.vue'
import EmailSmtpPanel from './components/EmailSmtpPanel.vue'
import EmailRoutingPanel from './components/EmailRoutingPanel.vue'
import EmailResendPanel from './components/EmailResendPanel.vue'
import EmailStatisticsPanel from './components/EmailStatisticsPanel.vue'
import { EMAIL_CENTER_TABS, type EmailCenterTab } from './constants'

const activeTab = ref<EmailCenterTab>('templates')
</script>

<template>
  <AppLayout>
    <div class="mx-auto w-full max-w-[1440px] space-y-5 pb-8">
      <header class="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p class="text-xs font-semibold uppercase tracking-[0.16em] text-primary-600 dark:text-primary-400">
            Email Center
          </p>
          <h1 class="mt-1 text-2xl font-semibold tracking-tight text-gray-950 dark:text-white">
            邮件中心
          </h1>
          <p class="mt-2 max-w-3xl text-sm text-gray-500 dark:text-dark-300">
            管理邮件模板与全局布局，配置 SMTP 与 Resend 传输、用途分流与配额，并查看发送统计。
          </p>
        </div>
      </header>

      <div class="tabs inline-flex flex-wrap" role="tablist" aria-label="邮件中心">
        <button
          v-for="tab in EMAIL_CENTER_TABS"
          :key="tab.id"
          type="button"
          role="tab"
          class="tab"
          :class="{ 'tab-active': activeTab === tab.id }"
          :aria-selected="activeTab === tab.id"
          @click="activeTab = tab.id"
        >
          {{ tab.label }}
        </button>
      </div>

      <EmailTemplateEditor v-if="activeTab === 'templates'" />
      <NotificationTemplateEditor v-else-if="activeTab === 'notificationTemplates'" />
      <EmailSmtpPanel v-else-if="activeTab === 'smtp'" />
      <EmailRoutingPanel v-else-if="activeTab === 'routing'" />
      <EmailResendPanel v-else-if="activeTab === 'resend'" />
      <EmailStatisticsPanel v-else />
    </div>
  </AppLayout>
</template>
