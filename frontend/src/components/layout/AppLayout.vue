<template>
  <div class="min-h-screen overflow-x-clip bg-gray-50 dark:bg-dark-950">
    <!-- Background Decoration -->
    <div class="pointer-events-none fixed inset-0 bg-mesh-gradient"></div>

    <!-- Sidebar -->
    <AppSidebar />

    <!-- Main Content Area -->
    <div
      ref="contentRef"
      class="layout-content relative min-h-screen"
      :class="[
        sidebarCollapsed ? 'lg:ml-[72px]' : 'lg:ml-64',
        { 'sidebar-transition-active': sidebarTransitionActive }
      ]"
      :style="layoutStyle"
    >
      <!-- Header -->
      <AppHeader />

      <!-- Main Content -->
      <main class="p-4 md:p-6 lg:p-8">
        <slot />
      </main>
      <SiteFooter class="px-4 pb-6 md:px-6 lg:px-8" />
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'
import SiteFooter from './SiteFooter.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const isAdmin = computed(() => authStore.user?.role === 'admin')
const contentRef = ref<HTMLElement | null>(null)
const sidebarTransitionOffset = ref(0)
const sidebarTransitionActive = ref(false)
let sidebarTransitionFrame = 0
let sidebarTransitionTimer = 0
let sidebarTransitionSequence = 0

const layoutStyle = computed(() => {
  if (!sidebarTransitionActive.value && sidebarTransitionOffset.value === 0) return undefined
  return { transform: `translate3d(${sidebarTransitionOffset.value}px, 0, 0)` }
})

const clearSidebarTransition = () => {
  sidebarTransitionSequence += 1
  cancelAnimationFrame(sidebarTransitionFrame)
  window.clearTimeout(sidebarTransitionTimer)
  sidebarTransitionFrame = 0
  sidebarTransitionTimer = 0
  sidebarTransitionActive.value = false
  sidebarTransitionOffset.value = 0
}

const currentContentTranslateX = () => {
  if (!contentRef.value) return 0
  const transform = window.getComputedStyle(contentRef.value).transform
  if (!transform || transform === 'none') return 0
  const matrix = new DOMMatrixReadOnly(transform)
  return matrix.m41
}

watch(sidebarCollapsed, (collapsed, wasCollapsed) => {
  if (!contentRef.value || !window.matchMedia('(min-width: 1024px)').matches) {
    clearSidebarTransition()
    return
  }
  const previousMargin = wasCollapsed ? 72 : 256
  const nextMargin = collapsed ? 72 : 256
  const visualLeft = previousMargin + currentContentTranslateX()
  const nextOffset = visualLeft - nextMargin
  sidebarTransitionSequence += 1
  const sequence = sidebarTransitionSequence
  cancelAnimationFrame(sidebarTransitionFrame)
  window.clearTimeout(sidebarTransitionTimer)
  sidebarTransitionActive.value = false
  sidebarTransitionOffset.value = nextOffset
  sidebarTransitionFrame = requestAnimationFrame(() => {
    void nextTick(() => {
      if (sequence !== sidebarTransitionSequence || !contentRef.value) return
      void contentRef.value.offsetWidth
      sidebarTransitionActive.value = true
      sidebarTransitionOffset.value = 0
      sidebarTransitionTimer = window.setTimeout(() => {
        if (sequence === sidebarTransitionSequence) clearSidebarTransition()
      }, 340)
    })
  })
})

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: true
})

const onboardingStore = useOnboardingStore()

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
})

onBeforeUnmount(() => {
  clearSidebarTransition()
})

defineExpose({ replayTour })
</script>

<style scoped>
.layout-content.sidebar-transition-active {
  transition: transform 300ms cubic-bezier(0.4, 0, 0.2, 1);
  will-change: transform;
}
</style>
