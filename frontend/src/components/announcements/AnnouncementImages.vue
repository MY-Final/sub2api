<template>
  <div v-if="visibleImages.length > 0" class="space-y-2">
    <div class="grid grid-cols-2 gap-2 sm:grid-cols-3">
      <div
        v-for="image in visibleImages"
        :key="image.id"
        class="group relative overflow-hidden rounded-xl border border-gray-200 bg-gray-100 dark:border-dark-600 dark:bg-dark-700"
      >
        <button
          v-if="sources[image.id]"
          type="button"
          class="block h-full w-full cursor-zoom-in"
          :aria-label="imageAlt(image)"
          @click="openPreview(image.id)"
        >
          <img
            :src="sources[image.id]"
            :alt="imageAlt(image)"
            loading="lazy"
            class="aspect-video w-full object-cover"
            @error="markFailed(image.id)"
          />
        </button>
        <div
          v-else
          class="aspect-video w-full animate-pulse bg-gray-200 dark:bg-dark-600"
        ></div>
        <button
          v-if="removable"
          type="button"
          class="absolute right-1.5 top-1.5 flex h-7 w-7 items-center justify-center rounded-lg bg-black/60 text-white transition-colors hover:bg-red-600"
          :aria-label="t('common.remove')"
          @click.stop="emit('remove', image.id)"
        >
          <Icon name="x" size="sm" />
        </button>
      </div>
    </div>

    <Teleport to="body">
      <div
        v-if="previewImage && previewSource"
        class="fixed inset-0 z-[140] flex items-center justify-center bg-black/85 p-4"
        @click.self="closePreview"
      >
        <button
          type="button"
          class="absolute right-4 top-4 flex h-10 w-10 items-center justify-center rounded-full bg-white/15 text-white transition-colors hover:bg-white/25"
          :aria-label="t('common.close')"
          @click="closePreview"
        >
          <Icon name="x" size="md" />
        </button>
        <button
          v-if="previewIndex > 0"
          type="button"
          class="absolute left-4 flex h-10 w-10 items-center justify-center rounded-full bg-white/15 text-2xl text-white transition-colors hover:bg-white/25"
          aria-label="Previous image"
          @click="selectPreview(previewIndex - 1)"
        >
          ‹
        </button>
        <img
          :src="previewSource"
          :alt="previewImage ? imageAlt(previewImage) : ''"
          class="max-h-[88vh] max-w-[90vw] rounded-xl object-contain shadow-2xl"
        />
        <button
          v-if="previewIndex >= 0 && previewIndex < visibleImages.length - 1"
          type="button"
          class="absolute right-4 flex h-10 w-10 items-center justify-center rounded-full bg-white/15 text-2xl text-white transition-colors hover:bg-white/25"
          aria-label="Next image"
          @click="selectPreview(previewIndex + 1)"
        >
          ›
        </button>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { AnnouncementImage } from '@/types/announcementImages'

const props = withDefaults(
  defineProps<{
    images?: AnnouncementImage[] | null
    source?: 'user' | 'admin' | 'public'
    removable?: boolean
  }>(),
  {
    images: () => [],
    source: 'user',
    removable: false
  }
)

const emit = defineEmits<{
  remove: [id: number]
}>()

const { t } = useI18n()

const sources = ref<Record<number, string>>({})
const failedIds = ref<number[]>([])
const previewId = ref<number | null>(null)

let controller: AbortController | null = null
let objectUrls: string[] = []
let loadGeneration = 0

const imageList = computed(() => props.images ?? [])
const visibleImages = computed(() =>
  imageList.value.filter((image) => !failedIds.value.includes(image.id))
)
const previewIndex = computed(() => {
  if (previewId.value === null) return -1
  return visibleImages.value.findIndex((image) => image.id === previewId.value)
})
const previewImage = computed(() =>
  previewIndex.value >= 0 ? visibleImages.value[previewIndex.value] : null
)
const previewSource = computed(() =>
  previewImage.value ? sources.value[previewImage.value.id] ?? '' : ''
)

function imageAlt(image: AnnouncementImage): string {
  return `Announcement image #${image.id}`
}

function markFailed(id: number) {
  if (!failedIds.value.includes(id)) {
    failedIds.value = [...failedIds.value, id]
  }
  if (previewId.value === id) {
    previewId.value = null
  }
}

function revokeObjectUrls() {
  for (const url of objectUrls) {
    if (typeof URL.revokeObjectURL === 'function') {
      URL.revokeObjectURL(url)
    }
  }
  objectUrls = []
}

function resetSources() {
  controller?.abort()
  controller = null
  revokeObjectUrls()
  sources.value = {}
  failedIds.value = []
  previewId.value = null
}

async function loadImages() {
  resetSources()
  const generation = ++loadGeneration
  const list = imageList.value
  if (list.length === 0) return

  if (props.source === 'public') {
    try {
      const { announcementsAPI } = await import('@/api')
      if (generation !== loadGeneration) return
      const next: Record<number, string> = {}
      for (const image of list) {
        next[image.id] = announcementsAPI.getPublicImageUrl(image.id)
      }
      sources.value = next
    } catch {
      for (const image of list) {
        markFailed(image.id)
      }
    }
    return
  }

  const current = new AbortController()
  controller = current
  let loadBlob: (id: number, options?: { signal?: AbortSignal }) => Promise<Blob>
  try {
    if (props.source === 'admin') {
      const { adminAPI } = await import('@/api/admin')
      loadBlob = adminAPI.announcements.getImage
    } else {
      const { announcementsAPI } = await import('@/api')
      loadBlob = announcementsAPI.getImage
    }
  } catch {
    if (controller === current) {
      for (const image of list) {
        markFailed(image.id)
      }
    }
    return
  }
  if (generation !== loadGeneration || current.signal.aborted) return
  for (const image of list) {
    void loadBlob(image.id, { signal: current.signal })
      .then((blob) => {
        if (current.signal.aborted || controller !== current) return
        if (typeof URL.createObjectURL !== 'function') return
        const url = URL.createObjectURL(blob)
        objectUrls.push(url)
        sources.value = { ...sources.value, [image.id]: url }
      })
      .catch(() => {
        if (current.signal.aborted || controller !== current) return
        markFailed(image.id)
      })
  }
}

function openPreview(id: number) {
  previewId.value = id
}

function closePreview() {
  previewId.value = null
}

function selectPreview(index: number) {
  const image = visibleImages.value[index]
  if (image) {
    previewId.value = image.id
  }
}

function handleKeydown(event: KeyboardEvent) {
  if (previewId.value === null) return
  if (event.key === 'Escape') {
    closePreview()
    return
  }
  if (event.key === 'ArrowLeft' && previewIndex.value > 0) {
    selectPreview(previewIndex.value - 1)
    return
  }
  if (
    event.key === 'ArrowRight' &&
    previewIndex.value >= 0 &&
    previewIndex.value < visibleImages.value.length - 1
  ) {
    selectPreview(previewIndex.value + 1)
  }
}

watch(
  [() => props.source, () => imageList.value.map((image) => image.id).join(',')],
  () => loadImages(),
  { immediate: true }
)

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  resetSources()
})
</script>
