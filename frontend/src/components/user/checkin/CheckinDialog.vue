<template>
  <BaseDialog
    show
    :title="t('checkin.verifyTitle')"
    width="narrow"
    :show-close-button="!submitting"
    :close-on-escape="!submitting"
    @close="emit('close')"
  >
    <div class="space-y-4">
      <p v-if="captchaMisconfigured" role="alert" class="text-sm text-red-600 dark:text-red-400">
        {{ t('checkin.captchaUnavailable') }}
      </p>
      <CaptchaChallenge
        v-else-if="captchaRequired"
        ref="captcha"
        :turnstile-enabled="settings.turnstile_enabled"
        :turnstile-site-key="settings.turnstile_site_key"
        :tencent-enabled="!!settings.tencent_captcha_enabled"
        :tencent-app-id="settings.tencent_captcha_app_id || ''"
        :tencent-region="settings.tencent_captcha_region"
        :aliyun-enabled="settings.aliyun_captcha_enabled"
        :aliyun-scene-id="settings.aliyun_captcha_scene_id"
        :aliyun-prefix="settings.aliyun_captcha_prefix"
        :aliyun-region="settings.aliyun_captcha_region"
        @verify="onVerify"
        @expire="onError(t('auth.turnstileExpired'))"
        @error="onError(t('auth.turnstileFailed'))"
      />
      <p v-if="error" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    </div>
    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" :disabled="submitting" @click="emit('close')">
          {{ t('common.cancel') }}
        </button>
        <button
          type="button"
          class="btn btn-primary"
          :disabled="submitting || captchaMisconfigured || (captchaRequired && settings.turnstile_enabled && !token)"
          @click="submit"
        >
          {{ submitting ? t('common.submitting') : t('checkin.action') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { userAPI } from '@/api/user'
import CaptchaChallenge from '@/components/CaptchaChallenge.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores'
import type { ActionCaptchaRequestProof, PublicSettings } from '@/types'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatBalanceAmount } from '@/utils/balance'
import { isCheckinCaptchaMisconfigured, isCheckinCaptchaRequired } from './checkinCaptcha'

const props = defineProps<{ settings: PublicSettings }>()
const emit = defineEmits<{ close: []; complete: []; refresh: [] }>()
const { t } = useI18n()
const appStore = useAppStore()
const captcha = ref<InstanceType<typeof CaptchaChallenge> | null>(null)
const token = ref('')
const error = ref('')
const submitting = ref(false)
const captchaRequired = computed(() => isCheckinCaptchaRequired(props.settings))
const captchaMisconfigured = computed(() => isCheckinCaptchaMisconfigured(props.settings))

function onVerify(value: string) {
  token.value = value
  error.value = ''
}

function onError(message: string) {
  token.value = ''
  error.value = message
}

async function verify(): Promise<ActionCaptchaRequestProof | null> {
  if (!captchaRequired.value) return {}
  if (props.settings.turnstile_enabled) return { turnstile_token: token.value }
  const result = await captcha.value?.verifyAction()
  if (!result) return null
  return props.settings.tencent_captcha_enabled
    ? { tencent_captcha_ticket: result.token, tencent_captcha_randstr: result.randstr }
    : { turnstile_token: result.token }
}

async function submit() {
  if (submitting.value) return
  submitting.value = true
  error.value = ''
  try {
    const proof = await verify()
    if (!proof) return
    const record = await userAPI.checkin(proof)
    appStore.showSuccess(t('checkin.success', { amount: formatBalanceAmount(record.amount) }))
    emit('complete')
  } catch (failure) {
    const status = (failure as { status?: number })?.status
    if (status === 409) {
      appStore.showInfo(t('checkin.checkedToday'))
      emit('complete')
      return
    }
    if (status === 403) {
      emit('refresh')
      return
    }
    const verificationFailed = t('auth.turnstileFailed')
    onError(extractApiErrorMessage(failure, t('checkin.submitFailed'), {
      TURNSTILE_VERIFICATION_FAILED: verificationFailed,
      TENCENT_CAPTCHA_VERIFICATION_FAILED: verificationFailed,
      ALIYUN_CAPTCHA_VERIFICATION_FAILED: verificationFailed
    }))
    captcha.value?.reset()
  } finally {
    submitting.value = false
  }
}
</script>
