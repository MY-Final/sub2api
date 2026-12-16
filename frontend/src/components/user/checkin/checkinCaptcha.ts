import type { PublicSettings } from '@/types'

export function isCheckinCaptchaRequired(settings: PublicSettings | null | undefined): boolean {
  if (!settings) return false
  return Boolean(settings.checkin_turnstile_enabled) && Boolean(
    settings.turnstile_enabled ||
      settings.tencent_captcha_enabled ||
      settings.aliyun_captcha_enabled
  )
}

export function isCheckinCaptchaMisconfigured(settings: PublicSettings | null | undefined): boolean {
  if (!isCheckinCaptchaRequired(settings) || !settings) return false
  if (settings.turnstile_enabled) return !settings.turnstile_site_key
  if (settings.tencent_captcha_enabled) return !settings.tencent_captcha_app_id
  return !settings.aliyun_captcha_scene_id || !settings.aliyun_captcha_prefix
}
