<template>
  <BaseDialog
    :show="show"
    :title="t('keys.magpieImport.title')"
    width="narrow"
    @close="close"
  >
    <div class="space-y-4">
      <p class="text-sm text-gray-600 dark:text-gray-400">
        {{ t('keys.magpieImport.description') }}
      </p>

      <div>
        <label class="input-label" for="magpie-name">{{ t('common.name') }}</label>
        <input id="magpie-name" v-model="name" class="input" type="text" />
      </div>

      <div>
        <label class="input-label" for="magpie-address">{{ t('keys.magpieImport.address') }}</label>
        <Select
          id="magpie-address"
          v-model="address"
          :options="addressOptions"
          :placeholder="t('keys.magpieImport.addressPlaceholder')"
          creatable
          searchable
          @change="loadModels"
        />
      </div>

      <div>
        <label class="input-label">{{ t('keys.magpieImport.models') }}</label>
        <div
          class="max-h-48 space-y-1.5 overflow-y-auto rounded-lg border border-gray-200 p-2 dark:border-dark-600"
          data-testid="magpie-models"
        >
          <p v-if="modelsLoading" class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('keys.magpieImport.modelsLoading') }}
          </p>
          <p v-else-if="modelsError" class="text-xs text-red-500">
            {{ t('keys.magpieImport.modelsFailed') }}
          </p>
          <p v-else-if="models.length === 0" class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('keys.magpieImport.modelsEmpty') }}
          </p>
          <label
            v-for="model in models"
            :key="model"
            class="flex cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-dark-300"
          >
            <input
              v-model="selectedModels"
              type="checkbox"
              :value="model"
              class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
            />
            <span class="truncate">{{ model }}</span>
          </label>
        </div>
        <div class="mt-2 flex gap-2">
          <input
            v-model="customModel"
            class="input flex-1"
            type="text"
            :placeholder="t('keys.magpieImport.customModelPlaceholder')"
            @keydown.enter.prevent="addCustomModel"
          />
          <button type="button" class="btn btn-secondary" @click="addCustomModel">
            {{ t('common.add') }}
          </button>
        </div>
      </div>

      <div class="flex items-start gap-2 rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-700 dark:bg-amber-900/20 dark:text-amber-400">
        <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0" />
        <span>{{ t('keys.magpieImport.keyWarning') }}</span>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <button class="btn btn-secondary" @click="close">{{ t('common.cancel') }}</button>
        <button class="btn btn-primary" :disabled="!address" @click="submit">
          {{ t('keys.magpieImport.open') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { buildMagpieImportURL, fetchMagpieModels } from '@/utils/magpieImport'

export interface MagpieAddressOption {
  value: string
  label: string
}

const props = defineProps<{
  show: boolean
  apiKeyName: string
  apiKey: string
  addresses: MagpieAddressOption[]
  defaultAddress: string
}>()

const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const appStore = useAppStore()

const name = ref('')
const address = ref('')
const models = ref<string[]>([])
const selectedModels = ref<string[]>([])
const customModel = ref('')
const modelsLoading = ref(false)
const modelsError = ref(false)
let loadSeq = 0

const addressOptions = computed(() =>
  props.addresses.map((item) => ({ value: item.value, label: item.label }))
)

async function loadModels(): Promise<void> {
  if (!props.show || !address.value || !props.apiKey) return
  const seq = ++loadSeq
  modelsLoading.value = true
  modelsError.value = false
  try {
    const fetched = await fetchMagpieModels(address.value, props.apiKey)
    if (seq !== loadSeq) return
    models.value = fetched
  } catch {
    if (seq !== loadSeq) return
    models.value = []
    modelsError.value = true
  } finally {
    if (seq === loadSeq) modelsLoading.value = false
  }
}

watch(
  () => props.show,
  (show) => {
    if (!show) return
    name.value = props.apiKeyName
    address.value = props.defaultAddress
    selectedModels.value = []
    customModel.value = ''
    models.value = []
    modelsError.value = false
    loadSeq += 1
    void loadModels()
  }
)

function addCustomModel(): void {
  const value = customModel.value.trim()
  if (!value) return
  if (!models.value.includes(value)) models.value = [...models.value, value]
  if (!selectedModels.value.includes(value)) {
    selectedModels.value = [...selectedModels.value, value]
  }
  customModel.value = ''
}

function close(): void {
  emit('close')
}

function submit(): void {
  if (!name.value.trim()) {
    appStore.showError(t('keys.magpieImport.nameRequired'))
    return
  }
  if (!address.value) {
    appStore.showError(t('keys.magpieImport.addressRequired'))
    return
  }
  const url = buildMagpieImportURL({
    name: name.value.trim(),
    address: address.value,
    key: props.apiKey,
    models: selectedModels.value,
  })
  try {
    window.open(url, '_blank', 'noopener,noreferrer')
    close()
  } catch {
    appStore.showError(t('keys.magpieImport.openFailed'))
  }
}
</script>
