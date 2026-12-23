<script setup>
import 'altcha/external'
import 'altcha/altcha.css'
import Pbkdf2Worker from 'altcha/workers/pbkdf2?worker'
import { watchEffect } from 'vue'
import { locale, t } from '../i18n'

// Tout est servi par TikLinks : aucune requête vers un tiers.
globalThis.$altcha.algorithms.set('PBKDF2/SHA-256', () => new Pbkdf2Worker())

const emit = defineEmits(['proof'])

watchEffect(() => {
  globalThis.$altcha.i18n.set(locale.value, {
    ...globalThis.$altcha.i18n.get('en'),
    label: t('captcha.label'),
    verifying: t('captcha.verifying'),
    verified: t('captcha.verified'),
    error: t('captcha.error'),
    expired: t('captcha.expired'),
    verificationRequired: t('captcha.required'),
    waitAlert: t('captcha.verifying'),
  })
})

const configuration = JSON.stringify({ hideFooter: true, hideLogo: true })

function changed(event) {
  const { state, payload } = event.detail ?? {}
  emit('proof', state === 'verified' && typeof payload === 'string' ? payload : '')
}
</script>

<template>
  <altcha-widget challenge="/api/challenge" :language="locale" :configuration="configuration" @statechange="changed" />
</template>

<style scoped>
altcha-widget {
  display: block;
  margin-bottom: 16px;
  --altcha-color-base: #101322;
  --altcha-color-base-content: #e0e8ff;
  --altcha-border-color: rgba(0, 255, 255, 0.2);
  --altcha-border-radius: 8px;
  --altcha-max-width: 100%;
}
</style>
