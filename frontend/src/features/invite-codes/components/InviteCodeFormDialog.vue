<template>
  <BaseDialog
    :show="show"
    :title="
      mode === 'create'
        ? t('admin.inviteCodes.form.createTitle')
        : t('admin.inviteCodes.form.editTitle')
    "
    width="wide"
    @close="emit('close')"
  >
    <form id="invite-code-form" class="space-y-5" @submit.prevent="handleSubmit">
      <div>
        <label for="invite-code-code" class="input-label">
          {{ t('admin.inviteCodes.form.code') }}
          <span
            v-if="mode === 'create'"
            class="ml-1 text-xs font-normal text-gray-400 dark:text-dark-500"
          >
            ({{ t('admin.inviteCodes.form.autoGenerate') }})
          </span>
        </label>
        <input
          id="invite-code-code"
          v-model="form.code"
          type="text"
          maxlength="64"
          autocomplete="off"
          spellcheck="false"
          :readonly="mode === 'edit'"
          :class="[
            'input font-mono',
            mode === 'edit' ? 'cursor-default bg-gray-50 dark:bg-dark-900' : '',
            errors.code ? 'input-error' : ''
          ]"
          :placeholder="t('admin.inviteCodes.form.codePlaceholder')"
          @input="clearError('code')"
        />
        <p v-if="errors.code" class="input-error-text">{{ t(errors.code) }}</p>
        <p v-else class="input-hint">
          {{
            mode === 'edit'
              ? t('admin.inviteCodes.form.codeImmutableHint')
              : t('admin.inviteCodes.form.codeHint')
          }}
        </p>
      </div>

      <div>
        <label for="invite-code-name" class="input-label">
          {{ t('admin.inviteCodes.form.name') }}
          <span class="ml-1 text-red-500" aria-hidden="true">*</span>
        </label>
        <input
          id="invite-code-name"
          v-model="form.name"
          type="text"
          maxlength="100"
          class="input"
          :class="{ 'input-error': errors.name }"
          :placeholder="t('admin.inviteCodes.form.namePlaceholder')"
          @input="clearError('name')"
        />
        <p v-if="errors.name" class="input-error-text">{{ t(errors.name) }}</p>
      </div>

      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div>
          <label for="invite-code-campaign-tag" class="input-label">
            {{ t('admin.inviteCodes.form.campaignTag') }}
            <span class="ml-1 text-xs font-normal text-gray-400 dark:text-dark-500">
              ({{ t('common.optional') }})
            </span>
          </label>
          <input
            id="invite-code-campaign-tag"
            v-model="form.campaign_tag"
            type="text"
            maxlength="50"
            class="input"
            :class="{ 'input-error': errors.campaign_tag }"
            :placeholder="t('admin.inviteCodes.form.campaignTagPlaceholder')"
            @input="clearError('campaign_tag')"
          />
          <p v-if="errors.campaign_tag" class="input-error-text">{{ t(errors.campaign_tag) }}</p>
        </div>

        <div class="flex items-end">
          <div
            class="flex w-full items-center justify-between rounded-lg border border-gray-200 px-3 py-2.5 dark:border-dark-600"
          >
            <span class="text-sm font-medium text-gray-700 dark:text-gray-200">
              {{ t('admin.inviteCodes.form.enabled') }}
            </span>
            <Toggle v-model="form.enabled" />
          </div>
        </div>
      </div>

      <div>
        <label for="invite-code-remark" class="input-label">
          {{ t('admin.inviteCodes.form.remark') }}
          <span class="ml-1 text-xs font-normal text-gray-400 dark:text-dark-500">
            ({{ t('common.optional') }})
          </span>
        </label>
        <textarea
          id="invite-code-remark"
          v-model="form.remark"
          rows="2"
          maxlength="500"
          class="input"
          :class="{ 'input-error': errors.remark }"
          :placeholder="t('admin.inviteCodes.form.remarkPlaceholder')"
          @input="clearError('remark')"
        ></textarea>
        <p v-if="errors.remark" class="input-error-text">{{ t(errors.remark) }}</p>
      </div>

      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div>
          <label for="invite-code-max-claims" class="input-label">
            {{ t('admin.inviteCodes.form.maxClaims') }}
            <span class="ml-1 text-red-500" aria-hidden="true">*</span>
          </label>
          <input
            id="invite-code-max-claims"
            v-model="form.max_claims"
            type="number"
            min="0"
            max="1000000000"
            step="1"
            class="input"
            :class="{ 'input-error': errors.max_claims }"
            @input="clearError('max_claims')"
          />
          <p v-if="errors.max_claims" class="input-error-text">{{ t(errors.max_claims) }}</p>
          <p v-else class="input-hint">{{ t('admin.inviteCodes.form.maxClaimsHint') }}</p>
        </div>

        <div>
          <label for="invite-code-inviter-user" class="input-label">
            {{ t('admin.inviteCodes.form.inviterUserId') }}
            <span class="ml-1 text-xs font-normal text-gray-400 dark:text-dark-500">
              ({{ t('common.optional') }})
            </span>
          </label>
          <input
            id="invite-code-inviter-user"
            v-model="form.inviter_user_id"
            type="number"
            min="1"
            step="1"
            class="input"
            :class="{ 'input-error': errors.inviter_user_id }"
            :placeholder="t('admin.inviteCodes.form.inviterUserIdPlaceholder')"
            @input="clearError('inviter_user_id')"
          />
          <p v-if="errors.inviter_user_id" class="input-error-text">
            {{ t(errors.inviter_user_id) }}
          </p>
        </div>
      </div>

      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div>
          <label for="invite-code-starts-at" class="input-label">
            {{ t('admin.inviteCodes.form.startsAt') }}
            <span class="ml-1 text-xs font-normal text-gray-400 dark:text-dark-500">
              ({{ t('common.optional') }})
            </span>
          </label>
          <input
            id="invite-code-starts-at"
            v-model="form.starts_at"
            type="datetime-local"
            max="9999-12-31T23:59"
            class="input"
            :class="{ 'input-error': errors.starts_at }"
            @input="clearError('starts_at')"
          />
          <p v-if="errors.starts_at" class="input-error-text">{{ t(errors.starts_at) }}</p>
        </div>

        <div>
          <label for="invite-code-ends-at" class="input-label">
            {{ t('admin.inviteCodes.form.endsAt') }}
            <span class="ml-1 text-xs font-normal text-gray-400 dark:text-dark-500">
              ({{ t('common.optional') }})
            </span>
          </label>
          <input
            id="invite-code-ends-at"
            v-model="form.ends_at"
            type="datetime-local"
            max="9999-12-31T23:59"
            class="input"
            :class="{ 'input-error': errors.ends_at }"
            @input="clearError('ends_at')"
          />
          <p v-if="errors.ends_at" class="input-error-text">{{ t(errors.ends_at) }}</p>
        </div>
      </div>

      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div>
          <label for="invite-code-invitee-reward" class="input-label">
            {{ t('admin.inviteCodes.form.inviteeReward') }}
          </label>
          <input
            id="invite-code-invitee-reward"
            v-model="form.invitee_bonus_reward"
            type="text"
            inputmode="decimal"
            class="input"
            :class="{ 'input-error': errors.invitee_bonus_reward }"
            placeholder="0"
            @input="clearError('invitee_bonus_reward')"
          />
          <p v-if="errors.invitee_bonus_reward" class="input-error-text">
            {{ t(errors.invitee_bonus_reward) }}
          </p>
        </div>

        <div>
          <label for="invite-code-inviter-reward" class="input-label">
            {{ t('admin.inviteCodes.form.inviterReward') }}
          </label>
          <input
            id="invite-code-inviter-reward"
            v-model="form.inviter_bonus_reward"
            type="text"
            inputmode="decimal"
            class="input"
            :class="{ 'input-error': errors.inviter_bonus_reward }"
            placeholder="0"
            @input="clearError('inviter_bonus_reward')"
          />
          <p v-if="errors.inviter_bonus_reward" class="input-error-text">
            {{ t(errors.inviter_bonus_reward) }}
          </p>
        </div>
      </div>
      <p class="input-hint">{{ t('admin.inviteCodes.form.rewardHint') }}</p>

      <div
        v-if="mode === 'edit' && inviteCode"
        class="rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-600 dark:border-dark-600 dark:bg-dark-800 dark:text-dark-300"
      >
        {{ t('admin.inviteCodes.form.claimedCount', { count: inviteCode.claimed_count }) }}
      </div>
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" :disabled="submitting" @click="emit('close')">
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="invite-code-form"
          class="btn btn-primary"
          :disabled="submitting"
        >
          {{
            submitting
              ? mode === 'create'
                ? t('common.creating')
                : t('common.saving')
              : mode === 'create'
                ? t('common.create')
                : t('common.save')
          }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import type { InviteCode } from '@/types/inviteCode'
import {
  buildInviteCodePayload,
  createEmptyInviteCodeForm,
  createEmptyInviteCodeFormErrors,
  createInviteCodeFormFromModel,
  type InviteCodeFormErrors,
  type InviteCodeFormMode,
  type InviteCodeFormPayload,
  type InviteCodeFormState
} from '../inviteCodeForm'

interface Props {
  show: boolean
  mode: InviteCodeFormMode
  inviteCode?: InviteCode | null
  submitting?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  inviteCode: null,
  submitting: false
})

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', payload: InviteCodeFormPayload): void
}>()

const { t } = useI18n()

const form = reactive<InviteCodeFormState>(createEmptyInviteCodeForm())
const errors = ref<InviteCodeFormErrors>(createEmptyInviteCodeFormErrors())

function initializeForm(): void {
  const nextForm =
    props.mode === 'edit' && props.inviteCode
      ? createInviteCodeFormFromModel(props.inviteCode)
      : createEmptyInviteCodeForm()
  Object.assign(form, nextForm)
  errors.value = createEmptyInviteCodeFormErrors()
}

function clearError(field: keyof InviteCodeFormState): void {
  errors.value[field] = ''
}

function handleSubmit(): void {
  const result = buildInviteCodePayload(form, props.mode, props.inviteCode)
  errors.value = result.errors
  if (result.payload) {
    emit('submit', result.payload)
  }
}

watch(
  [() => props.show, () => props.mode, () => props.inviteCode?.id],
  ([show]) => {
    if (show) {
      initializeForm()
    }
  },
  { immediate: true }
)
</script>
