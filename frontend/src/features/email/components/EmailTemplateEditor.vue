<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import {
  getEmailLayout,
  listEmailTemplates,
  previewEmailTemplate,
  restoreEmailTemplate,
  updateEmailLayout,
  updateEmailTemplate,
  type EmailLayout,
  type EmailTemplateDetail,
  type EmailTemplatePreview,
} from '@/api/admin/email'
import {
  EMAIL_LOCALES,
  type EmailPreviewLocale,
  emailTemplateLabel,
} from '../constants'
import {
  PREVIEW_DEBOUNCE_MS,
  buildPreviewRequest,
  extractEmailErrorMessage,
  initialTemplateDraft,
  insertTemplateVariable,
  templateDefaultDraft,
  type TemplateDraft,
} from '../viewModel'

type EditorField = 'subject' | 'body'
type LayoutField = 'brand' | 'footer'
type SelectableElement = HTMLInputElement | HTMLTextAreaElement

const layoutTabKey = 'layout'

const loading = ref(true)
const loadError = ref('')
const actionError = ref('')
const notice = ref('')
const saving = ref(false)
const restoring = ref(false)
const templates = ref<EmailTemplateDetail[]>([])
const activeKey = ref<string>('verify')
const previewLocale = ref<EmailPreviewLocale>('zh')
const drafts = reactive<Record<string, TemplateDraft>>({})
const dirty = reactive<Record<string, boolean>>({})
const layout = reactive<EmailLayout>({ brand: '', footer: '' })
const layoutDirty = ref(false)
const preview = ref<EmailTemplatePreview>({ subject: '', html: '' })
const previewLoading = ref(false)
const previewError = ref('')

const lastField = ref<EditorField>('body')
const lastLayoutField = ref<LayoutField>('footer')
const subjectRef = ref<HTMLInputElement | null>(null)
const bodyRef = ref<HTMLTextAreaElement | null>(null)
const layoutBrandRef = ref<HTMLInputElement | null>(null)
const layoutFooterRef = ref<HTMLTextAreaElement | null>(null)

let previewTimer: ReturnType<typeof setTimeout> | undefined
let previewRequestId = 0

const isLayoutTab = computed(() => activeKey.value === layoutTabKey)
const activeTemplate = computed(
  () => templates.value.find((item) => item.key === activeKey.value) ?? null
)
const activeDraft = computed<TemplateDraft>(
  () => drafts[activeKey.value] ?? { subject: '', body: '' }
)
const previewTemplateKey = computed(() =>
  isLayoutTab.value ? templates.value[0]?.key ?? '' : activeKey.value
)
const previewTemplate = computed(
  () => templates.value.find((item) => item.key === previewTemplateKey.value) ?? null
)
const editorHeading = computed(() =>
  isLayoutTab.value ? '全局布局' : activeTemplate.value ? emailTemplateLabel(activeTemplate.value) : '邮件模板'
)
const editorDescription = computed(() =>
  isLayoutTab.value
    ? '品牌与页脚应用于所有邮件，支持 {{.site_name}} 与 {{.brand}} 变量。'
    : activeTemplate.value?.description ?? ''
)
const templateTabs = computed(() => [
  ...templates.value.map((item) => ({
    key: item.key,
    label: emailTemplateLabel(item),
    emphasized: item.is_custom,
  })),
  { key: layoutTabKey, label: '全局布局', emphasized: layoutDirty.value },
])
const layoutVariables = [
  { name: 'site_name', sample: 'Sub2API', trusted_html: false },
  { name: 'brand', sample: 'Sub2API', trusted_html: false },
]
const activeVariables = computed(() =>
  isLayoutTab.value ? layoutVariables : activeTemplate.value?.variables ?? []
)

function replaceTemplate(updated: EmailTemplateDetail) {
  const index = templates.value.findIndex((item) => item.key === updated.key)
  if (index >= 0) {
    templates.value.splice(index, 1, updated)
  }
}

function formatVariableToken(name: string): string {
  return '{{.' + name + '}}'
}

async function loadEditor() {
  loading.value = true
  loadError.value = ''
  actionError.value = ''
  notice.value = ''
  try {
    const [templateList, serverLayout] = await Promise.all([
      listEmailTemplates(),
      getEmailLayout(),
    ])
    templates.value = templateList.items
    for (const item of templateList.items) {
      drafts[item.key] = initialTemplateDraft(item, previewLocale.value)
      dirty[item.key] = false
    }
    layout.brand = serverLayout.brand ?? ''
    layout.footer = serverLayout.footer ?? ''
    layoutDirty.value = false
    if (activeKey.value !== layoutTabKey && !templates.value.some((item) => item.key === activeKey.value)) {
      activeKey.value = templates.value[0]?.key ?? 'verify'
    }
    await runPreview()
  } catch (error) {
    loadError.value = extractEmailErrorMessage(error, '加载邮件模板失败')
  } finally {
    loading.value = false
  }
}

function schedulePreview(delay = PREVIEW_DEBOUNCE_MS) {
  if (previewTimer) clearTimeout(previewTimer)
  previewTimer = setTimeout(() => {
    void runPreview()
  }, delay)
}

async function runPreview() {
  const key = previewTemplateKey.value
  const template = previewTemplate.value
  if (!key || !template) return
  const requestId = ++previewRequestId
  previewLoading.value = true
  previewError.value = ''
  try {
    const draft = drafts[key] ?? initialTemplateDraft(template, previewLocale.value)
    const payload = buildPreviewRequest(
      draft,
      previewLocale.value,
      isLayoutTab.value ? layout.brand : undefined,
      isLayoutTab.value ? layout.footer : undefined
    )
    const result = await previewEmailTemplate(key, payload)
    if (requestId !== previewRequestId) return
    preview.value = result
  } catch (error) {
    if (requestId !== previewRequestId) return
    previewError.value = extractEmailErrorMessage(error, '预览生成失败')
  } finally {
    if (requestId === previewRequestId) {
      previewLoading.value = false
    }
  }
}

function selectTab(key: string) {
  if (key !== layoutTabKey && !drafts[key]) {
    const template = templates.value.find((item) => item.key === key)
    if (template) {
      drafts[key] = initialTemplateDraft(template, previewLocale.value)
      dirty[key] = false
    }
  }
  activeKey.value = key
  actionError.value = ''
  notice.value = ''
  schedulePreview(0)
}

function changePreviewLocale(locale: EmailPreviewLocale) {
  previewLocale.value = locale
  for (const item of templates.value) {
    if (!dirty[item.key] && !item.is_custom) {
      drafts[item.key] = templateDefaultDraft(item, locale)
    }
  }
  schedulePreview(0)
}

function markDraftDirty() {
  if (isLayoutTab.value || !activeKey.value) return
  dirty[activeKey.value] = true
  notice.value = ''
}

function markLayoutDirty() {
  layoutDirty.value = true
  notice.value = ''
}

function selectionOf(element: SelectableElement | null): { start: number; end: number } | undefined {
  if (!element) return undefined
  return {
    start: element.selectionStart ?? 0,
    end: element.selectionEnd ?? 0,
  }
}

function setCaret(element: SelectableElement | null, cursor: number) {
  if (!element) return
  element.focus()
  element.setSelectionRange(cursor, cursor)
}

async function insertVariable(name: string) {
  if (isLayoutTab.value) {
    const field = lastLayoutField.value
    const element = field === 'brand' ? layoutBrandRef.value : layoutFooterRef.value
    const currentValue = field === 'brand' ? layout.brand : layout.footer
    const result = insertTemplateVariable(currentValue, name, selectionOf(element))
    if (field === 'brand') layout.brand = result.value
    else layout.footer = result.value
    layoutDirty.value = true
    notice.value = ''
    await nextTick()
    setCaret(element, result.cursor)
    return
  }
  const key = activeKey.value
  const draft = drafts[key]
  if (!draft) return
  const field = lastField.value
  const element = field === 'subject' ? subjectRef.value : bodyRef.value
  const result = insertTemplateVariable(draft[field], name, selectionOf(element))
  draft[field] = result.value
  dirty[key] = true
  notice.value = ''
  await nextTick()
  setCaret(element, result.cursor)
}

async function saveActiveTemplate() {
  if (isLayoutTab.value) {
    await saveLayout()
    return
  }
  const key = activeKey.value
  const draft = drafts[key]
  if (!draft) return
  saving.value = true
  actionError.value = ''
  notice.value = ''
  try {
    const updated = await updateEmailTemplate(key, {
      subject: draft.subject,
      body: draft.body,
    })
    replaceTemplate(updated)
    drafts[key] = updated.is_custom
      ? { subject: updated.custom_subject, body: updated.custom_body }
      : templateDefaultDraft(updated, previewLocale.value)
    dirty[key] = false
    notice.value = '模板已保存'
    await runPreview()
  } catch (error) {
    actionError.value = extractEmailErrorMessage(error, '保存模板失败')
  } finally {
    saving.value = false
  }
}

async function restoreActiveTemplate() {
  if (isLayoutTab.value) return
  const key = activeKey.value
  restoring.value = true
  actionError.value = ''
  notice.value = ''
  try {
    const updated = await restoreEmailTemplate(key)
    replaceTemplate(updated)
    drafts[key] = templateDefaultDraft(updated, previewLocale.value)
    dirty[key] = false
    notice.value = '已恢复默认模板'
    await runPreview()
  } catch (error) {
    actionError.value = extractEmailErrorMessage(error, '恢复默认模板失败')
  } finally {
    restoring.value = false
  }
}

async function saveLayout() {
  saving.value = true
  actionError.value = ''
  notice.value = ''
  try {
    const saved = await updateEmailLayout({
      brand: layout.brand,
      footer: layout.footer,
    })
    layout.brand = saved.brand ?? ''
    layout.footer = saved.footer ?? ''
    layoutDirty.value = false
    notice.value = '全局布局已保存'
    await runPreview()
  } catch (error) {
    actionError.value = extractEmailErrorMessage(error, '保存全局布局失败')
  } finally {
    saving.value = false
  }
}

async function resetLayoutDraft() {
  actionError.value = ''
  notice.value = ''
  try {
    const serverLayout = await getEmailLayout()
    layout.brand = serverLayout.brand ?? ''
    layout.footer = serverLayout.footer ?? ''
    layoutDirty.value = false
    await runPreview()
  } catch (error) {
    actionError.value = extractEmailErrorMessage(error, '读取全局布局失败')
  }
}

watch(
  [
    activeKey,
    previewLocale,
    () => layout.brand,
    () => layout.footer,
    () => JSON.stringify(drafts),
  ],
  () => {
    if (!loading.value) schedulePreview()
  }
)

onMounted(() => {
  void loadEditor()
})

onBeforeUnmount(() => {
  if (previewTimer) clearTimeout(previewTimer)
})
</script>

<template>
  <section class="space-y-5">
    <div v-if="loading" class="card p-8 text-center text-sm text-gray-500 dark:text-dark-300">
      正在加载邮件模板...
    </div>

    <div
      v-else-if="loadError"
      role="alert"
      class="rounded-xl border border-red-200 bg-red-50 p-5 dark:border-red-900 dark:bg-red-950/30"
    >
      <p class="text-sm text-red-700 dark:text-red-300">{{ loadError }}</p>
      <button type="button" class="btn btn-secondary btn-sm mt-3" @click="loadEditor">重试</button>
    </div>

    <template v-else>
      <div class="card p-4 sm:p-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap gap-2" role="tablist" aria-label="邮件模板">
            <button
              v-for="tab in templateTabs"
              :key="tab.key"
              type="button"
              role="tab"
              class="tab inline-flex items-center gap-1.5"
              :class="{ 'tab-active': activeKey === tab.key }"
              :aria-selected="activeKey === tab.key"
              @click="selectTab(tab.key)"
            >
              <span>{{ tab.label }}</span>
              <span
                v-if="tab.emphasized"
                class="h-1.5 w-1.5 rounded-full bg-primary-500"
                aria-hidden="true"
              />
            </button>
          </div>
          <div class="flex items-center gap-2">
            <label class="text-xs text-gray-500 dark:text-dark-400" for="email-preview-locale">
              预览语言
            </label>
            <select
              id="email-preview-locale"
              class="input w-32 py-1.5 text-xs"
              :value="previewLocale"
              @change="changePreviewLocale(($event.target as HTMLSelectElement).value as EmailPreviewLocale)"
            >
              <option v-for="locale in EMAIL_LOCALES" :key="locale.value" :value="locale.value">
                {{ locale.label }}
              </option>
            </select>
          </div>
        </div>
      </div>

      <div
        v-if="actionError"
        role="alert"
        class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300"
      >
        {{ actionError }}
      </div>
      <div
        v-if="notice"
        role="status"
        class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950/30 dark:text-emerald-300"
      >
        {{ notice }}
      </div>

      <div class="grid gap-5 xl:grid-cols-2">
        <div class="card p-5">
          <div class="mb-4 flex flex-wrap items-start justify-between gap-3">
            <div>
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ editorHeading }}
              </h2>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
                {{ editorDescription }}
              </p>
            </div>
            <div class="flex items-center gap-2">
              <button
                v-if="!isLayoutTab"
                type="button"
                class="btn btn-secondary btn-sm"
                :disabled="restoring || saving || !activeTemplate?.is_custom"
                @click="restoreActiveTemplate"
              >
                {{ restoring ? '恢复中...' : '恢复默认' }}
              </button>
              <button
                v-else
                type="button"
                class="btn btn-secondary btn-sm"
                :disabled="saving || !layoutDirty"
                @click="resetLayoutDraft"
              >
                重置为已保存
              </button>
              <button
                type="button"
                class="btn btn-primary btn-sm"
                :disabled="saving"
                @click="saveActiveTemplate"
              >
                {{ saving ? '保存中...' : isLayoutTab ? '保存布局' : '保存模板' }}
              </button>
            </div>
          </div>

          <div v-if="isLayoutTab" class="space-y-4">
            <div>
              <label class="input-label" for="email-layout-brand">品牌</label>
              <input
                id="email-layout-brand"
                ref="layoutBrandRef"
                v-model="layout.brand"
                type="text"
                maxlength="60"
                class="input"
                placeholder="默认使用站点名称"
                @focus="lastLayoutField = 'brand'"
                @input="markLayoutDirty"
              />
              <p class="input-hint">单行文本，最长 60 个字符。</p>
            </div>
            <div>
              <label class="input-label" for="email-layout-footer">页脚</label>
              <textarea
                id="email-layout-footer"
                ref="layoutFooterRef"
                v-model="layout.footer"
                rows="4"
                maxlength="300"
                class="input font-mono text-xs"
                placeholder="默认使用系统自动发送提示"
                @focus="lastLayoutField = 'footer'"
                @input="markLayoutDirty"
              />
              <p class="input-hint">最长 300 个字符，可使用文本模板变量。</p>
            </div>
          </div>

          <div v-else class="space-y-4">
            <div>
              <label class="input-label" for="email-template-subject">主题</label>
              <input
                id="email-template-subject"
                ref="subjectRef"
                v-model="activeDraft.subject"
                type="text"
                maxlength="200"
                class="input"
                placeholder="留空使用所选语言的默认主题"
                @focus="lastField = 'subject'"
                @input="markDraftDirty"
              />
              <p class="input-hint">单行文本，最长 200 个字符，使用 text/template 语法。</p>
            </div>
            <div>
              <label class="input-label" for="email-template-body">正文</label>
              <textarea
                id="email-template-body"
                ref="bodyRef"
                v-model="activeDraft.body"
                rows="14"
                maxlength="20000"
                class="input font-mono text-xs leading-6"
                placeholder="留空使用所选语言的默认正文"
                @focus="lastField = 'body'"
                @input="markDraftDirty"
              />
              <p class="input-hint">
                最长 20000 个字符；变量在 html/template 正文中自动转义。
                <span v-if="activeTemplate?.key === 'usage'">
                  usage_table 为服务端可信 HTML，仅在用量模板可用。
                </span>
              </p>
            </div>
          </div>

          <div class="mt-5">
            <p class="mb-2 text-xs font-medium text-gray-600 dark:text-dark-200">可用变量（点击插入）</p>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="variable in activeVariables"
                :key="variable.name"
                type="button"
                class="rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1 font-mono text-xs text-gray-700 transition hover:border-primary-400 hover:text-primary-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200 dark:hover:border-primary-500 dark:hover:text-primary-300"
                :title="variable.sample || variable.name"
                @click="insertVariable(variable.name)"
              >
                {{ formatVariableToken(variable.name) }}
                <span
                  v-if="variable.trusted_html"
                  class="ml-1 rounded bg-amber-100 px-1 text-[10px] text-amber-700 dark:bg-amber-900/40 dark:text-amber-300"
                >
                  可信 HTML
                </span>
              </button>
            </div>
          </div>
        </div>

        <div class="card flex min-h-[560px] flex-col p-5">
          <div class="mb-3 flex items-center justify-between gap-3">
            <div>
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">实时预览</h2>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">
                编辑后自动更新，防抖 300ms
              </p>
            </div>
            <span class="text-xs text-gray-500 dark:text-dark-400">
              {{ previewLoading ? '正在渲染...' : previewTemplate ? emailTemplateLabel(previewTemplate) : '' }}
            </span>
          </div>

          <div
            v-if="previewError"
            role="alert"
            class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700 dark:border-red-900 dark:bg-red-950/30 dark:text-red-300"
          >
            {{ previewError }}
          </div>
          <template v-else>
            <div class="mb-3 rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 dark:border-dark-600 dark:bg-dark-800">
              <p class="text-xs text-gray-500 dark:text-dark-400">邮件主题</p>
              <p class="mt-0.5 break-words text-sm font-medium text-gray-900 dark:text-white">
                {{ preview.subject || '—' }}
              </p>
            </div>
            <iframe
              v-if="preview.html"
              title="邮件预览"
              sandbox=""
              class="min-h-[440px] w-full flex-1 rounded-lg border border-gray-200 bg-white dark:border-dark-600"
              :srcdoc="preview.html"
            />
            <div
              v-else
              class="flex flex-1 items-center justify-center rounded-lg border border-dashed border-gray-200 text-sm text-gray-400 dark:border-dark-600"
            >
              输入内容后显示预览
            </div>
          </template>
        </div>
      </div>
    </template>
  </section>
</template>
