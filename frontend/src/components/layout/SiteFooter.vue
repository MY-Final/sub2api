<template>
  <footer data-testid="site-footer">
    <div
      v-if="footer.configured"
      :class="containerClass"
      data-testid="site-footer-configured"
    >
      <p
        v-if="footer.brand_line"
        class="text-sm font-medium text-gray-700 dark:text-dark-200"
      >
        {{ footer.brand_line }}
      </p>
      <p v-if="footer.copyright_line" class="text-sm text-gray-500 dark:text-dark-400">
        {{ footer.copyright_line }}
      </p>
      <p v-if="footer.notice_line" class="text-xs text-gray-500 dark:text-dark-400">
        {{ footer.notice_line }}
      </p>
    </div>
    <template v-else>
      <slot />
    </template>

    <div v-if="contactEntries.length > 0" :class="contactClass">
      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-sm font-medium text-gray-500 transition-colors hover:bg-gray-100 hover:text-gray-700 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
        data-testid="site-footer-contact-trigger"
        @click="contactDialogOpen = true"
      >
        <Icon name="chat" size="sm" />
        <span>{{ t('siteCustomization.contact.open') }}</span>
      </button>
    </div>
    <ContactEntriesDialog
      :show="contactDialogOpen"
      :entries="contactEntries"
      @close="contactDialogOpen = false"
    />
  </footer>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ContactEntriesDialog from '@/features/site-customization/components/ContactEntriesDialog.vue'
import { useSiteCustomization } from '@/features/site-customization/useSiteCustomization'

withDefaults(
  defineProps<{
    containerClass?: string
    contactClass?: string
  }>(),
  {
    containerClass: 'flex flex-col items-center gap-1',
    contactClass: 'mt-3 flex justify-center',
  },
)

const { t } = useI18n()
const { contactEntries, footer, fetchSiteCustomization } = useSiteCustomization()
const contactDialogOpen = ref(false)

onMounted(() => {
  void fetchSiteCustomization()
})
</script>
