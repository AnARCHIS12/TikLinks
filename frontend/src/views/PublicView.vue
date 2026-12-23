<script setup>
import { t } from '../i18n'
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import { themeStyle, iconSrc } from '../theme'

const route = useRoute()

const member = ref(null)
const links = ref([])
const videos = ref([])
const notFound = ref(false)
const loading = ref(true)

const style = computed(() => themeStyle(member.value))

onMounted(async () => {
  try {
    const data = await api.getPublicProfile(route.params.username)
    member.value = data.member
    links.value = data.links || []
    videos.value = data.videos || []
  } catch {
    notFound.value = true
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="public" :style="style">
    <div v-if="loading" class="state">{{ t('public.loading') }}</div>

    <div v-else-if="notFound" class="state">
      <div class="logo">Tik<span>Links</span></div>
      <h1>{{ t('notFound.title') }}</h1>
      <p>{{ t('notFound.text') }}</p>
      <router-link to="/">{{ t('notFound.back') }}</router-link>
    </div>

    <div v-else class="container">
      <div class="avatar-wrap">
        <div class="avatar">
          <img v-if="member.avatar_url" :src="member.avatar_url" :alt="member.display_name" referrerpolicy="no-referrer" />
          <i v-else class="fa-solid fa-user"></i>
        </div>
      </div>

      <div class="profile-name">{{ member.display_name || member.username }}</div>

      <div v-if="member.social_url" class="handle">
        <a :href="member.social_url" target="_blank" rel="noopener noreferrer">
          <i class="fa-solid fa-globe"></i> {{ member.social_url }}
        </a>
      </div>

      <div v-if="member.bio" class="bio">{{ member.bio }}</div>

      <template v-if="links.length">
        <div class="section-title">{{ t('public.links') }}</div>
        <a
          v-for="link in links"
          :key="link.id"
          :href="link.url"
          target="_blank"
          rel="noopener noreferrer"
          class="link-btn"
        >
          <span class="link-icon">
            <img v-if="iconSrc(link.icon)" :src="iconSrc(link.icon)" alt="" referrerpolicy="no-referrer" />
            <i v-else :class="link.icon"></i>
          </span>
          <span>{{ link.title }}</span>
          <span class="link-arrow">→</span>
        </a>
      </template>

      <template v-if="videos.length">
        <div class="section-title" style="margin-top: 30px">{{ t('public.videos') }}</div>
        <div class="videos-grid">
          <div v-for="video in videos" :key="video.id" class="video-card">
            <a :href="video.video_url" target="_blank" rel="noopener noreferrer" class="video-link">
              <div class="video-cover">
                <img
                  v-if="video.thumbnail_url"
                  :src="video.thumbnail_url"
                  alt=""
                  class="video-thumb"
                  loading="lazy"
                  referrerpolicy="no-referrer"
                />
                <div class="video-play">
                  <i :class="video.thumbnail_url ? 'fa-solid fa-play' : 'fa-solid fa-film'"></i>
                  <span v-if="!video.thumbnail_url">{{ t('public.watch') }}</span>
                </div>
              </div>
              <div class="video-caption">{{ video.caption || t('public.video') }}</div>
            </a>
          </div>
        </div>
      </template>

      <div class="powered">
        {{ t('public.powered') }} <a href="/">TikLinks</a> · {{ t('public.createYours') }} <router-link to="/register">{{ t('public.free') }}</router-link>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bio { white-space: pre-line; }
.public {
  min-height: 100vh;
  background: var(--bg, #0a0a0f);
  color: var(--text, #e0e8ff);
  overflow-x: hidden;
}

.state {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 12px;
  padding: 24px;
}

.state h1 {
  color: var(--neon);
}

.logo {
  font-size: 3rem;
  color: var(--neon);
  text-shadow: 0 0 30px var(--neon);
}

.logo span {
  color: var(--magenta);
}

.container {
  max-width: 540px;
  margin: 0 auto;
  padding: 40px 20px 80px;
}

.avatar-wrap {
  display: flex;
  justify-content: center;
  margin-bottom: 20px;
}

.avatar {
  width: 96px;
  height: 96px;
  border-radius: 50%;
  border: 3px solid var(--border, #00ffff);
  box-shadow: 0 0 20px rgba(0, 255, 255, 0.33);
  object-fit: cover;
  background: var(--card, rgba(0, 255, 255, 0.05));
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 40px;
  overflow: hidden;
}

.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.profile-name {
  text-align: center;
  font-size: clamp(1.4rem, 5vw, 2rem);
  color: var(--text, #00ffff);
  margin-bottom: 6px;
}

.handle {
  text-align: center;
  margin-bottom: 12px;
}

.handle a {
  color: var(--sub, #ff00ff);
  text-decoration: none;
  font-size: 0.9rem;
}

.bio {
  text-align: center;
  opacity: 0.7;
  font-size: 0.92rem;
  margin-bottom: 30px;
  line-height: 1.5;
  max-width: 380px;
  margin-left: auto;
  margin-right: auto;
}

.section-title {
  color: var(--sub, #ff00ff);
  font-size: 0.75rem;
  letter-spacing: 3px;
  text-transform: uppercase;
  margin-bottom: 14px;
  opacity: 0.7;
}

.link-btn {
  display: flex;
  align-items: center;
  gap: 14px;
  width: 100%;
  padding: 15px 22px;
  background: var(--card, rgba(0, 255, 255, 0.05));
  border: 1.5px solid var(--border, #00ffff);
  border-radius: 12px;
  color: var(--text, #00ffff);
  text-decoration: none;
  font-size: 1rem;
  font-weight: 600;
  margin-bottom: 12px;
  transition: all 0.25s;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.2);
}

.link-btn:hover {
  border-color: var(--sub, #ff00ff);
  transform: translateY(-2px);
}

.link-icon {
  font-size: 1.4rem;
  min-width: 28px;
  text-align: center;
}

.link-icon img {
  width: 24px;
  height: 24px;
  object-fit: contain;
  display: block;
}

.link-icon img[src^='/assets/icons/net/'] {
  box-sizing: content-box;
  background: #f5f5f0;
  border-radius: 6px;
  padding: 3px;
}

.link-arrow {
  margin-left: auto;
  opacity: 0.5;
  transition: all 0.3s;
}

.link-btn:hover .link-arrow {
  opacity: 1;
  transform: translateX(4px);
}

.videos-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(108px, 1fr));
  gap: 10px;
  margin-top: 14px;
}

.video-card {
  border: 1.5px solid var(--border, #00ffff);
  border-radius: 10px;
  overflow: hidden;
  background: var(--card, rgba(0, 255, 255, 0.05));
  transition: all 0.25s;
}

.video-card:hover {
  transform: scale(1.02);
}

.video-link {
  display: block;
  color: inherit;
  text-decoration: none;
}

.video-cover {
  aspect-ratio: 4 / 5;
  width: 100%;
  background: var(--btn, linear-gradient(90deg, #00ffff, #ff00ff));
  color: var(--btn-txt, #000);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  text-align: center;
  padding: 12px;
  position: relative;
  isolation: isolate;
}

.video-thumb {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  z-index: -2;
}

.video-cover::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(180deg, rgba(0, 0, 0, 0.08), rgba(0, 0, 0, 0.5));
  z-index: -1;
}

.video-play {
  display: inline-flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  text-shadow: 0 1px 8px rgba(0, 0, 0, 0.45);
}

.video-play i {
  font-size: 1.75rem;
}

.video-play span {
  font-size: 0.68rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.video-caption {
  padding: 7px 8px;
  font-size: 0.72rem;
  opacity: 0.85;
  line-height: 1.25;
}

.powered {
  text-align: center;
  margin-top: 50px;
  font-size: 0.72rem;
  opacity: 0.3;
}

.powered a {
  color: var(--sub, #ff00ff);
  text-decoration: none;
}
</style>
