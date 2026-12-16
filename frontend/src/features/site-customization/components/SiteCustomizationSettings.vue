<template>
  <div class="space-y-6" data-testid="site-customization-settings">
    <SiteContactEntriesEditor @saved="handleSaved" />
    <SiteHeaderLinksEditor @saved="handleSaved" />
    <SiteFooterSettings @saved="handleSaved" />
    <SiteSEOSettings @saved="handleSaved" />
  </div>
</template>

<script setup lang="ts">
import SiteContactEntriesEditor from '@/features/site-customization/components/SiteContactEntriesEditor.vue'
import SiteHeaderLinksEditor from '@/features/site-customization/components/SiteHeaderLinksEditor.vue'
import SiteFooterSettings from '@/features/site-customization/components/SiteFooterSettings.vue'
import SiteSEOSettings from '@/features/site-customization/components/SiteSEOSettings.vue'
import { notifySiteCustomizationUpdated } from '@/features/site-customization/events'

function handleSaved() {
  notifySiteCustomizationUpdated()
}
</script>
