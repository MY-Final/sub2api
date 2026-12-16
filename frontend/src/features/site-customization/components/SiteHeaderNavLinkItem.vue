<template>
  <a
    v-if="safeUrl"
    :href="safeUrl"
    :target="link.open_in_new_tab ? '_blank' : undefined"
    :rel="link.open_in_new_tab ? 'noopener noreferrer' : undefined"
    :title="link.title"
    :data-testid="`site-header-link-${link.id}`"
  >
    <Icon :name="iconName" size="sm" class="flex-shrink-0" />
    <span :class="hideLabelOnMobile ? 'hidden sm:inline' : ''">{{ link.title }}</span>
  </a>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import type { SiteHeaderNavLink, SiteIconName } from '@/types/site'
import { isAllowedSiteIconName } from '@/types/site'
import { sanitizeUrl } from '@/utils/url'

const props = withDefaults(
  defineProps<{
    link: SiteHeaderNavLink
    hideLabelOnMobile?: boolean
  }>(),
  {
    hideLabelOnMobile: true,
  },
)

const safeUrl = computed(() => sanitizeUrl(props.link.url))
const iconName = computed<SiteIconName>(() =>
  isAllowedSiteIconName(props.link.icon) ? props.link.icon : 'link',
)
</script>
