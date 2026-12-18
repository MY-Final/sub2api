<template>
  <div v-if="login" class="relative flex min-h-screen items-center justify-center bg-gray-50 px-5 py-12 text-gray-950 dark:bg-dark-950 dark:text-white">
    <GatewayBackdrop />
    <main class="relative w-full min-w-0 max-w-md rounded-3xl border border-gray-200/80 bg-white p-7 shadow-[0_18px_65px_-28px_rgba(47,69,143,0.28)] dark:border-dark-700 dark:bg-dark-900 sm:p-10">
      <header class="mb-8 flex justify-center">
        <component
          :is="appStore.cachedPublicSettings?.backend_mode_enabled ? 'div' : RouterLink"
          to="/home"
          class="flex min-w-0 items-center gap-2.5 text-xl font-semibold tracking-tight hover:opacity-80"
        >
          <img :src="siteLogo || '/logo.svg'" alt="" class="h-10 w-10 rounded-xl object-contain" />
          <span class="truncate">{{ siteName }}</span>
        </component>
      </header>
      <slot />
      <div v-if="$slots.footer" class="mt-6 text-center text-sm"><slot name="footer" /></div>
      <SiteFooter class="text-center text-xs text-gray-500" contact-class="mt-2 flex justify-center" />
    </main>
  </div>
  <div v-else class="relative flex min-h-screen items-center justify-center overflow-hidden p-4">
    <!-- Background -->
    <div
      class="absolute inset-0 bg-gradient-to-br from-gray-50 via-primary-50/40 to-gray-100 dark:from-dark-950 dark:via-dark-900 dark:to-dark-950"
    ></div>

    <!-- Decorative Elements -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden">
      <!-- Gradient Orbs -->
      <div
        class="absolute -right-40 -top-40 h-80 w-80 rounded-full bg-primary-400/15 blur-3xl"
      ></div>
      <div
        class="absolute -bottom-40 -left-40 h-80 w-80 rounded-full bg-indigo-500/10 blur-3xl"
      ></div>
      <div
        class="absolute left-1/2 top-1/2 h-96 w-96 -translate-x-1/2 -translate-y-1/2 rounded-full bg-primary-300/10 blur-3xl"
      ></div>

      <!-- Grid Pattern -->
      <div
        class="absolute inset-0 bg-[linear-gradient(rgba(63,108,246,0.035)_1px,transparent_1px),linear-gradient(90deg,rgba(63,108,246,0.035)_1px,transparent_1px)] bg-[size:64px_64px]"
      ></div>
    </div>

    <!-- Content Container -->
    <div class="relative z-10 w-full max-w-md">
      <!-- Logo/Brand -->
      <div class="mb-8 text-center">
        <!-- Custom Logo or Default Logo -->
        <template v-if="settingsLoaded">
          <div
            class="mb-4 inline-flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl shadow-lg shadow-primary-500/30"
          >
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <h1 class="text-gradient mb-2 text-3xl font-bold">
            {{ siteName }}
          </h1>
          <p class="text-sm text-gray-500 dark:text-dark-400">
            {{ siteSubtitle }}
          </p>
        </template>
      </div>

      <!-- Card Container -->
      <div class="card-glass rounded-2xl p-8 shadow-glass">
        <slot />
      </div>

      <!-- Footer Links -->
      <div class="mt-6 text-center text-sm">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <SiteFooter
        class="mt-8 text-center text-xs text-gray-400 dark:text-dark-500"
        container-class="space-y-1"
        contact-class="mt-2 flex justify-center"
      >
        <span>&copy; {{ currentYear }} {{ siteName }}. All rights reserved.</span>
      </SiteFooter>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import GatewayBackdrop from './GatewayBackdrop.vue'
import { RouterLink } from 'vue-router'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import SiteFooter from '@/components/layout/SiteFooter.vue'
import { useSiteCustomization } from '@/features/site-customization/useSiteCustomization'

defineProps<{ login?: boolean }>()
const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

const currentYear = computed(() => new Date().getFullYear())
const { fetchSiteCustomization } = useSiteCustomization()

onMounted(() => {
  appStore.fetchPublicSettings()
  void fetchSiteCustomization()
})
</script>

<style scoped>
.text-gradient {
  @apply bg-gradient-to-r from-primary-600 via-primary-500 to-indigo-500 bg-clip-text text-transparent;
}
</style>
