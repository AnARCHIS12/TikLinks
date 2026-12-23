<script setup>
import { RouterView, useRoute } from 'vue-router'
import LanguageSwitcher from './components/LanguageSwitcher.vue'

// L'administration place le sélecteur dans sa barre.
const route = useRoute()
</script>

<template>
  <LanguageSwitcher v-if="route.name && route.name !== 'admin'" class="lang-float" />
  <RouterView />
</template>
