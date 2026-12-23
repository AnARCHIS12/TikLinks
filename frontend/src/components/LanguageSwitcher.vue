<script setup>
import { locale, locales, setLocale, t } from '../i18n'
</script>

<template>
  <div class="lang-switch" role="group" :aria-label="t('lang.choose')">
    <button
      v-for="l in locales"
      :key="l.code"
      type="button"
      :class="{ active: locale === l.code }"
      :aria-pressed="locale === l.code"
      :title="l.name"
      :lang="l.code"
      @click="setLocale(l.code)"
    >
      {{ l.code.toUpperCase() }}
    </button>
  </div>
</template>

<style scoped>
.lang-switch { display: inline-flex; gap: 4px; }
button {
  min-width: 34px;
  min-height: 34px;
  border: 1px solid currentColor;
  border-radius: 999px;
  background: transparent;
  color: inherit;
  font: 600 12px system-ui, sans-serif;
  cursor: pointer;
  opacity: 0.55;
}
button.active { opacity: 1; box-shadow: 0 0 0 1px currentColor; }
button:focus-visible { outline: 2px solid currentColor; outline-offset: 2px; opacity: 1; }
</style>
