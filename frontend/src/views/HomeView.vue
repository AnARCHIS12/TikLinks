<script setup>
const version = __APP_VERSION__
import { t } from '../i18n'
const features = [
  { icon: 'fa-solid fa-palette', title: 'home.themes', desc: 'home.themesDesc' },
  { icon: 'fa-solid fa-link', title: 'home.links', desc: 'home.linksDesc' },
  { icon: 'fa-solid fa-music', title: 'home.videos', desc: 'home.videosDesc' },
  { icon: 'fa-solid fa-gauge-high', title: 'home.fast', desc: 'home.fastDesc' },
]
</script>

<template>
  <div class="home">
    <div class="logo">Tik<span>Links</span></div>
    <p class="tagline">
      {{ t('home.tagline1') }}<br />
      {{ t('home.tagline2') }}
    </p>
    <div class="ctas">
      <router-link to="/register" class="btn btn-primary">
        <i class="fa-solid fa-user-plus"></i> {{ t('home.create') }}
      </router-link>
      <router-link to="/login" class="btn btn-ghost">
        <i class="fa-solid fa-right-to-bracket"></i> {{ t('auth.login') }}
      </router-link>
    </div>
    <div class="features">
      <div v-for="feat in features" :key="feat.title" class="feat">
        <div class="feat-icon"><i :class="feat.icon"></i></div>
        <div class="feat-title">{{ t(feat.title) }}</div>
        <div class="feat-desc">{{ t(feat.desc) }}</div>
      </div>
    </div>
    <div class="version">TikLinks v{{ version }}</div>
  </div>
</template>

<style scoped>
.home {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 24px;
  background-image:
    radial-gradient(ellipse at 20% 20%, rgba(0, 255, 255, 0.08), transparent 60%),
    radial-gradient(ellipse at 80% 80%, rgba(255, 0, 255, 0.08), transparent 60%);
}

.logo {
  font-size: clamp(2.5rem, 8vw, 4rem);
  color: var(--neon);
  text-shadow: 0 0 30px var(--neon), 0 0 60px rgba(0, 255, 255, 0.4);
  animation: pulse 3s ease-in-out infinite;
}

.logo span {
  color: var(--magenta);
  text-shadow: 0 0 30px var(--magenta);
}

@keyframes pulse {
  0%,
  100% {
    text-shadow: 0 0 30px var(--neon), 0 0 60px rgba(0, 255, 255, 0.4);
  }
  50% {
    text-shadow: 0 0 50px var(--neon), 0 0 100px rgba(0, 255, 255, 0.6);
  }
}

.tagline {
  font-size: clamp(0.9rem, 2.5vw, 1.1rem);
  color: #7080a0;
  margin: 14px 0 40px;
  line-height: 1.6;
  max-width: 480px;
}

.ctas {
  display: flex;
  gap: 14px;
  justify-content: center;
  flex-wrap: wrap;
}

.btn {
  padding: 13px 28px;
  border-radius: 10px;
  font-size: 0.95rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.25s;
  text-decoration: none;
  border: none;
}

.btn-primary {
  background: linear-gradient(90deg, var(--neon), var(--magenta));
  color: #000;
}

.btn-primary:hover {
  filter: brightness(1.1);
  transform: translateY(-2px);
  box-shadow: 0 6px 25px rgba(0, 255, 255, 0.4);
}

.btn-ghost {
  background: transparent;
  border: 2px solid rgba(0, 255, 255, 0.3);
  color: var(--neon);
}

.btn-ghost:hover {
  border-color: var(--neon);
  box-shadow: 0 0 15px rgba(0, 255, 255, 0.2);
  transform: translateY(-2px);
}

.features {
  display: flex;
  gap: 18px;
  margin-top: 50px;
  flex-wrap: wrap;
  justify-content: center;
  max-width: 600px;
}

.feat {
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(0, 255, 255, 0.15);
  border-radius: 12px;
  padding: 18px 20px;
  flex: 1;
  min-width: 160px;
  text-align: left;
}

.feat-icon {
  font-size: 1.5rem;
  margin-bottom: 8px;
}

.feat-title {
  font-size: 0.7rem;
  color: var(--neon);
  margin-bottom: 4px;
  letter-spacing: 1px;
}

.feat-desc {
  font-size: 0.72rem;
  color: #7080a0;
  line-height: 1.4;
}
.version { margin-top: 32px; font-size: 12px; opacity: 0.6; }
</style>
