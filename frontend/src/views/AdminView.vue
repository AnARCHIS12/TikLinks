<script setup>
import { t } from '../i18n'
import LanguageSwitcher from '../components/LanguageSwitcher.vue'
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { api } from '../api'
import { themeStyle, iconSrc, customColors } from '../theme'
import { networks } from '../networks'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()

const tabs = ['profile', 'links', 'videos', 'theme', 'account']
const tab = ref(tabs.includes(route.query.tab) ? route.query.tab : 'profile')
const saved = ref(false)
const busy = ref(false)
const localError = ref(null)

// Onglet lié au profil
const profileForm = ref({ display_name: '', bio: '', social_url: '', avatar_url: '' })

// Onglet liens
// Les marques gardent leur nom, les autres icônes sont traduites.
const iconKeys = {
  'link': 'icons.link',
  'mobile-screen': 'icons.mobile',
  'music': 'icons.music',
  'camera': 'icons.camera',
  'film': 'icons.film',
  'comment': 'icons.comment',
  'globe': 'icons.globe',
  'bag-shopping': 'icons.shop',
  'gamepad': 'icons.games',
  'envelope': 'icons.mail',
  'microphone': 'icons.microphone',
  'tv': 'icons.tv',
  'star': 'icons.star',
  'lightbulb': 'icons.idea',
  'headphones': 'icons.headphones',
  'palette': 'icons.palette',
  'dollar-sign': 'icons.money',
}
function iconName(icon) {
  const name = icon.split(' fa-').pop()
  return Object.hasOwn(iconKeys, name) ? iconKeys[name] : name.replaceAll('-', ' ')
}

const linkForm = ref({ title: '', url: '', icon: 'fa-solid fa-link' })
const otherIcons = [
  'fa-solid fa-link',
  'fa-solid fa-mobile-screen',
  'fa-solid fa-music',
  'fa-solid fa-camera',
  'fa-solid fa-film',
  'fa-solid fa-comment',
  'fa-solid fa-globe',
  'fa-solid fa-bag-shopping',
  'fa-solid fa-gamepad',
  'fa-solid fa-envelope',
  'fa-solid fa-microphone',
  'fa-solid fa-tv',
  'fa-solid fa-star',
  'fa-solid fa-lightbulb',
  'fa-solid fa-headphones',
  'fa-solid fa-palette',
  'fa-solid fa-dollar-sign',
  'fa-brands fa-odysee',
  'fa-brands fa-github',
  'fa-brands fa-gitlab',
  'fa-brands fa-linux',
  'fa-brands fa-firefox',
  'fa-brands fa-creative-commons',
]
const iconGroups = [
  { label: 'icons.group', items: networks },
  { label: 'icons.other', items: otherIcons.map((icon) => ({ icon, name: iconName(icon) })) },
]

// Onglet vidéos
const videoForm = ref({ video_url: '', caption: '', thumbnail_url: '' })

// Onglet thème
const templates = [
  { key: 'cyberpunk', name: 'CyberPunk', icon: 'fa-solid fa-wand-magic-sparkles', bg: '#0a0a0f', border: '#00ffff', text: '#00ffff' },
  { key: 'punk', name: 'Punk', icon: 'fa-solid fa-guitar', bg: '#111', border: '#ff1414', text: '#fff' },
  { key: 'artiste', name: 'theme.artist', icon: 'fa-solid fa-palette', bg: '#1a1008', border: '#d4a017', text: '#f0d080' },
  { key: 'vaporwave', name: 'Vaporwave', icon: 'fa-solid fa-sun', bg: '#1a0933', border: '#ff78dc', text: '#ffe4f7' },
  { key: 'minimaliste', name: 'theme.minimalist', icon: 'fa-solid fa-square', bg: '#f5f5f0', border: '#222', text: '#111' },
  { key: 'custom', name: 'theme.custom', icon: 'fa-solid fa-sliders', bg: '#101018', border: '#ffffff', text: '#ffffff' },
]
const themeForm = ref({ template: 'cyberpunk', custom_bg_image: '' })
const adminPhoto = ref('')
const totpPassword = ref('')
const enablePassword = ref('')
const pending = ref(null)
const copyStatus = ref('')
const adminStyle = computed(() => themeStyle(auth.member))

// Onglet compte
const passwordForm = ref({ current_password: '', new_password: '', confirm_password: '' })
const totpCode = ref('')
const totpSecret = computed(() => auth.totpSetup?.secret || '')
const totpEnabled = computed(() => auth.member?.totp_enabled === 1)

const stats = computed(() => {
  const links = auth.links
  return {
    total: links.length,
    active: links.filter((l) => l.active === 1).length,
    hidden: links.filter((l) => l.active !== 1).length,
  }
})

onMounted(async () => {  const ok = await auth.fetchMe()
  if (!ok) {
    router.push('/login')
    return
  }
  profileForm.value = {
    display_name: auth.member.display_name || '',
    bio: auth.member.bio || '',
    social_url: auth.member.social_url || '',
    avatar_url: auth.member.avatar_url || '',
  }
  themeForm.value = {
    template: auth.member.template || 'cyberpunk',
    custom_bg_image: auth.member.custom_bg_image || '',
    ...Object.fromEntries(customColors.map((f) => [f.key, auth.member[f.key] || f.fallback])),
  }
  adminPhoto.value = auth.member.admin_avatar_url || ''
})

function setTab(key) {
  tab.value = key
  saved.value = false
  localError.value = null
}

async function persist(fields) {
  busy.value = true
  localError.value = null
  saved.value = false
  const ok = await auth.saveProfile(fields)
  busy.value = false
  saved.value = ok
  if (!ok) localError.value = auth.error
}

// Chaque onglet n'envoie que ses champs : le serveur conserve les autres.
const saveProfile = () => persist({ ...profileForm.value })
const saveTheme = () => persist({ ...themeForm.value })

async function run(action) {
  busy.value = true
  localError.value = null
  saved.value = false
  try {
    await action()
    await auth.fetchMe()
    saved.value = true
  } catch (err) {
    localError.value = err.message
  } finally {
    busy.value = false
  }
}

const saveAdminPhoto = () => run(() => api.saveAdminPhoto(adminPhoto.value.trim()))

async function copyPublicUrl() {
  try {
    await navigator.clipboard.writeText(auth.publicUrl)
    copyStatus.value = 'admin.copied'
  } catch {
    // L'API est indisponible hors HTTPS.
    copyStatus.value = 'admin.copyFailed'
  }
}

async function submitLink() {
  busy.value = true
  localError.value = null
  const ok = await auth.addLink({
    title: linkForm.value.title,
    url: linkForm.value.url,
    icon: linkForm.value.icon,
    sort_order: String(auth.links.length),
  })
  busy.value = false
  if (ok) {
    linkForm.value = { title: '', url: '', icon: 'fa-solid fa-link' }
    saved.value = true
  } else {
    localError.value = auth.error
  }
}

async function submitVideo() {
  busy.value = true
  localError.value = null
  const ok = await auth.addVideo({
    video_url: videoForm.value.video_url.trim(),
    caption: videoForm.value.caption.trim(),
    thumbnail_url: videoForm.value.thumbnail_url.trim(),
    sort_order: String(auth.videos.length),
  })
  busy.value = false
  if (ok) {
    videoForm.value = { video_url: '', caption: '', thumbnail_url: '' }
    saved.value = true
  } else {
    localError.value = auth.error
  }
}

async function removeVideo(videoId) {
  busy.value = true
  localError.value = null
  const ok = await auth.deleteVideo(videoId)
  busy.value = false
  if (!ok) localError.value = auth.error
}

const changePassword = () =>
  run(async () => {
    await api.changePassword(passwordForm.value)
    passwordForm.value = { current_password: '', new_password: '', confirm_password: '' }
  })

const generateTotp = () => run(() => api.generateTotp())

const enableTotp = () =>
  run(async () => {
    await api.enableTotp(totpCode.value, enablePassword.value)
    totpCode.value = ''
    enablePassword.value = ''
  })

const resetTotp = () =>
  run(async () => {
    await api.generateTotp(totpPassword.value)
    totpPassword.value = ''
  })

const disableTotp = (password) =>
  ask('account.totpConfirmDisable', () => run(() => api.disableTotp(password)))

// Les actions destructrices passent par une confirmation intégrée.
function ask(message, action) {
  pending.value = { message, action }
}

async function confirmPending() {
  const { action } = pending.value
  pending.value = null
  await action()
}

async function linkAction(action) {
  localError.value = null
  if (!(await action())) localError.value = auth.error
}

async function logout() {
  await auth.logout()
  router.push('/')
}
</script>

<template>
  <div class="admin" :style="adminStyle">
    <div class="topbar">
      <div class="logo">Tik<span>Links</span></div>
      <div class="topbar-right">
        <LanguageSwitcher />
        <span class="user-chip">
          <span class="user-avatar">
            <i v-if="!auth.member?.admin_avatar_url" class="fa-solid fa-user"></i>
            <img v-else :src="auth.member.admin_avatar_url" alt="" referrerpolicy="no-referrer" />
          </span>
          <span class="user-name">@{{ auth.member?.username }}</span>
        </span>
        <button class="btn btn-ghost btn-sm" @click="logout">
          <i class="fa-solid fa-right-from-bracket"></i> {{ t('admin.logout') }}
        </button>
      </div>
    </div>

    <div class="main">
      <div class="sidebar">
        <a class="nav-item" :class="{ active: tab === 'profile' }" @click.prevent="setTab('profile')" href="#">
          <span class="nav-icon"><i class="fa-solid fa-user"></i></span> {{ t('admin.profile') }}
        </a>
        <a class="nav-item" :class="{ active: tab === 'links' }" @click.prevent="setTab('links')" href="#">
          <span class="nav-icon"><i class="fa-solid fa-link"></i></span> {{ t('admin.links') }}
        </a>
        <a class="nav-item" :class="{ active: tab === 'videos' }" @click.prevent="setTab('videos')" href="#">
          <span class="nav-icon"><i class="fa-solid fa-music"></i></span> {{ t('admin.videos') }}
        </a>
        <a class="nav-item" :class="{ active: tab === 'theme' }" @click.prevent="setTab('theme')" href="#">
          <span class="nav-icon"><i class="fa-solid fa-palette"></i></span> {{ t('admin.theme') }}
        </a>
        <a class="nav-item" :class="{ active: tab === 'account' }" @click.prevent="setTab('account')" href="#">
          <span class="nav-icon"><i class="fa-solid fa-shield-halved"></i></span> {{ t('admin.account') }}
        </a>
        <a :href="auth.publicUrl" target="_blank" class="preview-btn">
          <i class="fa-solid fa-eye"></i> {{ t('admin.viewPage') }}
        </a>
      </div>

      <div class="content">
        <div v-if="saved" class="alert-success">
          <i class="fa-solid fa-check"></i> {{ t('admin.saved') }}
        </div>
        <div v-if="localError" class="error">{{ localError }}</div>

        <div class="url-display">
          <span class="url-text">{{ auth.publicUrl }}</span>
          <button type="button" class="btn btn-ghost btn-sm" @click="copyPublicUrl">
            <i class="fa-regular fa-copy"></i> {{ t('admin.copy') }}
          </button>
          <span aria-live="polite">{{ copyStatus && t(copyStatus) }}</span>
        </div>

        <!-- PROFIL -->
        <template v-if="tab === 'profile'">
          <div class="page-title">{{ t('profile.title') }}</div>
          <div class="page-sub">{{ t('profile.sub') }}</div>
          <form @submit.prevent="saveProfile">
            <div class="card">
              <div class="card-title">{{ t('profile.info') }}</div>
              <div class="form-row">
                <div class="form-group">
                  <label>{{ t('auth.displayName') }}</label>
                  <input v-model="profileForm.display_name" type="text" :placeholder="t('auth.displayNamePlaceholder')" />
                </div>
                <div class="form-group">
                  <label>{{ t('profile.url') }}</label>
                  <input
                    v-model="profileForm.social_url"
                    type="url"
                    :placeholder="t('profile.urlPlaceholder')"
                  />
                </div>
              </div>
              <div class="form-group">
                <label>{{ t('profile.bio') }}</label>
                <textarea v-model="profileForm.bio" :placeholder="t('profile.bioPlaceholder')"></textarea>
              </div>
              <div class="form-group">
                <label>{{ t('profile.avatar') }}</label>
                <input v-model="profileForm.avatar_url" type="url" placeholder="https://..." />
              </div>
            </div>
            <button type="submit" class="btn btn-primary" :disabled="busy">
              <i class="fa-solid fa-floppy-disk"></i> {{ t('profile.save') }}
            </button>
          </form>
        </template>

        <!-- LIENS -->
        <template v-else-if="tab === 'links'">
          <div class="page-title">{{ t('links.title') }}</div>
          <div class="page-sub">{{ t('links.sub') }}</div>

          <div class="stats-row">
            <div class="stat-card"><div class="stat-num">{{ stats.total }}</div><div class="stat-label">{{ t('links.total') }}</div></div>
            <div class="stat-card"><div class="stat-num">{{ stats.active }}</div><div class="stat-label">{{ t('links.active') }}</div></div>
            <div class="stat-card"><div class="stat-num">{{ stats.hidden }}</div><div class="stat-label">{{ t('links.hidden') }}</div></div>
          </div>

          <div class="card">
            <div class="card-title">{{ t('links.addTitle') }}</div>
            <form @submit.prevent="submitLink">
              <div class="form-row">
                <div class="form-group">
                  <label>{{ t('links.name') }}</label>
                  <input v-model="linkForm.title" type="text" :placeholder="t('links.namePlaceholder')" required />
                </div>
                <div class="form-group">
                  <label>URL</label>
                  <input v-model="linkForm.url" type="url" placeholder="https://..." required />
                </div>
              </div>
              <div class="form-group">
                <label>{{ t('links.icon') }}</label>
                <div v-for="group in iconGroups" :key="group.label" class="icon-group">
                  <span class="icon-group-label">{{ t(group.label) }}</span>
                  <div class="icon-picker">
                    <button
                      v-for="item in group.items"
                      :key="item.icon"
                      type="button"
                      class="icon-btn"
                      :class="{ active: linkForm.icon === item.icon }"
                      :title="t(item.name)"
                      :aria-label="t(item.name)"
                      :aria-pressed="linkForm.icon === item.icon"
                      @click="linkForm.icon = item.icon"
                    >
                      <img v-if="iconSrc(item.icon)" :src="iconSrc(item.icon)" alt="" />
                      <i v-else :class="item.icon"></i>
                    </button>
                  </div>
                </div>
              </div>
              <button type="submit" class="btn btn-primary" :disabled="busy">{{ t('links.add') }}</button>
            </form>
          </div>

          <div v-if="auth.links.length" class="card">
            <div class="card-title">{{ t('links.list', { count: auth.links.length }) }}</div>
            <ul class="links-list">
              <li v-for="link in auth.links" :key="link.id" class="link-row">
                <span class="link-row-icon">
                  <img v-if="iconSrc(link.icon)" :src="iconSrc(link.icon)" alt="" referrerpolicy="no-referrer" />
                  <i v-else :class="link.icon"></i>
                </span>
                <div class="link-row-info">
                  <div class="link-row-title">{{ link.title }}</div>
                  <div class="link-row-url">{{ link.url }}</div>
                  <div v-if="link.invalid" class="error">{{ t('links.invalid') }}</div>
                </div>
                <span class="badge" :class="link.active === 1 ? 'badge-on' : 'badge-off'">
                  {{ link.active === 1 ? 'ON' : 'OFF' }}
                </span>
                <div class="link-row-actions">
                  <button class="btn btn-ghost btn-sm" :title="t('links.toggle')" :aria-label="t('links.toggle')" @click="linkAction(() => auth.toggleLink(link.id))">
                    <i class="fa-solid" :class="link.active === 1 ? 'fa-eye-slash' : 'fa-eye'"></i>
                  </button>
                  <button class="btn btn-danger btn-sm" :title="t('links.delete')" :aria-label="t('links.delete')" @click="ask('links.confirmDelete', () => linkAction(() => auth.deleteLink(link.id)))">
                    <i class="fa-solid fa-trash"></i>
                  </button>
                </div>
              </li>
            </ul>
          </div>
          <div v-else class="empty-state">
            <i class="fa-solid fa-link"></i> {{ t('links.empty') }}
          </div>
        </template>

        <!-- VIDÉOS -->
        <template v-else-if="tab === 'videos'">
          <div class="page-title">{{ t('videos.title') }}</div>
          <div class="page-sub">
            {{ t('videos.sub') }}
          </div>

          <div class="card">
            <div class="card-title">{{ t('videos.addTitle') }}</div>
            <form @submit.prevent="submitVideo">
              <div class="form-group">
                <label>{{ t('videos.url') }}</label>
                <input
                  v-model="videoForm.video_url"
                  type="url"
                  :placeholder="t('videos.urlPlaceholder')"
                  required
                />
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label>{{ t('videos.caption') }}</label>
                  <input v-model="videoForm.caption" type="text" :placeholder="t('videos.captionPlaceholder')" />
                </div>
                <div class="form-group">
                  <label>{{ t('videos.thumb') }}</label>
                  <input
                    v-model="videoForm.thumbnail_url"
                    type="url"
                    :placeholder="t('videos.thumbPlaceholder')"
                  />
                </div>
              </div>
              <button type="submit" class="btn btn-primary" :disabled="busy">
                <i class="fa-solid fa-plus"></i> {{ t('videos.add') }}
              </button>
            </form>
          </div>

          <div class="card">
            <div class="card-title">{{ t('videos.list', { count: auth.videos.length }) }}</div>
            <ul v-if="auth.videos.length" class="links-list">
              <li v-for="video in auth.videos" :key="video.id" class="link-row">
                <span class="link-row-icon"><i class="fa-solid fa-film"></i></span>
                <div class="link-row-info">
                  <div class="link-row-title">{{ video.caption || t('public.video') }}</div>
                  <div class="link-row-url">{{ video.video_url }}</div>
                </div>
                <div class="link-row-actions">
                  <button
                    class="btn btn-danger btn-sm"
                    :title="t('links.delete')"
                    :aria-label="t('links.delete')"
                    :disabled="busy"
                    @click="ask('videos.confirmDelete', () => removeVideo(video.id))"
                  >
                    <i class="fa-solid fa-trash"></i>
                  </button>
                </div>
              </li>
            </ul>
            <div v-else class="empty-state">
              <i class="fa-solid fa-film"></i> {{ t('videos.empty') }}
            </div>
          </div>
        </template>

        <!-- THÈME -->
        <template v-else-if="tab === 'theme'">
          <div class="page-title">{{ t('theme.title') }}</div>
          <div class="page-sub">{{ t('theme.sub') }}</div>
          <form @submit.prevent="saveTheme">
            <div class="card">
              <div class="card-title">{{ t('theme.choose') }}</div>
              <div class="template-grid">
                <label
                  v-for="tpl in templates"
                  :key="tpl.key"
                  class="tpl-card"
                  :class="{ selected: themeForm.template === tpl.key }"
                  :style="{ background: tpl.bg, borderColor: themeForm.template === tpl.key ? tpl.border : 'transparent' }"
                >
                  <input v-model="themeForm.template" type="radio" :value="tpl.key" />
                  <div class="tpl-icon"><i :class="tpl.icon"></i></div>
                  <div class="tpl-name" :style="{ color: tpl.text }">{{ t(tpl.name) }}</div>
                </label>
              </div>
            </div>
            <div v-if="themeForm.template === 'custom'" class="card">
              <div class="card-title">{{ t('theme.colors') }}</div>
              <div class="form-row">
                <div v-for="color in customColors" :key="color.key" class="form-group">
                  <label :for="color.key">{{ t(color.label) }}</label>
                  <input :id="color.key" v-model="themeForm[color.key]" type="color" />
                </div>
              </div>
              <div class="form-group">
                <label for="bg-image">{{ t('theme.bgImage') }}</label>
                <input id="bg-image" v-model="themeForm.custom_bg_image" type="url" placeholder="https://..." />
              </div>
            </div>
            <button type="submit" class="btn btn-primary" :disabled="busy">
              <i class="fa-solid fa-palette"></i> {{ t('theme.apply') }}
            </button>
          </form>
        </template>

        <!-- COMPTE -->
        <template v-else-if="tab === 'account'">
          <div class="page-title">{{ t('account.title') }}</div>
          <div class="page-sub">{{ t('account.sub') }}</div>

          <div class="card">
            <div class="card-title">{{ t('account.photoTitle') }}</div>
            <form @submit.prevent="saveAdminPhoto">
              <div class="form-group">
                <label for="admin-photo">{{ t('account.photoUrl') }}</label>
                <input id="admin-photo" v-model="adminPhoto" type="url" placeholder="https://..." />
              </div>
              <button type="submit" class="btn btn-primary" :disabled="busy">
                <i class="fa-solid fa-floppy-disk"></i> {{ t('account.photoSave') }}
              </button>
            </form>
          </div>

          <div class="card">
            <div class="card-title">{{ t('account.passwordTitle') }}</div>
            <form @submit.prevent="changePassword">
              <div class="form-row">
                <div class="form-group">
                  <label>{{ t('account.current') }}</label>
                  <input v-model="passwordForm.current_password" type="password" required autocomplete="current-password" />
                </div>
                <div class="form-group">
                  <label>{{ t('account.new') }}</label>
                  <input v-model="passwordForm.new_password" type="password" required minlength="8" autocomplete="new-password" />
                </div>
              </div>
              <div class="form-group">
                <label>{{ t('account.confirm') }}</label>
                <input v-model="passwordForm.confirm_password" type="password" required minlength="8" autocomplete="new-password" />
              </div>
              <button type="submit" class="btn btn-primary" :disabled="busy">
                <i class="fa-solid fa-key"></i> {{ t('account.update') }}
              </button>
            </form>
          </div>

          <div class="card">
            <div class="card-title">{{ t('account.totpTitle') }}</div>
            <template v-if="totpEnabled">
              <div class="alert-success"><i class="fa-solid fa-shield-halved"></i> {{ t('account.totpOn') }}</div>
              <form @submit.prevent="disableTotp($event.target.password.value)">
                <div class="form-group">
                  <label>{{ t('account.totpDisablePassword') }}</label>
                  <input name="password" type="password" required autocomplete="current-password" />
                </div>
                <button type="submit" class="btn btn-danger" :disabled="busy">
                  <i class="fa-solid fa-lock-open"></i> {{ t('account.totpDisable') }}
                </button>
              </form>
              <form style="margin-top: 16px" @submit.prevent="resetTotp">
                <div class="form-group">
                  <label for="totp-reset">{{ t('account.totpResetPassword') }}</label>
                  <input id="totp-reset" v-model="totpPassword" type="password" required autocomplete="current-password" />
                </div>
                <button type="submit" class="btn btn-ghost" :disabled="busy">
                  <i class="fa-solid fa-rotate"></i> {{ t('account.totpReset') }}
                </button>
              </form>
            </template>
            <template v-else>
              <button v-if="!totpSecret" class="btn btn-primary" :disabled="busy" @click="generateTotp">
                <i class="fa-solid fa-shield-halved"></i> {{ t('account.totpGenerate') }}
              </button>
              <template v-else>
                <img class="totp-qr" :src="auth.totpSetup.qr" :alt="t('account.totpQr')" width="180" height="180" />
                <div class="totp-help">
                  {{ t('account.totpScan') }} <code>{{ totpSecret }}</code>
                </div>
                <form @submit.prevent="enableTotp">
                  <div class="form-group">
                    <label>{{ t('account.totpAppCode') }}</label>
                    <input
                      v-model="totpCode"
                      type="text"
                      inputmode="numeric"
                      pattern="[0-9]{6}"
                      maxlength="6"
                      required
                      autocomplete="one-time-code"
                    />
                  </div>
                  <div class="form-group">
                    <label for="enable-password">{{ t('auth.password') }}</label>
                    <input id="enable-password" v-model="enablePassword" type="password" required autocomplete="current-password" />
                  </div>
                  <button type="submit" class="btn btn-primary" :disabled="busy">
                    <i class="fa-solid fa-check"></i> {{ t('account.totpEnable') }}
                  </button>
                </form>
                <button class="btn btn-ghost" style="margin-top: 12px" :disabled="busy" @click="generateTotp">
                  <i class="fa-solid fa-rotate"></i> {{ t('account.totpRegenerate') }}
                </button>
              </template>
            </template>
          </div>
        </template>
      </div>
    </div>
    <div v-if="pending" class="modal-backdrop" @click.self="pending = null" @keydown.esc="pending = null">
      <div class="modal" role="alertdialog" aria-modal="true" aria-labelledby="confirm-text">
        <p id="confirm-text">{{ t(pending.message) }}</p>
        <div class="modal-actions">
          <button type="button" class="btn btn-ghost" autofocus @click="pending = null">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-danger" @click="confirmPending">{{ t('common.confirm') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-backdrop { position: fixed; inset: 0; z-index: 2000; background: rgba(0, 0, 0, 0.7); display: flex; align-items: center; justify-content: center; padding: 16px; }
.modal { background: var(--bg, #0a0a0f); border: 1px solid var(--border, #00ffff); border-radius: 12px; padding: 22px; max-width: 360px; width: 100%; }
.modal-actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 18px; }
.totp-qr { background: #fff; border-radius: 10px; padding: 8px; display: block; margin-bottom: 12px; }

.admin {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.topbar {
  background: var(--bg, #0a0a0f);
  border-bottom: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
  padding: 14px 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  position: sticky;
  top: 0;
  z-index: 100;
}

.logo {
  font-size: 1.1rem;
  color: var(--neon);
  text-shadow: 0 0 10px var(--neon);
  letter-spacing: 2px;
}

.logo span {
  color: var(--magenta);
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
  border-radius: 999px;
  padding: 5px 12px 5px 6px;
  font-size: 0.8rem;
  min-width: 0;
}

.user-avatar {
  width: 26px;
  height: 26px;
  border-radius: 50%;
  border: 1px solid var(--neon);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  flex-shrink: 0;
  color: var(--neon);
}

.user-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.user-name {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 150px;
}

.btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
  border-radius: 8px;
  border: none;
  cursor: pointer;
  font-size: 0.85rem;
  font-weight: 600;
  transition: all 0.2s;
  text-decoration: none;
  color: var(--text, #e0e8ff);
  background: rgba(255, 255, 255, 0.06);
}

.btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.btn-primary {
  background: linear-gradient(90deg, var(--neon), var(--magenta));
  color: #000;
}

.btn-danger {
  background: rgba(255, 51, 85, 0.15);
  border: 1px solid var(--danger);
  color: var(--danger);
}

.btn-ghost {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
}

.btn-sm {
  padding: 5px 10px;
  font-size: 0.75rem;
}

.main {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.sidebar {
  width: 220px;
  background: var(--bg, #0a0a0f);
  border-right: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
  padding: 20px 0;
  display: flex;
  flex-direction: column;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 20px;
  color: var(--sub, #7080a0);
  font-size: 0.82rem;
  cursor: pointer;
  transition: all 0.2s;
  text-decoration: none;
  border-left: 3px solid transparent;
}

.nav-item:hover {
  color: var(--text, #e0e8ff);
  background: rgba(255, 255, 255, 0.04);
}

.nav-item.active {
  color: var(--neon);
  border-left-color: var(--neon);
  background: color-mix(in srgb, var(--neon) 5%, transparent);
}

.nav-icon {
  font-size: 1.1rem;
  min-width: 20px;
  text-align: center;
}

.preview-btn {
  margin: 16px;
  padding: 10px;
  background: linear-gradient(90deg, var(--neon), var(--magenta));
  color: #000;
  text-align: center;
  border-radius: 8px;
  font-size: 0.78rem;
  font-weight: 700;
  text-decoration: none;
  display: block;
  transition: all 0.2s;
}

.preview-btn:hover {
  filter: brightness(1.1);
  transform: scale(1.02);
}

.content {
  flex: 1;
  padding: 28px;
  overflow-y: auto;
}

.page-title {
  font-size: 1.3rem;
  margin-bottom: 6px;
}

.page-sub {
  color: var(--sub, #7080a0);
  font-size: 0.82rem;
  margin-bottom: 24px;
}

.card {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
  border-radius: 12px;
  padding: 22px;
  margin-bottom: 18px;
}

.card-title {
  font-size: 0.85rem;
  color: var(--neon);
  margin-bottom: 16px;
  letter-spacing: 1px;
}

.form-group {
  margin-bottom: 16px;
}

label {
  display: block;
  font-size: 0.78rem;
  color: var(--sub, #7080a0);
  margin-bottom: 6px;
  letter-spacing: 0.5px;
}

input,
textarea {
  width: 100%;
  padding: 10px 14px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
  border-radius: 8px;
  color: var(--text, #e0e8ff);
  font-size: 0.9rem;
  outline: none;
  transition: border-color 0.2s;
}

input:focus,
textarea:focus {
  border-color: var(--neon);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--neon) 10%, transparent);
}

textarea {
  resize: vertical;
  min-height: 80px;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}

.url-display {
  background: color-mix(in srgb, var(--neon) 5%, transparent);
  border: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
  border-radius: 8px;
  padding: 10px 16px;
  margin-bottom: 20px;
}

.url-text {
  font-size: 0.85rem;
  color: var(--neon);
  word-break: break-all;
}

.stats-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
  margin-bottom: 20px;
}

.stat-card {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
  border-radius: 10px;
  padding: 16px;
  text-align: center;
}

.stat-num {
  font-size: 1.8rem;
  color: var(--neon);
  text-shadow: 0 0 10px color-mix(in srgb, var(--neon) 40%, transparent);
}

.stat-label {
  font-size: 0.72rem;
  color: var(--sub, #7080a0);
  margin-top: 4px;
}

.empty-state {
  text-align: center;
  padding: 40px;
  color: var(--sub, #7080a0);
  font-size: 0.88rem;
  border: 1px dashed color-mix(in srgb, var(--neon) 20%, transparent);
  border-radius: 10px;
}

.links-list {
  list-style: none;
}

.link-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
  border-radius: 8px;
  margin-bottom: 8px;
  transition: all 0.2s;
}

.link-row:hover {
  border-color: var(--neon);
}

.link-row-icon {
  font-size: 1.2rem;
  min-width: 28px;
  text-align: center;
}

.link-row-icon img {
  width: 22px;
  height: 22px;
  object-fit: contain;
  display: block;
  margin: auto;
}

.link-row-info {
  flex: 1;
  min-width: 0;
}

.link-row-title {
  font-size: 0.9rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.link-row-url {
  font-size: 0.72rem;
  color: var(--sub, #7080a0);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.link-row-actions {
  display: flex;
  gap: 6px;
  flex-shrink: 0;
}

.badge {
  display: inline-flex;
  padding: 3px 8px;
  border-radius: 4px;
  font-size: 0.68rem;
  font-weight: 700;
}

.badge-on {
  background: rgba(0, 255, 136, 0.15);
  color: var(--success);
  border: 1px solid rgba(0, 255, 136, 0.3);
}

.badge-off {
  background: rgba(255, 51, 85, 0.1);
  color: var(--danger);
  border: 1px solid rgba(255, 51, 85, 0.2);
}

.icon-picker {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}

.icon-group {
  margin-top: 8px;
}

.icon-group-label {
  font-size: 0.72rem;
  color: var(--sub, #7080a0);
}

/* Fond clair : certains logos sont sombres et disparaîtraient sur les thèmes foncés. */
.icon-btn img[src^='/assets/icons/net/'],
.link-row-icon img[src^='/assets/icons/net/'] {
  box-sizing: content-box;
  background: #f5f5f0;
  border-radius: 5px;
  padding: 3px;
}

.icon-btn {
  width: 44px;
  height: 44px;
  border: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.04);
  cursor: pointer;
  font-size: 1.1rem;
  transition: all 0.15s;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text, #e0e8ff);
}

.icon-btn img {
  width: 20px;
  height: 20px;
  object-fit: contain;
}

.icon-btn:hover,
.icon-btn.active {
  border-color: var(--neon);
  background: linear-gradient(90deg, var(--neon), var(--magenta));
  color: #000;
}

.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  gap: 12px;
}

.tpl-card {
  border: 2px solid transparent;
  border-radius: 10px;
  padding: 14px;
  cursor: pointer;
  transition: all 0.2s;
  text-align: center;
}

.tpl-card:hover {
  transform: scale(1.03);
}

.tpl-card.selected {
  box-shadow: 0 0 20px color-mix(in srgb, var(--neon) 30%, transparent);
}

.tpl-card input[type='radio'] {
  display: none;
}

.tpl-icon {
  font-size: 1.8rem;
  margin-bottom: 6px;
}

.tpl-name {
  font-size: 0.72rem;
  letter-spacing: 1px;
}

.totp-help {
  color: var(--sub, #7080a0);
  font-size: 0.82rem;
  line-height: 1.5;
  margin-bottom: 12px;
}

.totp-help code {
  color: var(--neon);
}

@media (max-width: 768px) {
  .main {
    flex-direction: column;
  }

  .sidebar {
    width: auto;
    flex-direction: row;
    justify-content: space-around;
    padding: 5px;
    border-right: none;
    border-top: 1px solid color-mix(in srgb, var(--neon) 20%, transparent);
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    z-index: 100;
    padding-bottom: calc(5px + env(safe-area-inset-bottom));
  }

  .nav-item {
    flex-direction: column;
    gap: 3px;
    font-size: 0.64rem;
    padding: 5px 3px;
    min-height: 44px;
    border-left: none;
    border-radius: 10px;
    flex: 1;
    text-align: center;
  }

  .nav-item.active {
    background: linear-gradient(90deg, var(--neon), var(--magenta));
    color: #000;
  }

  .preview-btn {
    display: none;
  }

  .content {
    padding: 18px 14px calc(90px + env(safe-area-inset-bottom));
  }

  .form-row {
    grid-template-columns: 1fr;
  }

  .stats-row {
    grid-template-columns: 1fr 1fr;
  }
}
</style>
