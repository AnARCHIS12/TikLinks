<script setup>
</script>

<template>
  <div class="not-found">
    <div class="logo">Tik<span>Links</span></div>
    <h1>Page introuvable</h1>
    <p>Cette page n'existe pas ou a été supprimée.</p>
    <router-link to="/">Retour à l'accueil</router-link>
  </div>
</template>

<style scoped>
.not-found {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 12px;
  padding: 24px;
}

.logo {
  font-size: 3rem;
  color: var(--neon);
  text-shadow: 0 0 30px var(--neon);
}

.logo span {
  color: var(--magenta);
}

h1 {
  color: var(--neon);
  font-size: 1.5rem;
}

p {
  color: #7080a0;
}
</style>
